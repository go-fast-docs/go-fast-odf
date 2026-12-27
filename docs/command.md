# The command

## Command

`go install github.com/go-fast-docs/go-fast-odf/cmd/gofastodf@latest`

```
gofastodf [flags] file-or-directory...
  -format json|markdown|html|text   -parts 2-5   -images meta|data|files|none  -images-dir DIR   -password P
  -spans  -cells  -rounded  -unused-masters  -furniture  -stored[=kinds]  -part-markers  -loc-markers  -fragment  -children[=separate]
  -exclude-display[=reasons]  -exclude-notes[=kinds]  -emphasis=false
  -max-cells N  -max-decoded-bytes N  -max-text-bytes N  -timeout D  -o file  -quiet  -version
```

A directory stands for the files in it and below it whose names end in `.odt`, `.ott`, `.odm`, `.ods`, `.ots`, `.odp`, `.otp`, `.odg`, `.otg`, `.fodt`, `.fods`, `.fodp` or `.fodg` (in any case), LibreOffice's `.~lock.` files left out; other files in it are not read, `.otm` and `.oth` among them. A file named on the command line is read whatever its name. With one input the JSON is indented (unless `-children=separate` makes more than one document of it); with several, each document is one line.

Documents go to standard output; warnings of severity error go to standard error; the exit status is 1 if any input could not be read, 2 for a usage error. `-password` is also tried on embedded documents. `-unused-masters` sets `Options.UnusedMasters` (off by default): the master pages of a presentation or drawing that no slide or page uses are read, into the stored part as `master` (see [How a presentation maps](presentations.md#how-a-presentation-maps)). `-version` prints the module version the command was built from.

`-timeout` is the longest one file may take, with the files embedded in it (a duration such as `10s`; 30s by default, `0` for no limit): one that takes longer fails with a line that names it and the limit, nothing of it is written, and the next is read. The default comes from measurement: on a Raspberry Pi 4 with 2 GB the slowest legitimate file that fitted in its memory took 23.8 s beside other work; a PDF report of 423 MB, read there with `GOMEMLIMIT=1000MiB`, took 36.7 s and needs a longer `-timeout` on such a board.

The command reads embedded documents: an object whose media type is one of the OpenDocument formats this library reads (`application/vnd.oasis.opendocument.text`, `-spreadsheet`, `-presentation`, `-graphics`, their templates, master and web variants and flat forms) is extracted with this library, as deep as core's `Limits.MaxDepth` (default 4) allows. Anything else (an OLE object, for one) is listed in `Children` with `child.unsupported` and not read: the umbrella command `gofast` of [go-fast](https://github.com/go-fast-docs/go-fast) reads documents with files of other formats in them. The text drawn in the picture of a document that the command reads is left out (`Options.ChildReads`), as the document has it. It is given where the document is encrypted, and where `-children=false` leaves the documents out of Markdown, HTML and text.

The render flags are the series' shared ones (go-fast-core's documentation, "Commands") and affect Markdown, HTML and text only; JSON always has everything:

| Flag | Meaning |
|---|---|
| `-furniture` | include running headers and footers |
| `-stored[=kinds]` | in Markdown, HTML and text, include stored data (data the file keeps but shows nowhere): all of it, or with =kinds only those kinds (such as field_code, document_variable, defined_name). Alone, `=true` or `=all` mean every kind; `=false` or `=` none; kinds are separated by `,` or `+`; an unknown kind is an error listing the kinds (exit status 2) |
| `-part-markers` | put a line before each part saying which part it is |
| `-loc-markers` | put a line before each block saying where it is in the source (its part, then cell range, box, byte offset and length, anchor, as the JSON's `loc` gives them), so that a chunk keeps its citation; in HTML these are data attributes of the block's element |
| `-fragment` | in HTML only: write one `<article>` to put into another page, not a page of its own |
| `-children` (default true) | include embedded documents, each after a line naming it (`[child 1: Object 1]`); `-children=false` leaves them out; `-children=separate` writes each, at any depth and in every format (JSON too), as a document of its own after its parent, its `source.origin` saying where it stands (with one input, the JSON is then one line per document) |
| `-emphasis` (default true) | in Markdown and HTML, write bold, italic, struck out, code, superscript and subscript text as such, and in Markdown escape the characters of the text that would be read as markup within a line; `-emphasis=false` leaves both out and keeps the links |
| `-exclude-display[=reasons]` | leave out what the file declares not displayed: all of it (`-exclude-display`, `=true`, `=all`), or only those reasons (`=hidden`, `=no_ink`, `=hidden,no_ink`; comma or `+`); `=false` or `=` is off; any other value, `unknown` included, is an error |
| `-exclude-notes[=kinds]` | in Markdown, HTML and text, leave out notes: comments, text that tracked changes removed, speaker's notes and the rest, or only the kinds named (`=comment,deletion`); JSON always has everything |

`-spans` reports bold, italic and the like, and links, as spans; it is on for Markdown and HTML, which write them, unless `-spans=false` is given. `-images files` saves the pictures to files, which Markdown, HTML and JSON (`src`) link to: in the folder `-images-dir` names, which stands for `-images files`, or beside the output, `report.images` for `-o report.md`. A picture has one file, named after its bytes, and nothing in the folder is ever replaced (go-fast-core's documentation, Images). A picture with no file and no address of the web is the comment `<!-- image -->` in Markdown, with its alternative text on the next line, as a link where the picture stands in one.
