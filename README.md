# go-fast-odf

Reads OpenDocument files, those of LibreOffice and OpenOffice, into structured documents: text, tables, slides, notes and pictures, each block traced to its source. The library uses the standard library and go-fast-core only.

**Status: v0.17.0 (2026-12-27), on go-fast-core v0.18.0 (schema 0.5).** The module is before v1.0: a minor version may change the Go API. What changed in each release is in [CHANGELOG.md](CHANGELOG.md), and what is not yet released in [`changelog.d`](changelog.d).

## What it reads

| Files | |
|---|---|
| `.odt`, `.ott`, `.odm`, `.otm`, `.oth` | text documents, templates, master documents, web pages |
| `.ods`, `.ots` | spreadsheets |
| `.odp`, `.otp` | presentations |
| `.odg`, `.otg` | drawings |
| `.fodt`, `.fods`, `.fodp`, `.fodg` | the same as one XML file |

Files protected with a password are read with it. Not read: charts, formulas, images and databases saved as documents of their own, and the formats of OpenOffice.org 1 (`ErrUnsupported`).

To read files of every format, archives among them, use [gofast](https://github.com/go-fast-docs/go-fast), the command and package that bring the libraries of the series together.

## Use it from Go

```sh
go get github.com/go-fast-docs/go-fast-odf
```

```go
import "github.com/go-fast-docs/go-fast-odf" // package gofastodf

doc, err := gofastodf.ExtractFile(ctx, "report.odt", nil)
if err != nil {
	return err
}
fmt.Println(doc.Markdown())
```

The format is told by the content, never by the name.

It needs Go 1.26 or later. The document is the same for every library of the series; [go-fast-core](https://github.com/go-fast-docs/go-fast-core) says what it holds.

## Use the command

```sh
go install github.com/go-fast-docs/go-fast-odf/cmd/gofastodf@latest

gofastodf report.odt                          # JSON
gofastodf -format markdown slides.odp
gofastodf archive/ > archive.jsonl             # every OpenDocument file below a folder, one line each
```

| Option | |
|---|---|
| `-format` | `json` (the default), `markdown`, `html` or `text` |
| `-o FILE` | write to a file |
| `-parts 2-5` | only these sheets or slides |
| `-images` | `meta` (the default): a block for each picture. `data`: the bytes too, in JSON. `files`: pictures saved to files that the output links to. `none`: no pictures |
| `-spans` | bold, italic and links as spans in JSON; Markdown and HTML have them anyway |
| `-cells` | formulas, types and stored values of cells, in JSON |
| `-rounded` | numbers as the document shows them, not with every digit stored |
| `-exclude-display` | leave out what the file declares hidden or drawn with no ink |
| `-exclude-notes` | leave out comments, deleted text and other notes |
| `-stored` | include what the file keeps but shows nowhere (field codes, variables) |
| `-children=separate` | write each embedded file as a document of its own |
| `-password` | for encrypted files |
| `-timeout 10s` | the longest one file may take (30 s by default) |

`gofastodf -h` lists every option, and [The command](docs/command.md) explains them.

## What to know first

- **A sheet, a slide or a page of a drawing is a part**; a text document has one part, its body, since the file does not say where its pages end.
- **Cells are text as shown**, but with every digit that is stored; `-rounded` gives what the document shows.
- **List numbers are counted as LibreOffice shows them**, and are in `Marker`, not in the text.
- **Every block can be cited**: by its bytes in the file's XML, and by its cells or its box where it has them.
- **Damage is a warning, not an error.** What can be read is returned, and `Warnings` say what could not.
- **Hidden content is given, and marked.** What the file declares not shown carries `Display`, and can be left out. Nothing is judged from how it looks.
- **Nothing is run and nothing is fetched**, and there is no OCR.

## Limits

What a file may cost is bounded, and a document that reaches a limit is cut there, with the warning `limit.exceeded`. By default a file and what is embedded in it may hold 256 MiB of text and 8 times the size of the file (`Limits.MaxTextBytes`) and decompress to 2 GiB (`Limits.MaxDecodedBytes`). [Limits](docs/limits.md) lists the others. The library sets no limit of time: give `Extract` a context with a deadline where strangers send the files. [SECURITY.md](SECURITY.md) says what is promised about such files.

## Speed

In [the comparison of the series](https://github.com/go-fast-docs/go-fast/blob/main/bench/speed-2026-12-26/REPORT.md) (2026-12-26), reading the text took, with one worker and with 24: ODT 0.53 and 0.24 s (Kreuzberg 0.67 and 0.24 s), ODS 1.32 and 0.73 s (calamine 2.18 and 1.28 s), ODP 0.24 and 0.04 s (odfpy 5.81 and 0.68 s). [Speed and memory](docs/speed.md) has more, and how to trade memory for time.

## Documentation

- [Using the library](docs/library.md): functions, errors, encrypted files
- [The command](docs/command.md)
- [Text documents](docs/text-documents.md)
- [Spreadsheets](docs/spreadsheets.md)
- [Presentations and drawings](docs/presentations.md)
- [Embedded objects, forms and flat files](docs/embedded.md), and what is not read
- [The data of a picture](docs/pictures.md)
- [What the file declares](docs/display.md) about what is shown
- [Warnings](docs/warnings.md): every code and what it means
- [Limits](docs/limits.md)
- [Development](docs/development.md): the corpus, fuzzing, sources

The documentation of each function is on [pkg.go.dev](https://pkg.go.dev/github.com/go-fast-docs/go-fast-odf).

## Licence

Apache License 2.0, see [LICENSE](LICENSE), with the credits to keep in [NOTICE](NOTICE). Releases up to v0.17.0 were published under the MIT License and stay under it. The licence does not cover the go-fast name and logo: [TRADEMARKS.md](https://github.com/go-fast-docs/go-fast/blob/main/TRADEMARKS.md) says what they may be used for.
