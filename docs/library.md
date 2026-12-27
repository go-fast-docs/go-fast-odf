# Using the library

## API

- `Extract(ctx, r io.ReaderAt, size, opts)`, `ExtractFile(ctx, path, opts)`, `ExtractBytes(ctx, data, opts)`.
- `Extractor{MaxArchiveMembers, MaxCells}` implements `gofastcore.Extractor`; its zero value is ready and safe for concurrent use. `Formats()` is `odt ods odp odg fodt fods fodp fodg`.

The format is decided from the file (a package's `mimetype` member or manifest root entry, a flat file's `office:mimetype`, or the body element of the content), never from the file name. A flat file is reported as `fodt`, `fods`, `fodp` or `fodg` with the flat-XML media type, whatever kind its `office:mimetype` names.

## Errors

`ErrMalformed` (not a zip archive, no `content.xml`, archive too damaged, input that cannot be read), `ErrUnsupported` (not OpenDocument, including a package whose media type is not OpenDocument's and whose `content.xml` has no OpenDocument body; a kind not read, as listed under "Not read"; an encryption this version does not decrypt), `ErrPasswordRequired` (encrypted, no password), `ErrWrongPassword` (the checksum or authentication tag does not match the password given), `ErrLimitExceeded` (also: the manifest asks for more key-derivation work than the caps below), `ErrNoPartsSelected`. When `Extract` fails because its input could not be read, `errors.Is` finds both `ErrMalformed` and the reader's own error; when the context is done, the error is the context's.

The library sets no limit of time of its own: a program sets one by giving `Extract` a context with a deadline (`context.WithTimeout`), and a service that reads untrusted files must.

## Encryption

With `Options.Password`, an encrypted package is decrypted:

- AES-CBC (256, 192 or 128-bit) with a PBKDF2 key, from a SHA-1 or SHA-256 start key, checked by `SHA1/1K` or `sha256-1k` checksum: what ODF 1.2 and 1.3 packages hold, and what LibreOffice writes by default.
- The `encrypted-package` member of ODF 1.4, which holds the whole package: AES-GCM with an Argon2id key (LibreOffice's experimental `loext:` parameter names and ODF 1.4's `manifest:` ones). Argon2id and BLAKE2b are in `internal/argon2`, written from RFC 9106 and RFC 7693.
- Blowfish CFB (ODF 1.0 and 1.1, OpenOffice.org 1 and 2) with a PBKDF2 key from a SHA-1 start key, in `internal/blowfish`. Its tables, the hexadecimal digits of pi, are computed with `math/big` on first use, not typed in; the tests check them and Schneier's test vectors.

A member whose start key is SHA-1 and which the key and checksum the manifest names do not open is tried as LibreOffice tries it (`ZipPackageStream::getDataStream`), in its order: with the start key, and a `SHA1/1K` checksum, taken with the SHA-1 of StarOffice and OpenOffice.org, which differs from SHA-1 for data whose length modulo 64 is 52 to 55 (LibreOffice bug tdf#114939: a password of such a length, or a member whose encrypted data is under 1 KiB and of such a length); with a SHA-256 start key, as LibreOffice up to 3.6 wrote some files; and with that SHA-1 of the password in Windows-1252 (a character it does not have as `?`), as OpenOffice.org 1 did. A member opened so is said in `input.repaired` (severity warning), with the number opened each way. Each way's key derivation counts against the caps below, and a key one way gives that another already gave is not derived again: a wrong password costs up to three derivations more for the member it is tried on, one more for a password of fewer than 52 ASCII characters (the first way's key is then the declared one, and only its checksum is taken again; the last way's is the first's).

A decrypted document has `Metadata.Encrypted` set and the info warning `input.decrypted`, which names the cipher and key derivation. An algorithm, key derivation or checksum other than these gives `ErrUnsupported`. Without a password an encrypted file is `ErrPasswordRequired`; a password is never guessed. The password is passed to embedded documents as core says; objects inside an encrypted package are decrypted with it. `Metadata.Encrypted` is set on a decrypted document.

The manifest sets the cost of a key, so it is capped: PBKDF2 at 10 million iterations for a member and 30 million for a package; Argon2id at 256 MiB of memory, 64 passes, 64 lanes, and memory times passes at 1 GiB for a key (2 GiB for a package). Inflated bytes of decrypted members count against `MaxDecodedBytes` like any others. An encrypted member that the archive also compresses (writers store them) may inflate to no more than the size of the package before it is decrypted; past that the package is damaged (`ErrMalformed`). ODF 1.4's inner package, decrypted and inflated, may be no larger than `MaxInputBytes` (counted as it is inflated; `ErrLimitExceeded` past it), and its members share the outer package's key-derivation caps. Deriving a key stops with the context's error once the context is done or its deadline has passed, whether or not the context says so yet: PBKDF2 looks every 4,096 iterations, and Argon2id every 1,024 blocks it makes and before each mebibyte of its memory it allocates.
