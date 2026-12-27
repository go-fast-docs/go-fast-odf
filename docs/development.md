# Development

## Corpus test

`TestCorpus` runs every odt, ods, odp, odg and flat file of the public corpus (`GOFAST_CORPUS`, else `../.testdata/corpus`; skipped when absent) under `dev/` and `heldout/`, each with a 10 s limit, 32 MiB of text and 512 MiB of decompression, and logs a tally per set (files, results and errors by kind, blocks and files by display reason, warnings by code). It fails on a panic, a Validate failure or a timeout. With `-v` it also lists each display reason in `dev/` files with an excerpt. Held-out files are counted, never shown.

## Fuzzing

```
go test -run '^$' -fuzz '^FuzzContent$' -fuzztime=20s .
```

Targets: `FuzzExtract` (whole files), `FuzzContent`, `FuzzSheet`, `FuzzSlides`, `FuzzDrawing`, `FuzzStyles`, `FuzzMeta`, `FuzzManifest`, `FuzzFlat`, and in `internal/odpkg` `FuzzEncryptionData` (a manifest's `manifest:encryption-data` and the encrypted member's bytes, with the key-derivation caps lowered so each input is cheap). The input of a stream target (all but `FuzzExtract` and `FuzzEncryptionData`) is the inside of a stream's root element (the target writes the root and its namespace declarations), and the packages it builds store their members uncompressed. Both matter: the fuzzing engine minimises each input that finds new coverage at a cost that grows with the square of its length, and with whole streams of 1–2 KB in compressed packages a worker spent nearly all its time minimising. `TestMutations` runs a seeded set of mutations of every target of the root package under plain `go test`. Every target in `.github/fuzz-targets.txt` is fuzzed for 20 seconds on every change of code, and for 10 minutes on Mondays while the code changed since the last such run that passed (on the first Monday of the month otherwise), each run going on from what the earlier runs found.

## Provenance

XML is read with go-fast-core's `xmlscan`, strings are cleaned with its `clean`, and display reasons are placed by its `blocktext`; this library's copies of `xmlscan`, `clean` and the former `hidden` package, from go-fast-ooxml (same author and licence), were merged into go-fast-core (see `NOTICE`). Paragraph text is built by go-fast-core's `blocktext`. Zip recovery is go-fast-core's `ziprecover`.
