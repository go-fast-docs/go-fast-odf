# Changelog

## v0.18.0 (2026-12-27)

- **The licence is the Apache License 2.0**, where it was MIT. Commercial use, changes and forks are free as before, and nothing you build with it has to be opened. New are a grant of patent rights, credits in `NOTICE` that stay with every copy, a note in files that somebody changed, and the plain statement that the licence gives no right to the go-fast name and logo ([TRADEMARKS.md](https://github.com/go-fast-docs/go-fast/blob/main/TRADEMARKS.md)). Releases up to v0.17.0 stay under MIT.
- **On go-fast-core v0.19.0** (was v0.18.0), under the same licence. The code is the same.

## v0.17.0 (2026-12-27)

- **A paragraph in the style Caption, or in one based on it, as LibreOffice's Figure and Table are, is a `caption`**, where it was a `paragraph`. The text, and the Markdown written of it, are the same; in HTML it is `<p class="caption">`. In a list, a table cell, a header or a note it is what it was. The four word-processing libraries change together, by the one table of style names in go-fast-core (`KindOfStyle`).
  - New cases in `TestStyleKinds`; they failed before the change.
- **Text that a tracked change removed is struck out in Markdown** (`~~March~~`), where it stood as an ordinary paragraph; HTML had it in `<del>` already.
- **`-exclude-notes[=kinds]`** (`RenderOptions.ExcludeNotes`, `ExcludeNoteKinds`) leaves notes out of Markdown, HTML and text: comments, deleted text, speaker's notes, or only the kinds named, as in `-exclude-notes=comment,deletion`.
- **On go-fast-core v0.18.0** (was v0.16.0).

## v0.16.1 (2026-12-27)

- **The comparison with other tools is the one of the series.** The older one of this repository (`bench/`) is removed; the README links to the figures measured with gofast v0.16.0.
- **`SECURITY.md`** says what the library promises about files from strangers, what it leaves to the caller, and how to report a problem.
- **The package documentation has an example that runs** (`ExampleExtractBytes`).
- **Comments and names say what is so now.** Comments that named phases of the work, tests that no longer exist or people are corrected, and parameters, results and functions nothing used are gone.
- **The code is written as Go 1.26 has it.** `go fix` was run over it (`min` and `max`, ranges over numbers and the like). Nothing it gives changes.
- **The workflow that fuzzes is named Weekly.** It was still named Nightly, and has run once a week since 2026-12-24.
- **The reader that keeps a read's error comes from go-fast-core** (`input`), and the command's `-timeout` too. What the library gives is the same.
- **On go-fast-core v0.16.0** (was v0.15.0), which counts a reference to white space outside the root element of an XML file (`&#32;`) as text outside it.
- **The README is short, and what it said in detail is in `docs`**, in a file for each subject: the command, the library, how each kind of file maps, the warnings, the limits, speed. The detailed text is what it was, but for its references to other sections, which are links now.

## v0.16.0 (2026-12-23)

- **A spreadsheet's numbers have every digit the file stores.** A cell
  was written with the text the file states for it, which is rounded: 841
  for a value of 840.582, with nothing in the output to say so unless
  `Options.Cells` was set. It is now `840.582`, and `29.536178%` in a cell
  that shows 29.54%, in the form of the text the file states, decimal
  comma included. A chart's data follows the same rule. Dates are
  unchanged. `Options.Rounded`, and `-rounded` in the command, give the
  numbers as before, as the cells show them.
- **The name of a sheet is written in Markdown, plain text and HTML**, as a
  heading of level 2 before the sheet's first block (in plain text a line
  of its own), by go-fast-core v0.15.0. It was only in the JSON
  (`Part.Name`) and in the comments of `PartMarkers`.

## v0.15.0 (2026-12-22)

- A shape whose coordinate is so large that a hundred times it does not fit a 64-bit integer (a connector from `199999999999999999999999999cm`) had a box with a corner on the wrong side of the other, which the document contract forbids (`bbox has negative size`): the corner was rounded through such an integer. It now stays as written. A box with a corner that is no number, which two lengths near the largest there is can add up to, is left out. Found by the nightly fuzzing of `FuzzDrawing`; the input is kept. New `TestRectOfHugeLengths`.
- **The command writes HTML**: `-format html`, a page for one document and one page of all for several. It has what the Markdown has,
  and merged cells, underlining, the numbers of a list and the places that links lead to (go-fast-core's README, HTML).
  `-fragment` writes an `<article>` in place of a page, and with `-images files` or `data` drawings of Windows (WMF, EMF) are SVG.
- go-fast-core is v0.14.0. Its room for making pictures as the document shows them is 16 times `MaxDecodedBytes`, from 8.

## v0.14.0 (2026-12-20)

- **Pins go-fast-core v0.12.1 (from v0.10.0)**: `gofastodf` takes its shared flags for formatting and pictures (README; go-fast-core's README, Inline Markdown, Images and Commands).
  - **Markdown has the formatting and the links of the document: `-spans` is on for it, and `-emphasis` with it.** `-emphasis=false` leaves out bold, italic and the like and keeps the links; `-spans=false` leaves out the links of text too, and gives the text as it was but for pictures and the end of a heading like `Code #`, now `Code \#`. No option brings back two things: the line of a picture with no address was `![](its ID)`, a link that led nowhere, and is `<!-- image -->` with the alternative text on the next line, as a link where the picture stands in one; and a link to a script (`javascript:`, `vbscript:`, `data:`), which `-spans` wrote, is its text alone. The Markdown a Go program gets has the formatting when it sets `Options.Spans`, and the escapes in any case; `RenderOptions.NoEmphasis` leaves both out.
  - The Markdown of the 3,975 development files grows by 0.4%. In JSON only pictures change, as the next entries say.
  - **`-images files` and `-images-dir` save pictures to files, which Markdown and JSON link to.** A picture has one file, named after its bytes; nothing in the folder is ever replaced or removed; a document whose picture cannot be saved fails and is not written.
  - New `TestPicturesAndFormatting` in the command.
- **The text drawn in WMF and EMF pictures is read, in every kind of document.** It was left out without a word. It is a `note` of type `picture_text` after the picture, with the picture's place, for every value of `Options.Images`: the labels of a diagram, or the cells of a worksheet that a slide shows. A drawing that is shown many times has it once. Of 3,975 development files, 22 have 45 such notes.
  - Whether a picture is such a drawing is told by its bytes: many have no extension, or that of another format. With `ImagesNone`, the first bytes of every picture are read for that, and these drawings whole.
  - A drawing whose records are of EMF+ alone, that is damaged, or whose text cannot be turned into characters is counted in `input.unread_content`.
  - These drawings are now read with `ImagesMeta` and `ImagesNone` too, each once, and what they expand to counts against `Limits.MaxDecodedBytes`.
- **A WMF or EMF picture that paints one bitmap and nothing else is given as that bitmap**, a PNG turned as the document shows it, with `-bitmap` in its `Image.ID`. It was given as the WMF or EMF file.
- **The `MIME` of these pictures is `image/wmf` or `image/emf`**, the registered names. It was what the manifest states or the extension says, such as `image/x-wmf`, or nothing in a flat file.
- **A WMF or EMF picture that the document crops says how much is cut off**, in `Image.Crop`, where the file states the size of the drawing (an EMF, a placeable WMF), and one that is a bitmap alone gives the whole bitmap, with `Image.Crop` on the bitmap's size. Nothing said that it is cropped. None of the development files crops one.
- **The picture of an embedded object names the file it stands for wherever it stands.** In a group, `Attrs["child"]` was on the first picture of the group, which may be another, and the pictures of the second and later objects had none or a wrong number; where an object is shown again, its picture had none. Where `Options.ReadsChild` says that the file is read, the text drawn in its picture is left out. The label of an icon is given all the same: the file does not have it.
  - The command sets `Options.ChildReads` for the OpenDocument files it reads that are not encrypted. With `-children=false` in Markdown and text, which leaves the embedded files out, the text is given. Of the 45 notes of the development files, 1 is left out.
  - New `TestPreviewText` and `TestReads` of the command.
  - New `TestDrawings`, `TestDrawingNotRead`, `TestObjectPictures`, `TestDrawingLimits`.
- **The data of an image is the picture as the document shows it, in every OpenDocument format.** `Options.Images` at `ImagesData` gave the picture as the file stores it: a photograph taken with the camera on its side, which the document turns upright, came out lying down. It is now turned and mirrored as the document shows it, to the nearest of the eight positions that right angles and mirrors give (go-fast-core's README, Images). A picture shown as it is stored is still the file's own bytes, but for a JPEG of printing inks (below).
  - **The ID of an image says its position** where that is not the one it is stored in: `-r90`, `-r180`, `-r270` (turned clockwise), `-m` (mirrored), `-m90`, `-m180`, `-m270` after the name of the resource. A picture shown in two positions is two images, each with its data once. A program that takes the ID for the name of a member of the file takes the position off first. `Image.Width` and `Image.Height` are those of the picture as it is shown, with `ImagesMeta` too.
  - The schema version is 0.5 (go-fast-core): `id`, `width`, `height` and `data` of an image were those of the picture as the file stores it. What cannot be given as the document shows it has the ID and the size of the picture as it is stored.
  - New warning `image.as_stored` (severity `warning`): an image is turned or mirrored in the document and its data is not, and why: its format is not decoded here (only PNG and JPEG are), it is damaged, or a limit leaves no room for it.
  - A PNG that is turned is written with the same pixels, a JPEG again at quality 92; a photograph of 8 megapixels takes about a quarter of a second as JPEG and a second as PNG. Nothing is decoded without `ImagesData`, or for a picture shown as it is stored that is not a JPEG of printing inks.
  - The frame's `draw:transform` and its style's `style:mirror` are followed. A group's transform, and a mirror for the pictures of odd or even pages alone, are not: none of the files looked at turns a picture so.
  - The data of a picture is with the first block that shows it, in the order of the document. The data of a picture on a master page came again with every slide that shows it: of 85 development presentations 18 lose 977 such repeats, and the first slide keeps the data.
  - New `TestPictureAsShown`, `TestPictureAsShownOnEverySlide`, `TestPictureAsStored`, `TestPictureAsShownCancelled`; they failed before the change.
- **`Image.Crop` says what a document cuts off a picture, and the picture is given whole, as before.** The data was the whole picture, and nothing said that the document cut a part off it, so a program could not tell what the page hid from what was never there. `Image.Crop` says what is cut off, and a program that wants the part shown cuts it itself.
  - **`Image.Crop` says what is cut off** at each side, as parts of the picture stored, and the size of that picture, with `ImagesMeta` too; it is absent for a picture that is not cropped. `Image.Width` and `Image.Height` are those of the whole picture, and a crop changes neither the ID nor the data: the ID of a cropped and turned picture is the name of the resource and its position alone (`Pictures/photo.jpg-r90`).
  - The sides are those of the picture before the turn, as the document cuts it: to cut it as the page shows it, cut first and then turn. A border that a document adds (a side below zero) is not stated, a crop of less than half a pixel is none, and a picture shown in another shape than a rectangle has the rectangle around that shape as its crop.
  - Read is `fo:clip` of the frame's style or of the nearest parent that has one. It is measured on the picture at the size its file says it has (the resolution of a PNG or of a JPEG's JFIF segment), at 96 pixels to an inch where it says none. Of the development files, 43 of 2521 texts, 11 of 1303 sheets and 9 of 85 presentations crop a picture.
  - A picture whose size cannot be read here (a metafile) has no `Image.Crop`, as how much of it is cut off is not known; with `ImagesData`, `image.as_stored` says that it is cropped.
  - New `TestPictureCropped`, `TestPictureClip`; they failed before the change. New `TestPictureNames`: a picture whose own name ends as a turn or a crop does has `-r0` after it, so that it is not taken for another that is turned or cropped.
- **A JPEG of printing inks (CMYK) is given as an RGB JPEG**, also where the document neither crops nor turns it: the data was the file's own bytes, of which few programs show the colours and some show them inverted.
  - `Image.ID` and the size are the same as before. The colours are made as go-fast-pdf makes them (`picture.Inks`), not by the profile in the file. One that cannot be decoded, or that a limit leaves no room for, is given as it is stored, with `image.as_stored`.
  - Of the development files, 11 of 2521 texts and 7 of 1303 sheets have one.
  - New `TestPictureInks`; it failed before the change.
- **Pictures that are turned or made RGB are made several at a time**, on the workers of `Options.Workers` (go-fast-core, `picture.NewDelivery`), with up to 256 MiB for all that are made at once. The document and its warnings are the same with any number of workers.
  - New `TestPictureAnyWorkers` and `TestPictureInLastPart`.

## v0.13.0 (2026-12-16)

- **`gofastodf -cells` is described as the other commands describe it.** The flag's help read "report the formulas, types and stored values of spreadsheet cells"; it now reads "report what the cells of a spreadsheet hold besides what they show: formulas, types and stored values", the sentence `gofastmsbin` and `gofastooxml` have, with OpenDocument's word for the file (a spreadsheet, where theirs is a workbook). The flag does what it did.
- **`part.no_text` and `part.image_only` do not depend on `Options.Cells`.** A sheet that holds only cells that show nothing had `part.no_text` without the option and lost it with the option, as it then has table blocks, all of empty text; a sheet of pictures and such cells lost `part.image_only` the same way. The warnings state what the sheet shows, and an option that adds details must not change them: a sheet now has each with `Options.Cells` in exactly the cases it has it without, decided from what the sheet shows and not from whether it has blocks. The tables of cells that show nothing are still given, and the code, the text and the location form of the warnings are unchanged. Where only those tables are thinly spread and written as one table per run of cells, `table.region_split` is still said, after `part.no_text`.
  - New `TestNoTextTheSameWithCells` (a sheet of only such cells, of each kind, has the warning with the option and without, and its tables with it; a sheet with one shown cell has no warning either way; a picture and such a cell; such cells thinly spread); it failed before the change. The fuzz targets that read with `Options.Cells` now read their input once more without it and check that `part.no_text` and `part.image_only` are the same on every part.
  - Over the shared corpus's spreadsheets (38 development files, 14 held-out, 0 missing), with `-cells`: 1 sheet of 1 development file gains `part.no_text` (its one cell is a formula whose result is stated as text, and empty), and no held-out sheet.
- **With `Options.Cells`, every cell that stores a number, a date, a time or a truth value has its type in `Table.Cells`.** The type was given only where the text does not show the value in full, so a number shown as `5` had no entry, and a formula with such a result had its formula and no type. go-fast-core's `CellDetail` has the type as the kind of value the cell stores, and the value only where the displayed text does not show it in full, and go-fast-ooxml and go-fast-msbin give them so. The type is now given for every cell whose `office:value-type` states a value that is not text (`float`, `percentage`, `currency`: `number`; `date`, `time`: `date`; `boolean`: `bool`); the value is given exactly as before. A cell of text has no type, as before, nor has a cell with a value type, no value and no text. An entry with a type alone takes nothing from `MaxTextBytes`, and its cell counts against `MaxCells` once, as it does without the option and as go-fast-msbin counts it. JSON without `Options.Cells`, Markdown and text are unchanged.
  - New `TestCellTypeOfEveryStoredValue`; it failed before the change. `TestValueShownAsNothing`, `TestValueShownAsNothingInAFlatFile` and `TestCellDetailsOfCellsThatShowNothing` expected no entry, or no type, for a number or a date shown in full, and now expect its type.
  - Over the same files with `-cells`: 17 development files change by this alone, 5,039 cells gaining an entry with a type alone (5,009 `number`, 30 `date`) and 21 entries that had a formula gaining their type (19 `number`, 2 `date`); 7 held-out files change, compared by hash and by counts and not opened (356 new entries, 60 entries gaining their type). JSON with `-cells` is 1,689,159 bytes for the development files against 984,450 before. JSON without `-cells` and Markdown are the same for every file of both sets.
  - Speed, on one thread, runs of 3 s on a busy machine. `BenchmarkExtract/ods`, which reads without `Options.Cells`: 157.1 and 157.3 µs a file on the main branch, 157.2 and 162.8 µs here, with the same memory (81,079 bytes and 696 allocations a file). With `Options.Cells`, the development file that gains the most entries (4,343, in 2,902 tables), one run a side: 5.22 ms, 7,085,634 bytes and 33,826 allocations on the main branch, 5.79 ms, 7,407,079 bytes and 36,725 allocations here: one allocation a table for its entries, which it did not have. A cell's type is kept in the cell as it is read, in room the cell had, so a cell with a type alone costs no allocation and a sheet's cells are held at the same 48 bytes each.
- **README: a date, a time or a truth value displayed as nothing.** Such a cell (its `text:p` present and empty) is written in full and declared `hidden`, whatever its value; only a number that is zero gives an empty text, with `number` and its value in its entry. The README now says why: the library reads no number styles, no file has been seen that displays a date, a time or a truth value as nothing, and writing the value in full with `hidden` loses nothing. No code changes by this.
- **The warning of the limit on cells names its field**, as those of the limits on text and on decoded bytes do: "the limit on table cells (Extractor.MaxCells) was reached". The line on standard error for such a file can then name the option that raises it, `-max-cells`. The text of that `limit.exceeded` changes; its code and the document do not.
- **With `Options.Cells`, a spreadsheet's cell that shows nothing keeps what it holds, and the tables keep their shape.** A cell with no text that holds a formula (one whose result the file states as text, and empty, or one the file states no value for, as LibreOffice Calc stores `=""`) was kept among the cells that show something, so it joined the tables beside it: `1`, such a formula and `2` in a row were one table with `Options.Cells` and two without, and the Markdown and the text of a sheet differed with the option. Such cells are now kept apart, as go-fast-msbin keeps those of an Excel workbook: a table whose rectangle covers one gives its entry in `Table.Cells`, among those of its other cells in reading order; those outside every table make tables among themselves, of empty cells with their entries, by the rule the other cells do, each standing among the sheet's blocks at its first cell; the other tables are as without the option. A hidden row or column declares such a table `hidden` as any other, and the entries take from `MaxTextBytes` what they hold. OpenDocument differs from a workbook in three things, said in the README and in the code: what says that a value shows nothing is the empty paragraph the file states for it, not its data style (below); an empty cell that a merge starts at is a cell of its table with and without the option, as the file declares the merge, and keeps its entry there; and a formula can be stored with no value stated, whose entry has the formula and no type, as the file gives none.
  - **A formula that shows nothing and whose result the file states as text (`office:value-type="string"`) has a result, the empty string.** Its entry keeps its type, `text` (it had none), as go-fast-msbin gives it, and it is no longer counted in `table.formula_no_value`, with and without `Options.Cells`, as go-fast-ooxml does not count it. Nor is a formula with no value whose cell has a `text:p` with nothing in it, as LibreOffice Calc stores `=""` (`table:formula="of:=&quot;&quot;"` and `<text:p/>`): the file states its displayed text as nothing, the signal a value shown as nothing has, so it has a result; its entry is unchanged, the formula and no type. The warning is for a formula with no value and no `text:p` at all, as before. A sheet that held nothing but formulas no longer counted, and had that warning, now has `part.no_text` without `Options.Cells`, as any sheet with no block and no other warning.
  - **A value that its format shows as nothing is not given as if it were shown.** A cell with a stored value (a number, a date, a time, a truth value) whose displayed text the file states as nothing, a `text:p` with nothing in it, as LibreOffice Calc writes a number under the format `;;;` or a zero under a format that shows no zero, was given as its stored value, as a cell with no paragraph is: `5` and `0` where the sheet shows two empty cells. As in go-fast-msbin, a value that is not zero is still written in full and is now declared `hidden`; a number that is zero has no text, is not hidden, and with `Options.Cells` keeps its type, its value and its formula as a cell that shows nothing. The data style is not read: the empty paragraph says it. A cell with a value and no `text:p` shows its value, as before. A date, a time or a truth value so stated is written in full and declared `hidden` whatever its value. A covered cell and a flat file's cell are read the same.
  - New `TestCellDetailsOfCellsThatShowNothing` (the formula `=""` as LibreOffice Calc stores it, one whose result is stated as text and one with no paragraph, each in a table, alone, the only cell of a sheet, a column of ten, between two values in a row and in a column, beside a table and in it; the tables, the Markdown and the text the same with the option and without), `TestLoneCellThatShowsNothing` (a hidden row, a hidden column, the text budget), `TestCellThatShowsNothingInATableTakesFromTheBudget`, `TestMergedCellThatShowsNothing` and `TestFormulaWithAnEmptyParagraphHasAResult` (a sheet of each of the two formulas with no value, one of both, which counts those with no paragraph only, and the same with a value type stated); they failed before the change. `TestFormulaNoValue` has a formula whose result is stated as text, and empty, and one as LibreOffice Calc stores `=""`, neither counted, beside the three with no paragraph, which are; it counts its formulas over the sheet's four tables, where they were in one. New `TestValueShownAsNothing` (the three cells of a file LibreOffice Calc saved, with its styles, in a table, in a column and alone, with `Options.Cells` and without; values with no paragraph, unchanged; formulas; a percentage, a currency, a date, a time and truth values; a covered cell) and `TestValueShownAsNothingInAFlatFile`; they failed before the change. A seed of `FuzzSheet` has such cells.
  - Over the shared corpus's OpenDocument files (192 development, 68 held-out, 0 missing), the command of the main branch against this one: Markdown is unchanged; in JSON 2 development files change, each by one sheet that loses `table.formula_no_value` (one whose one cell is a formula whose result is stated as text, and empty, which has `part.no_text` in its place; one with a formula `=""` stored with an empty paragraph); in JSON with `-cells` 3 development files change: those two (the first's entry gains the type `text`), and, the second among them, two whose cells that show nothing no longer join tables (three tables become four, and one becomes three, as without `-cells`; the entries are the same, 2 in each). The warning is raised by 3 sheets of the development files on the main branch and by 1 on this one (two formulas with no paragraph), and by no held-out sheet on either. No file changes by the value shown as nothing: no cell of the 38 development spreadsheets has a stored value and an empty paragraph (7 cells of one file have a value and no paragraph, 4,796 have it as displayed). No held-out file changes in any form, compared by hash and not opened.
  - Speed, `BenchmarkExtract/ods` on one thread, one run of 3 s a side on a busy machine: 163.8 µs a file on the main branch and 169.1 µs on this one, with the same memory (81,079 bytes and 696 allocations a file); a difference of 3 % is within what one run can tell.
- **go-fast-core v0.8.0** (schema 0.4, unchanged). What `Markdown()` writes changes with it, as core's changelog says: a footnote is a paragraph that begins with its escaped marker (`\[^1]: text`, CORE-R3), each list item is an item of its own, written under its parent's text, its marker kept as text where Markdown reads none (`- (1) item1`, CORE-R8), and a line that begins `<` and may start an HTML block is escaped (`2) \<Cntrl+c>`, CORE-R2). JSON is unchanged. No test or golden file of the library expected the old output.
  - Over the shared corpus's OpenDocument files (192 development, 68 held-out, 0 missing; the library has no corpus of its own), the command of the main branch against this one, in JSON, JSON with `-cells -spans` and Markdown: JSON the same byte for byte for every file, and the exit statuses and messages the same in each of the three. Markdown changes in 11 development files (5 `.odt`, 3 `.odp`, 2 flat, 1 `.odg`): list items in 6 (CORE-R8), footnotes in 4 (CORE-R3), an escaped `<` in 1 (CORE-R2); with the escapes taken off and the indentation and the `- ` of the items left aside, each of the 11 is the same text line for line. Of the held-out files, compared by hash and not opened, 2 change in Markdown (both `.odt`).
  - Speed, `BenchmarkExtract` on one thread, processor time for a fixed count, the least of 10 runs by turns on a busy machine (runs of one build spread by 10 %): the `.ods` file 176.9 µs on the main branch, 187.8 µs with the pin alone and 189.4 µs with this branch, 6 to 7 % more, which comes with go-fast-core v0.8.0 and not with the two changes below; the `.odt` file 112.0, 111.8 and 113.0 µs and the `.odp` file 955.5, 932.5 and 964.8 µs (least of 6), no difference that can be told from the spread. Allocations are the same: 566, 696 and 965 an extraction.
- **A sheet cell's empty paragraphs are empty lines of its text** (go-fast-core's `blocktext.Lines` with `KeepEnds`, CORE-R4). A cell whose paragraphs are `a`, an empty one and `b` gave `a\nb`, and one that began or ended with an empty paragraph lost it: the reader gave nothing for an empty paragraph, so core never saw the line. It is now `a\n\nb`, `\nx`, `x\n`, and `\n` for two empty paragraphs; one empty paragraph alone is an empty cell, as before. An empty paragraph in the "Horizontal Line" style is such a line in a sheet's cell, as it was nothing there before. What hides an empty paragraph (`text:hidden-paragraph`) is a reason of the cell, as it is for a paragraph with text. The cells of a table in a text document or on a slide, a list in a cell, notes, comments and tracked deletions are unchanged: there an empty paragraph is no block and no line.
  - New `TestSheetCellEmptyParagraphs`; it failed before the change. `FuzzSheet` has a seed with such cells.
  - Over the same files, no cell changes: no spreadsheet of the corpus has an empty paragraph in a cell that holds another paragraph.
- **With `Options.Images` `none`, a picture's alternative text is kept as a note** (go-fast-core v0.8.0's README, "The model", `note` types, `Options`, rule 10 for readers). A picture of a `draw:frame` had no block and its alternative text was lost. It is now a `note` block of type `attribute` where the picture stood: before the text written on the picture, at the picture's location (the frame's bytes, and its box on a slide or a page), with `Attrs["attribute"]` the file's own name for the text, `svg:desc`, or `svg:title` where the frame has no description: the text the picture's block has with images on, which takes the description before the title. It carries the display reasons the picture's block carries with images on (a frame not displayed, a hidden layer, section or paragraph, the same in every library) and nothing else of the picture. A picture with no alternative text, or with white space alone, gives no note, nor does one that is the drawing of a table or object the frame holds. With images on nothing changes. The command's `-images none` does the same.
  - New `TestAltTextKeptWithoutImages`; it failed before the change. `TestTextOnPicture`, `TestImageMap` and `TestSectionsFramesImages` expected nothing for such a picture with `ImagesNone` and now expect its note. Every fuzz target now reads its input a second time with `ImagesNone` and checks the document.
  - Over the same files with `-images none`, in JSON and Markdown: 1 development file changes in JSON (`tika-testODTEmbeddedImageLink.odt`: the note `Visit Tika`, `svg:title`, and no `part.no_text`, as the body now has text), the only development file with a picture that has alternative text, and its note has no display reason (notes over the corpus with one: 0 of 1 development, 0 of 0 held-out); in Markdown the same file and the 11 above; no held-out file changes in JSON, 2 in Markdown, the 2 above. With images on, nothing changes that the pin does not change.
- **go-fast-core v0.8.1** (schema 0.4, unchanged). Nothing the library writes changes: of that release the library uses the faster `xmlscan` (the check for duplicate attributes hashes names only in a tag that needs it, and a tag with no namespace declaration past `MaxAttrs` and `Skip` of an empty element cost what they did before v0.8.0), which reads every token as before; the new package `langid` is not used here. No code and no test of the library changes.
  - Over the shared corpus's OpenDocument files (192 development, 68 held-out, 0 missing; the library has no corpus of its own), the command of the main branch against this one, in JSON and in Markdown: output, messages and exit status the same for every file, by SHA-256 (188 development and 66 held-out files read, 4 and 2 refused with the same message; 1,583,716 and 209,271 bytes of JSON, 191,437 and 23,501 of Markdown).
  - Speed, `BenchmarkExtract` on one thread, 3,000 extractions a run, the least of 6 runs by turns on a busy machine (load average 9; runs of one build spread by 3 to 14 %): the `.ods` file 165.0 µs on the main branch and 150.4 µs now, the `.odt` file 108.4 and 104.2 µs, the `.odp` file 928.3 and 907.1 µs; the runs of the two builds overlap for the `.odt` and `.odp` files and not for the `.ods` file (150.4 to 158.9 µs against 165.0 to 178.1 µs). Allocations are the same, 566, 696 and 965 an extraction for `.odt`, `.ods` and `.odp`, in fewer bytes: 82,816, 81,096 and 102,274 against 84,816, 82,617 and 105,556.
- **A part with no text that holds pictures is `part.image_only`, whatever `Options.Images` says** (go-fast-core's README, Warnings, and `WarnPartImageOnly`). The library never said it of a part of a document: with images on, a body, sheet, slide or page of pictures alone had no warning, and with `Options.Images` `none` it had `part.no_text`, "has no text and no images", though the file holds pictures. Such a part now has `part.image_only` at severity warning with the number of its pictures (`1 image, no text`, `2 images, no text`), with images on and with none; `part.no_text` (info) is for a part that holds nothing. A part has text when it has a block that is not a picture, or a picture with alternative text, as go-fast-html decides it: with `none`, a part whose pictures left notes of their alternative text has text. A slide's pictures and its master page's count together, and its master's text is its text. A picture that is the drawing of a table or object given in its place is not counted, nor are the pictures of speaker notes, which are not read. Neither is said of a part that failed or that a bound cut; `part.no_text` stayed on a slide whose master's copy a bound left out, and does not any more.
  - New `TestPartImageOnly`; it failed before the change.
  - Over the shared corpus's OpenDocument files (192 development, 68 held-out, 0 missing) and the 6 encrypted fixtures (with their password), the command of the main branch against this one, in JSON, JSON with `-cells -spans -images data -furniture`, JSON with `-images none`, Markdown, Markdown with `-images none` and text: 6 development files change in JSON, the same 6 in each of the three JSON forms (4 `.odg`, 1 flat drawing, 1 `.odt`), each by one part of one picture and no text: with images on it gains `part.image_only`, `1 image, no text`, and with `-images none` that replaces `part.no_text`; nothing else changes in them. Of the held-out files, compared by hash and not opened, 2 change in JSON (both `.odg`), the same 2 in each form; over them the new command writes 2 `part.image_only`, as many as files changed. Markdown and text, exit statuses and messages, and the fixtures are unchanged.
- **The title of a picture's frame is kept beside its description.** A `draw:frame` whose picture has both `svg:desc` and `svg:title` gave the description as the picture's alternative text and dropped the title. The title is now a `note` block of type `attribute`, `Attrs["attribute"]` `svg:title`, straight after the picture's block (with `Options.Images` `none`, after the note of the alternative text, `svg:desc`), before the text written on the picture, at the frame's location, as go-fast-html gives an image's `title` beside its `alt`; the picture comes first, as core's rule 10 has it. As the other attribute notes of a frame, it has no display reason of its own. A title that repeats the description, white space collapsed, is given once, as the alternative text, as go-fast-html leaves out a `title` that repeats the `alt`. A frame with a title alone is unchanged: the title is the alternative text.
  - New `TestFrameTitleBesideDescription`; it failed before the change. `TestAltTextKeptWithoutImages` and `TestSectionsFramesImages`, whose frame with both gave the description alone, expect the title's note after it. A fuzz seed's frame has both.
  - Over the same files, nothing changes by this: no picture of the corpus has both a title and a description that differ (the new command writes no `svg:title` note for a development or a held-out file).
  - Speed, `BenchmarkExtract` on one thread, processor time for a fixed count, the least of 6 runs by turns, the main branch and this one with both changes: `.odt` 112.0 and 111.7 µs, `.ods` 172.9 and 162.0 µs, `.odp` 939.0 and 920.5 µs; no cost that can be told from the spread of the runs (up to 16 %).
- **A list's numbers are counted as LibreOffice shows them: a list continues only the list before it of its own style, a heading whose style names a list style is not numbered by the outline, and a level that items pass over takes its first number.** The labels of the 296 text documents of the learning set that have a rendering by LibreOffice were compared with it, label by label (a label is compared when the first 25 characters of its paragraph stand on one line of the rendering only, or on one line only between its matched neighbours): of 3,148 numbered labels compared, in 74 documents, 1,435 in 20 documents had another number than the rendering, or a number where it has none. Three causes, each fixed by the rule ODF states or, where ODF is silent, the one the rendering shows; 27 labels in 1 document remain (below). The README says how items are counted ("List counting").
  - A `text:list` with `text:continue-numbering="true"` whose list style no list before it had went on from the list before it of any other style, at every level, where ODF 1.3 part 3, section 19.786 continues the preceding list only if its numbering style is the same. It now starts its numbers; a list goes on from the last list of its own style, whatever lists of other styles stand between them (ODF says "the preceding list"; LibreOffice goes back to the last of the style). 1,379 of the labels compared; over the 3,783 files of the learning set and the 192 development files, 243 documents changed, 6,681 labels of blocks and 2,512 labels in the text of table cells.
  - A heading whose paragraph style names a list style (`style:list-style-name`, its own or inherited) had the next number of the outline style, which numbers only the headings whose style names none (section 16.36). It now has no number from the outline and takes none; outside a list it has no `Marker`. 23 of the labels compared (22 where the rendering has no label, 1 number); 4 documents changed, 39 labels gone and 11 numbers changed, and in one of them the count of numbers in a format not known that `input.unread_content` gives.
  - When the first items of a list are below a list item that holds only their list (no paragraph of its own), the level passed over has no item yet; the item that came at that level later had its first number. LibreOffice takes the level as begun with its first number, and the item has the second; a list header with a paragraph stands at its level with no number, and the first item after it keeps the first. ODF does not say. 6 of the labels compared; 14 documents changed, 20 labels of blocks and 3 in table cells. The headings the outline numbers are counted as before.
  - Not changed, 27 labels in 1 document: a heading of a second paragraph style with the same `style:default-outline-level` as another (both numbered by the outline style as ODF reads) has no number in LibreOffice's rendering and takes none. One document shows it and nothing in ODF says which style keeps the numbers, so no rule is drawn from it.
  - In every changed document only labels changed: the text, the blocks and their order are the same, in JSON and in Markdown. No label that matched the rendering before differs from it now. The 68 held-out files give the same output as before.
  - New `TestContinueNumberingSameStyle`, `TestHeadingWithListStyleNotOutlineNumbered` and `TestLevelPassedOverTakesItsFirstNumber`; each failed before its change.
- **A list's numbers are written in more numbering formats, by go-fast-core's `numbering`, and a format not known is said.** The reader wrote `1`, `a`, `A`, `i` and `I` and, without a word, every other `style:num-format` in decimal. It now also writes LibreOffice's ordinal numbers (`1st, 2nd, 3rd, ...` or `1st`), numbers in words (`One, Two, Three, ...` or `One`), ordinals in words (`First, Second, Third, ...` or `First`) and numbers of two digits (`01, 02, 03, ...`), each with core's format of the same sequence (`ordinal`, `cardinalText`, `ordinalText`, `decimalZero`; `i` and `I` go through `lowerRoman` and `upperRoman`, with the labels they had), so that a list has the same labels as go-fast-ooxml, go-fast-msbin and go-fast-rtf give it. The formats made of a language's words are written in the language of the paragraph the label stands before: its style's `fo:language` and `fo:country`, else the nearest style it inherits from, the default paragraph style, then `dc:language`; French for a French tag (`1er`, `2e`; `Un`; `Premier`), English for any other and for none, the words for 1 to 99, as core writes them for every library. Letters are written as before (`a, b, ..., z, aa, ab`, and `aa, bb` with `style:num-letter-sync`): core has no format for the first, and its letters stop at 780 where ODF's do not.
  A format not known is still written in decimal, and the document now has one `input.unread_content` warning that names each such format with how many numbers of the labels given were written in decimal in its place (`12 label numbers in the numbering format "甲, 乙, 丙, ..." (written in decimal)`); a label the file gives itself (`text:number`) and a label not given (a slide's title, a speaker note) count none; eight formats are named and the rest counted together. Not known in this version, because core's `numbering` has no format with the same sequence: the East Asian formats, LibreOffice's circled numbers (to 50, where Word's stop at 20) and its numbers of three, four and five digits. The README has the table ("List numbering formats").
  Measured over 3,783 OpenDocument files of the learning set and the 192 development files, against the version before, in JSON and in Markdown: 1 label changed (`1.` to `01.`, in a development file); 298 documents (296 and 2) gained the warning, for 7,308 numbers in 11 formats (`一, 十, 一百(繁), ...` 3,942 in 194 files, `一, 二, 三, ...` 3,068 in 95, `壹, 貳, 參, ...` 246 in 38, and eight others, 52 numbers in 11 files); no text changed and nothing else did. The 68 held-out files give the same output as before.
  - New `TestListNumberFormats`, `TestListLabelLanguage`, `TestListNumberFormatNotKnown` and `TestSlideLabelNotGivenNotCounted`; they failed before the change. New `TestListLetterSync` and `TestOutlineAndDisplayLevelsKept`, which passed before it and keep the letters, the outline numbers and the labels of nested levels as they were.
- **Breaking: the date a document was last printed is `Metadata.Extra["printed"]`; it was `Extra["print_date"]`.** `printed` is the one key the go-fast libraries give that date, so that a caller reads it the same from every format. The value is what it was, `meta:print-date` as the file writes it (`2026-03-04T14:30:00.123`, a date with no zone left with none), and `printed_by` is unchanged. A caller that reads `Extra["print_date"]` finds nothing there now and must read `Extra["printed"]`.
  - New `TestMetadataPrinted`; it failed before the change.
- **A picture's alternative text is the picture's, not text of the part: a part of pictures alone is `part.image_only` whether they have alternative text or not, with every `Options.Images`** (go-fast-core's README, Warnings). The library decided it as go-fast-html does: a picture with alternative text counted as text, and with `Options.Images` `none` a part whose pictures left notes of their alternative text had text, so that such a part had no warning. It is now decided as go-fast-ooxml and go-fast-msbin decide it. A part holds pictures alone when it has at least one picture and every block it has is a picture's `image` block, the note of a picture's alternative text that `none` keeps, or the title note of a picture's frame (`svg:title` beside `svg:desc`), which is the picture's as the description is. Every other block is text of the part: the text written on a picture, a caption, the notes of an image map's areas, of a QR code and of a signature line. The stored part is told the same way with every `Options.Images`: one that holds only the pictures of master pages no slide uses (`Options.UnusedMasters`) has the warning when they have alternative text too, and with `none`, where such pictures with no alternative text leave no block, the stored part is given with no blocks to say it; before, there was no stored part then.
  - `TestPartImageOnly`, whose picture with alternative text wanted no warning, wants it, with new cases (a title and a description, several pictures, a slide and its master, an image map, a QR code); new `TestStoredPartImageOnly`. Both failed before the change. The tests and the fuzz targets check that the mark the reader puts on a picture's notes while it reads is never left on a block, and the fuzz targets that `part.image_only` is the same with pictures and with `none`.
  - Over the shared corpus's OpenDocument files (192 development, 68 held-out, 0 missing) and the 6 encrypted fixtures (with their password), the command of the main branch against this one, in JSON, JSON with `-cells -spans -images data -furniture`, JSON with `-images none`, JSON with `-unused-masters` and with `-unused-masters -images none`, Markdown, Markdown with `-images none`, text and text with `-images none`: 1 development file changes, an `.odt`, in each of the five JSON forms and by this alone: its body, one picture with alternative text and no text, gains `part.image_only`, `1 image, no text`. No held-out file changes (compared by hash, not opened). Markdown and text, exit statuses and messages, and the fixtures are unchanged.
- **Every attribute note carries the display reasons the file declares for its frame, and sets none of its own** (go-fast-core's README, note types), as the note of a picture's alternative text does. The attribute notes of the library are all of a `draw:frame`: the title note (`svg:title` beside `svg:desc`), the notes of a QR code and of a signature line, and the notes of the areas of an image map. In a frame with `draw:display="none"`, on a hidden layer or in hidden text they had no reason while the frame's picture was `hidden`; they are now `hidden` as it is. In a hidden section or a paragraph a field hides they were `hidden` already.
  - New `TestAttributeNotesCarryDisplay`; it failed before the change for a frame not displayed, a frame on a hidden layer and a frame in hidden text. `TestQRCodeAndSignatureLine` and `TestFrameTitleBesideDescription` wanted no reason on the notes of a frame not displayed and want `hidden`; both failed before.
  - Over the same files, nothing changes by this: the new command writes 1 attribute note for the development files with images on and 2 with `-images none`, none for the held-out files, and none of them is in a frame the file declares hidden.
  - Speed, `BenchmarkExtract` on one thread, time for 1500 readings, the least of 9 runs by turns, the main branch and this one with both changes: `.odt` 107.0 and 104.1 µs, `.ods` 158.0 and 156.5 µs, `.odp` 881.8 and 901.6 µs, with the same number of allocations; no cost that can be told from the spread of the runs (up to 24 %).
- **A failed read reports its cause and `ErrMalformed`.** When the input cannot be read (a disk or a connection that fails), `errors.Is` and `errors.As` find the reader's own error in the error `Extract` returns, beside `gofastcore.ErrMalformed`; it was in the message only. The message is the same, but where the failed read made the package look cut short or of another kind: it has the reader's error in place of that. When the read fails because the context is done, the error is the context's alone, where it was `ErrMalformed`. It is so in every library of the series.
  - A read that fails once the package's directory is read, or the start of a flat file, is damage to what it was in, as before: what was read is given, with a warning.
  - New `TestReadError`; it failed before the change.
- **Pins go-fast-core v0.9.2 (from v0.9.1)**, which holds the collector at its default settings while a limit test measures. Nothing the library uses changed.
- **Pins go-fast-core v0.10.0 (from v0.9.2)**, which brings the default limit on text that grows with the size of the file, `Document.WriteJSON`, and the command's options in the line on standard error. What each changes here is said in an entry of its own.
- **Pins go-fast-core v0.9.1 (from v0.8.1).** v0.9.0 reads a code point from U+0080 to U+009F as the windows-1252 character of its value (`text.c1_read_as_windows_1252`), flags a label number written in decimal for a numbering format not known (`text.numbering_format_unknown`), bounds a name on the bytes written, adds `PathEscape` for a name with a control character, the stored kind `outside_parts`, and reads more cut zip archives. v0.9.1 gives a row of a table and a cell's detail a cost of their own against `Limits.MaxTextBytes` (`RowCost`, `DetailCost`), names Word's codes of number formats once for every library (`numbering.FormatOfCode`), and no longer takes U+0085 for white space (`clean.TrimSpace`, `Fields`, `IsSpace`). The entries below take these up. The others do not reach this library: no text outside the parts of a multipart body is read (`outside_parts`); no Word code of a number format is read (`FormatOfCode`); the library reads no sheets or slides side by side, so it has no counts of unknown formats to join (`UnknownFormats.AddAll`); and no file of the corpus or of the learning set reads differently with the new `ziprecover` (below).
- **A code point from U+0080 to U+009F is read as the windows-1252 character it stands for, and is no longer removed** (go-fast-core's rule for the series; README, Warnings). The library removed every such code point, by go-fast-core's `clean` and `blocktext`, and counted it in `text.control_characters_removed`. The 27 that windows-1252 defines are now read as that character (U+0092 the right single quotation mark, U+0085 the ellipsis, which is not white space and not a line end), the five it leaves undefined (U+0081, U+008D, U+008F, U+0090, U+009D) are written as U+FFFD so that the place shows, and none is removed. The C0 controls and U+007F are removed and counted as before.
  - **New warning `text.c1_read_as_windows_1252`** (severity `warning`), one on the document, with how many were read so and how many replaced, worded by go-fast-core's `C1ReadAsWindows1252Message`; with the text and the document properties apart where both hold some. `text.control_characters_removed` is worded by `ControlCharactersRemovedMessage` (the same words as before) and no longer counts these code points. The same in every text the library gives: paragraphs, cells and their values, labels, notes, field instructions, alternative text, formulas, a chart's table and titles, macros and scripts, names, the document properties and what is in the stored part. Places that cleaned without counting now count: a cell's value, a formula, a chart's table and titles, a note's mark, a list's given label, a ruby's guide, a user field, a named range, a list of values, field instructions, form controls.
  - **Only text that is given is counted, and once:** a cell or a row repeated is counted once; a sheet cell's value where it is the cell's text or its detail; a list of values where a sheet first gives it; a slide's header, footer or date declaration where a slide or notes page first names it. A declaration that no slide names was counted among the control characters removed and says nothing now. Text a limit leaves out is not given and is not counted: a paragraph that does not fit (counted, as read, before; and so were the rows of a table past the cut and the cells of a sheet no table gives); of a metadata value cut at its bound, only the part given (all of it was counted before). New `TestC1LeftOutByALimitNotCounted`, and `TestC1WithinBounds` counts the value cut; they failed before the change. Against the state before this rule, over the same files and five outputs: at the default limit no file changes; at a limit of 20,000 bytes one learning file changes, in JSON alone: the sheet's cells that held the 4 code points are past the cut and are not given, and the warning that counted them is gone.
  - **Measured** with the command against the main branch over the OpenDocument files of the shared corpus and of the learning set (192 development, 3,783 learning, 68 held-out files; 0 missing), in JSON, JSON with `-spans -cells`, Markdown, Markdown with `-furniture -loc-markers -cells`, and text, by hash, exit status and message: 5 learning files change by this entry, no development and no held-out file. 13 code points: 3 read as characters in 2 files, 10 replaced by U+FFFD in 3 files. In a spreadsheet of an Italian council, `"REALIZZAZIONE ROTATORIA ALL'INCROCIO TRA LA SP33 E VIA RIO` was cut short of its closing quotation mark and is `... VIA RIO”` (U+0094), and so is `"MOSTRA NAZIONALE VINI DI PRAMAGGIORE”`; in a Chinese text document, `為考量性別平等請各團體` is `為考量性別平等‚請各團體` (U+0082, where the author meant a comma); in a Chinese spreadsheet `李○○等4,576件` is `�李○��○等4,576件`, and `修課組合：「外語教學概論」` is `修課組合：�「外語教學概論」`, in two files. No character of the old output is missing from the new, in any of the five outputs.
  - New `TestC1ReadAsWindows1252`, `TestC1EveryPlace` (22 places) and `TestC1CountedWhereGiven`; they failed before the change.
- **The bounds of the library's own on text are on the text as it is given, after cleaning.** Cleaning can now write more bytes than it reads: a code point from U+0080 to U+009F, two bytes, is a character of three. A bound applied to the bytes read and then cleaned could be passed by the result. Each now bounds what is written, between characters, and says it was cut when cleaning made it longer than the bound: a metadata value (64 KiB), a formula's text and its StarMath source (64 KiB), the code of a file of scripts and of a module of macros (16 MiB). A cell of a chart's table (64 KiB), which was cleaned before its bound already, is now cut between characters where a character split at the bound gave U+FFFD. The text budget was already charged with what is written: every charge is a block's text as given, never bytes read before cleaning. README: Limits.
  - New `TestC1WithinBounds`: a metadata value and a formula of 30,000 U+0080 (60,000 bytes read, 90,000 written) are within 64 KiB and said to be cut; it failed before the change.
- **A label number written in decimal because its numbering format is not known is flagged in `text.numbering_format_unknown`** (severity `warning`, worded by go-fast-core's `numbering.UnknownFormats` as in every library; README, Lists and Warnings), where the library's own bookkeeping said it in `input.unread_content`, "(written in decimal)". Whether a format is one go-fast-core writes is `numbering.Known`. The numbers counted are those of the labels given, as before. `numbering.Counter` and its `Unknown` and `LastUnknown` do not apply: the library writes each number itself and keeps the formats of a label until it knows whether the label is given.
  - Over the same files and outputs: 2 development and 296 learning files change by this entry, in JSON alone: `1 label number in the numbering format "0001, 0002, 0003, ..." (written in decimal)` in `input.unread_content` is now `1 label number in the numbering format "0001, 0002, 0003, ..." was written in decimal, as the format is not known` in `text.numbering_format_unknown`. No other warning and no text changes in those files.
  - `TestListNumberFormatNotKnown` and `TestSlideLabelNotGivenNotCounted` expect the new code and go-fast-core's words; the tests of known formats ask that neither code is raised. They failed before the change.
- **A member's name with a control character is given in `Loc.Path`, escaped by go-fast-core's `PathEscape`** (`Scripts/js/a%01b.js`; `PathUnescape` gives the name back; README, Locations). A block of the stored part read from such a member (a file of scripts, a module of macros) had no location at all. A name with no control character is the same as before. New `TestMemberNameWithControlIsEscaped`; it failed before the change.
- **The help of the flags the go-fast commands share is the same sentence in each.** `-images`: "pictures: meta (a block for each, with its place, size and alternative text), data (their bytes too) or none (no block for a picture; its alternative text is kept as a note)" (was "no blocks; a picture's alternative text is kept as a note"). `-password`: "password of an encrypted file, and of encrypted files embedded in it" (was "password of an encrypted file (AES with PBKDF2 or Argon2id, Blowfish), also tried on embedded documents"; the ciphers are in the README, Encryption). `-max-decoded-bytes`: "decompressed bytes read from a file and the files embedded in it (0: the default, 2 GiB; -1: no limit)" (was "from a file"). `-max-text-bytes`: "bytes of text a document and the files embedded in it may hold (0: the default, 256 MiB; -1: no limit)" (was "a document may hold"); both limits are one budget for a document and the documents embedded in it. `-format`, `-o`, `-spans`, `-quiet` and `-version` already had the sentence; the command has no `-workers` and no `-max-input-bytes`. New `TestSharedFlagHelp`.
- **U+0085 in text not yet cleaned is not taken for white space.** Where the library trims or splits text before it is cleaned it uses go-fast-core's `clean.TrimSpace`, `TrimSpaceBytes`, `Fields` and `IsSpace`, which are Go's but for U+0085: a formula's MathML text, where a U+0085 at an end of a token or of the formula was lost, and numbers and names read from attributes (repetitions, levels, lengths, colours, a shape's transform, a database range's address, the manifest's sizes and key parameters, the `mimetype` member). No file of the corpus or of the learning set changes by it. New `TestU0085IsNotWhiteSpace`; it failed before the change.
- **A table takes its cost of `Limits.MaxTextBytes` by go-fast-core's rule: `RowCost` (48) for each row and `DetailCost` (24) and its strings for each entry of `Table.Cells`, beyond `BlockCost`, `CellCost` and the text** (README, Limits). A row took nothing for itself, and an entry with a type alone (a sheet's cell with `Options.Cells`) nothing. Every place that takes or gives back a table's room follows it: a text document's table and a presentation's and a drawing's (a cell that links, with `Options.Spans`, has an entry), a sheet's tables, a chart's table, and the cost given back and taken again for each copy of a block (a master page's objects on every slide, a header given once), which counted a table's block alone.
  - **A table in a cell of another is no longer charged twice.** Its text is the cell's, and was charged with the cell and as a table of its own. In 2 learning files, CVs laid out in nested tables, that is the difference between a document cut at 20,000 bytes and a whole one.
  - **The rows of a text table are read only while the budget left can hold them.** They wait for the table to be made, and nothing bounded them: 2,097,152 rows of no cell held 337 MiB under a limit of 16 MiB, past the 288 MiB that go-fast-core's `limittest` allows (16 times the limit and 32 MiB), and under the text limit alone, the decompression limit left at its default, 577 to 717 MiB at a limit of 4 or 16 MiB. A row waiting holds its place as two numbers, not a `Location` (80 bytes, was 208), and a table whose rows reach what the budget has left is made of the rows read, as far as the budget goes, and the document is cut off after it; a table that did not fit was left out whole. The same rows hold 18 MiB at 4 MiB and 70 MiB at 16 MiB now, and rows of one byte that fill the limit 41 and 156 MiB.
  - **A sheet's rows are read while the limit has room for the tables made of them**, the rows, cells and entries, and not only for the memory of its cells.
  - **The checks give the same result whatever the setting of the collector.** `limittest` counts the heap, garbage included, so with `GOGC=off` it counts all that was allocated. The rows of a text table and a presentation's slides now grow to twice their size where `append` grows a long slice by a quarter, a table's rows and their places are made once, and the blocks of a text table's cell are read into one buffer: 2,097,152 rows of one byte under 16 MiB allocated 513 MiB and allocate 184 MiB; empty slides standing for 1,600 MiB, 295 MiB and 164 MiB. The checks below, and `TestAmplification`, pass at the default `GOGC`, at `GOGC=5` and at `GOGC=off`; at `GOGC=off`, `TestAmplification`'s empty slides failed on the main branch.
  - **At the default limit no file changes** by this entry, of the 192 development, 3,783 learning and 68 held-out files. **At a limit of 20,000 bytes** (`-max-text-bytes 20000`), in JSON, against the main branch: of the development files 2 are cut earlier (and 2 change by the numbering formats above); of the learning files 437 are cut earlier (390 of them were cut before), 37 are now given a table that was left out whole, as far as the limit goes (5 text tables, 32 sheets' tables), the 2 above are whole, 1 is cut where it was whole with nothing given missing (what the limit falls on is not given), and 229 change by the entries above alone; no held-out file changes. With `-spans -cells`, where a cell's entry costs `DetailCost` too: 3 development files, 619 learning files and 1 held-out file are cut earlier, and 36 learning files are given a table that was left out whole. Each was compared block by block: what the new output lacks is at its cut (in a sheet, the table the limit falls in; the stored part, which comes after, is given as before), and nothing kept before is missing from before the cut. At the cut, two things are not a shorter copy of the old output nor of the whole document's: in 10 spreadsheets a sheet's regions are made of the rows read, and can differ from those of the whole sheet; in 1 presentation the shapes of the slide the limit falls in are put in order without the one left out.
  - New `TestTextLimitRows` (go-fast-core's `limittest.CheckRows` for text documents, presentations, drawings and spreadsheets, and for a text document under the text limit alone), `TestTextLimitDetails` (`limittest.CheckDetails`, a sheet's cells with `Options.Cells` and a text table's links with `Options.Spans`) and `TestTableCostExact` (a text table with a link, a table in a cell, a chart's table, a master page's table on two slides: whole under a limit of what its blocks cost, cut under one byte less); each failed before the change. `TestCellTypeOfEveryStoredValue`, `TestLoneCellThatShowsNothing` and `TestCellThatShowsNothingInATableTakesFromTheBudget` count by the new rule; in the last, at a limit one byte short, the sheet's read stops before its second row, and the cells of the first are given.
- **Cost of the above.** `BenchmarkExtract` against the main branch, by time (no instruction counter on the machine, which was busy), on one thread pinned to one core, the least of 8 runs by turns: the `.odt` file 97.9 µs on the main branch and 98.0 µs now, the `.ods` file 143.4 and 145.0 µs (1 %), the `.odp` file 816 and 832 µs (2 %); runs of one build spread by up to 30 % among themselves on that machine, so the last two are within the noise as often as not. Allocations an extraction: 573 to 570, 703 to 700 and 970 to 965; bytes 82,976 to 82,832, 81,256 to 81,112, and 102,420 to 104,692 for the `.odp` file, whose slides are now held in room for eight from the first (`room`).
- **The default of `Limits.MaxTextBytes` grows with the size of the file: 256 MiB and 8 times its bytes** (go-fast-core's `Limits.TextLimit`). It was 256 MiB for a file of any size, which cuts large files that are simply full of text. Of a workbook of 15 MiB (an .ods of 537,936 rows) the last sheets were cut off; it is read whole now, in the time it took. A value that is set is used exactly as given, and -1 is no limit, as before. An embedded document has the default of its own size, and no more than the document it is embedded in has left. What a hostile file may take grows with its size too: a document may take 16 times the limit in memory (go-fast-core's README, "How much text a file may become"), so a service that reads files from strangers sets `MaxTextBytes` itself.
  - New `TestTextLimitGrowsWithTheFile`.
- **`-timeout`: the longest one file may take, 30 s by default.** A file that takes longer, with the files embedded in it, fails with one line that names it and the limit; nothing of it is written, the next file is read, and the exit status is 1. The time counts from when the reading of the file starts, not while it waits for its turn. A file could hold up a batch for as long as it liked. `-timeout 0` is no limit, as before. The default comes from measurement: on a Raspberry Pi 4 with 2 GB the slowest legitimate file that fitted in its memory took 23.8 s beside other work; a PDF report of 423 MB, read there with `GOMEMLIMIT=1000MiB`, took 36.7 s and needs a longer `-timeout` on such a board. Every go-fast command has the flag, with the same sentence in its help.
  - New `TestTimeout` and `TestStartFile`; they failed before the change.
  - The library sets no limit of time of its own, as before: the README says how a program sets one, and that a service reading untrusted files must.
- **A presentation stops when the context is done, also while its slides are given what their master pages hold.** A file of 80 kB whose 32,768 slides show a master page of a thousand paragraphs was read for 1.4 s after its context was done, and is now for 0.03 s.
  - New `TestStopsInMasterPages`; it failed before the change.
- **The command writes the JSON of a document as it goes, not made whole first** (go-fast-core's `Document.WriteJSON`). The JSON was made in a buffer beside the document, which for a large one took more memory than the document. The bytes are the same.
  - New `TestJSONWrittenInPieces`; it failed before the change.
- **Deriving a key stops once the context's deadline has passed, and Argon2id stops before it has allocated all its memory.** Argon2id allocated its memory, up to 256 MiB, in one piece before it first looked at the context, so a context done before or during that allocation was not seen until all of it was allocated (and cleared, when the runtime reused memory): it now allocates it a mebibyte (1,024 blocks) at a time, looking at the context before each. PBKDF2 and Argon2id also stop with `context.DeadlineExceeded` once the context's deadline has passed, not only once the context's `Err` says so, which waits for the deadline's timer to run, and a busy machine can put that off. Such an error while the key of an encrypted `meta.xml` or `styles.xml` is derived is the error `Extract` returns, as it is for `content.xml`: the document was given, with that stream said to be damaged (`input.stream_damaged`). `TestKeyDerivationHonoursContext` failed once on GitHub's macOS runner under `-race` (argon2id stopped 509.7 ms after a 50 ms deadline, against its 500 ms limit); which of the two waits it was could not be told from that run, and each is now bounded.
  - `TestStopsBeforeAllocating` (with a context done after 0, 1 and 3 looks, no more than one mebibyte allocated past them; on the main branch 64 MiB), `TestStopsAtDeadline`, `TestPBKDF2StopsAtDeadline` and `TestDeadlineDuringKeyDerivation` (a context past its deadline whose `Err` is still nil); each fails on the main branch.
  - Over the shared corpus's OpenDocument files (192 dev, 68 held-out) and the 6 encrypted fixtures (with their password), JSON, JSON with `-cells -spans -images data -furniture`, and text, against the main branch, 0 files missing: every file byte for byte the same, exit statuses and messages too (the held-out files by hash).
  - Cost: none measured. Argon2id of 64 MiB, 3 passes, 4 lanes, one thread, six interleaved runs of each: 146 to 156 ms against 149 to 154 ms on the main branch.

- **The bytes of a picture that cannot be read are said.** With `Options.Images` `data`, a picture whose member is damaged, is not in the package, is not opened by the password given or is encrypted in a way this version does not decrypt is now named in `input.stream_damaged`, with why, each member once, the first 16 named (`the bytes of 2 pictures could not be read, and are not given: Pictures/missing.png (not in the package), Pictures/corrupt.png (damaged)`); one whose encrypted member asks for more key-derivation work than the caps allow is `limit.exceeded` (`pictures were not read: decrypting their members asks for more key-derivation work than the caps on it allow (11 pictures)`). Each picture was given without its bytes with nothing said.
- **A date of the metadata that is not a date that can be read is kept as written**, in `Metadata.Extra` under the element's name (`Extra["creation-date"]` for `meta:creation-date`, `Extra["date"]` for `dc:date`), its field left empty, and said in `input.repaired` at severity info, as the series keeps such a date; it was dropped. `input.repaired` is at severity warning when it also says something else.
- **A user-defined property with no value, or with no name, is kept** in the stored part, `custom_property`: one with no value has its name as its text, as go-fast-ooxml gives such a property, and one with no name has an empty `Attrs["name"]`. Each was dropped. One with neither holds nothing to give, and is not given.
- **A `styles.xml` whose elements are nested too deep counts them once.** It is read twice, its styles with the scanner's `FlattenDeep` and its master pages with `DeepNames`, and each reading counted the same elements in the scanner's `limit.exceeded` ("193 elements nested too deep read as part of their ancestor, 193 elements nested too deep read without their end tags matched to their start tags"); they are counted once, as the reading of the master pages, which holds their text, reads them.
- **A slide is named by the whole text of its title**: the title frame's paragraphs joined with a space and its white space collapsed, as go-fast-ooxml names a slide; it was named by the title's first paragraph.
- **A file whose media type names one kind of document and whose body is another is read as its body says, with `input.ambiguous`** (`the file's media type says odg (application/vnd.oasis.opendocument.graphics), but its body is office:presentation; it is read as its body says (odp)`), `Source.Format` and `Source.MIME` those of the body. It was `ErrMalformed`. A body of a kind this version does not read is `ErrUnsupported`.
  - `TestUnreadPictureBytes`, `TestEncryptedPictureBytes`, `TestMetaKeptAsWritten`, `TestDeepStylesCountedOnce`, `TestSlideNameWholeTitle`, each failing on the main branch; `TestDrawingVariants` now wants a drawing that holds a presentation read as a presentation, with `input.ambiguous`, where it wanted an error. `internal/odpkg` has `SetPackageIterationsForTest`, for tests.
  - Over the shared corpus's OpenDocument files (192 dev, 68 held-out) and the 6 encrypted fixtures (with their password), JSON, JSON with `-cells -spans -images data -furniture`, and text, against the main branch, 0 files missing: 11 development files change in JSON, in JSON with `-cells` the same 11, and none in text. In each, the user-defined properties with no value, 4 a file (OpenOffice.org's default "Info 1" to "Info 4", in one file in Portuguese), are now given as `custom_property` paragraphs of the stored part; nothing else changes. Of the held-out files, compared by hash and not opened, 7 change in JSON, the same number with `-cells`, and 1 in text.

- **A list with no list style takes the one its paragraphs' style names** (`style:list-style-name`), as ODF 1.3 part 3, section 5.3.2 says and LibreOffice numbers it: a `text:list` with no `text:style-name`, in no list that has one, whose item's paragraph has the style "Numbering 1" (whose list style is "Numbering 123") is numbered `1.`, `2.`; it was given `•`. **An item of a list with no list style at all has no `Marker`**: it was given `•`, which the file does not give. It is still a `list_item`, `Ordered` false.
- **A table cell whose style declares `text:display="none"` is hidden in a text document's table and a slide's table**, as the README said and as a sheet's cell is (the cell a `DisplayCells` region `hidden`); it was not. The cell's style is its own `table:style-name`, else its row's, else its column's `table:default-cell-style-name`, as in a sheet; so is `no_ink` from it.
- **What the cells of a table's rows past a cut hold besides their text (comments, footnotes, drawings) is not given**: the document is cut off at the row that passes `MaxCells` or the text budget, as its `limit.exceeded` says. It was given after the rows kept, in a text document and on a slide.
  - `TestListStyleFromParagraph`, `TestTableCellStyleDisplay` (text and slide), `TestTableCutDropsRowNotes` (text and slide), each failing on the main branch. `TestThematicBreaksOutsideBody`, `TestTextOnPicture` and `TestPresentation`, whose lists have no list style, now want no marker where they wanted `•`.
  - Over the shared corpus's OpenDocument files (192 dev, 68 held-out) and the 6 encrypted fixtures (with their password), JSON, JSON with `-cells -spans -images data -furniture`, and text, against the main branch, 0 files missing: every development file byte for byte the same, exit statuses and messages too; 1 held-out file changes, in all three (compared by hash, not opened).

- **Files encrypted by StarOffice, OpenOffice.org and early LibreOffice open as LibreOffice opens them.** A member whose start key is SHA-1 and which the key and checksum its manifest names do not open is now tried as LibreOffice tries it (`ZipPackageStream::getDataStream`), in its order: the start key, and a `SHA1/1K` checksum, taken with the SHA-1 of StarOffice and OpenOffice.org (sal's `rtl_digest_SHA1`, which differs from SHA-1 for data whose length modulo 64 is 52 to 55: LibreOffice bug tdf#114939); a SHA-256 start key, as LibreOffice up to 3.6 wrote some files (fdo#47482); and that SHA-1 of the password in Windows-1252, as OpenOffice.org 1 made the key. LibreOffice's own test file for tdf#114939 (`testSHA1Wrong`, a password of 52 characters), which gave `ErrWrongPassword`, now opens: its first paragraph is "012". A member opened so is said in `input.repaired` (severity warning), with the number opened each way. Each way's key derivation counts against the caps on it, and a key one way gives that another already gave is not derived again: a wrong password costs up to three derivations more for the member it is tried on, one more for a password of fewer than 52 ASCII characters. The SHA-1 of StarOffice is written from FIPS 180-4 and LibreOffice's `sal/rtl/digest.cxx` (`internal/odpkg/legacy.go`).
- **An encrypted `meta.xml` or `styles.xml` that the password does not open is said to be one that could not be opened, with why** (`the password given does not match its checksum`, or an encryption this version does not decrypt), in `input.stream_damaged`; it was said to be a stream that "could not be read to its end; what was read before is used", when nothing of it was read. One whose key derivation passes the caps is `limit.exceeded`, with the cap's message; it too was `input.stream_damaged`.
  - `TestStarOfficeSHA1` (the digest against two values computed by a separate implementation of sal's `endSHA`, and SHA-1 for every other length), `TestWindows1252`, `TestLegacyKeys` (a member opened each way, and the way counted), `TestLegacyRetryWork` (a wrong password stays `ErrWrongPassword`; the derivations each password costs; a retry past the package's cap is `ErrWork`), `TestLegacySHA1File` (LibreOffice's file, from the shared corpus), `TestEncryptedStreamUnopened`; each fails on the main branch.
  - Over the shared corpus's OpenDocument files (192 dev, 68 held-out) and the 6 encrypted fixtures (with their password), JSON, JSON with `-cells -spans -images data -furniture`, and text, against the main branch, 0 files missing: every file byte for byte the same, exit statuses and messages too (the held-out files by hash). The corpus's `lo-sha1_wrong.odt`, given its password, is `ErrWrongPassword` on the main branch and reads ("012") on this one.

- **A covered cell of a sheet (one a merge spans) that holds text or a value keeps it, in its own cell of the grid** (README, "How a spreadsheet maps"), as a table in a text document keeps it, with its formula, type and value under `Options.Cells`, and no display reason (the file declares none). Its text and value were dropped, while the merge was given; its comments were kept. go-fast-core's `Table` doc, which said the other covered cells of a merge are left empty, is being amended to say so of cells the file leaves empty. A covered cell past the sheet's last column read is now counted in that bound's `limit.exceeded` as any cell that holds something.
- **A negative time keeps its sign**: a cell of `office:time-value="-PT1H30M"` is `-01:30:00` (a difference of two times, say); it was `01:30:00`.
  - `TestSheetCoveredCellKept`, `TestSheetNegativeTime` (each fails on the main branch); `TestCellValues` now wants `-01:00:00` for `-PT1H`, where it wanted the sign dropped, and has a negative time with days.
  - Over the shared corpus's OpenDocument files (192 dev, 68 held-out) and the 6 encrypted fixtures (with their password), JSON, JSON with `-cells -spans -images data -furniture`, and text, against the main branch, 0 files missing: every file byte for byte the same, exit statuses and messages too (the held-out files by hash): no file of the corpus has a covered cell that holds something, or a negative time.

- **A spreadsheet cell's text keeps the white space that `text:s`, `text:tab` and `text:line-break` state at its ends** (README, "How a spreadsheet maps"). A cell's paragraphs were built and trimmed as any paragraph's, so `<text:p><text:s text:c="2"/>au bord<text:s text:c="2"/></text:p>` gave `"au bord"`, and a cell of `<text:s/>` alone was no cell. That white space is the cell's, as the file states it (go-fast-msbin and go-fast-ooxml now keep the white space at the ends of a cell's text too): it is kept, with go-fast-core's new `blocktext.Builder.KeepStated` and `Lines.KeepEnds`, and the cell is `"  au bord  "`; one of stated white space alone is a cell. Ordinary spaces at a paragraph's ends still collapse away, as OpenDocument's white-space rule says: at the start, and after the last stated white space (`x<text:s/> ` gives `"x "`); one between text and a stated space is kept (`a <text:s/>` gives `"a  "`). Only a sheet's cells: a table in a text document or on a slide, a comment, a note and a shape's text are blocks, with no white space at their ends, as before. `TestSheetCellStatedSpace`.
  - Over the shared corpus's OpenDocument files (192 dev, 68 held-out), JSON, JSON with `-cells` and Markdown, against the main branch, 0 files missing: every file byte for byte the same, exit statuses and messages too (the held-out files by hash); no cell of the 38 development spreadsheets has stated white space at its ends. A spreadsheet made for the change, LibreOffice's way of writing `  au bord  ` in a cell, gives `"  au bord  "` where it gave `"au bord"`.
  - Cost: none measured. Over the 192 OpenDocument development files, one worker, the least of three readings in each of two rounds, user-space instructions: 0.6509 to 0.6510 billion against 0.6511 to 0.6513 billion on the main branch; over its 38 spreadsheets 0.1454 billion against 0.1457 to 0.1458 billion.
  - Needs go-fast-core v0.7.2 (`blocktext.Builder.KeepStated`).

- **The text of paragraphs nested deeper than 512 elements is read; pins go-fast-core v0.7.1, which adds `xmlscan.Options.DeepNames`** `content.xml` and the master pages of `styles.xml` were scanned with `FlattenDeep`, which reads an element past the scanner's bound as part of the one around it, its tags passed over: a paragraph's `text:p` past the bound was not seen, and its text was lost (in the tests, the paragraphs of nested tables past the 169th, of nested lists past the 254th, of frames or notes nested in paragraphs past the 170th, of nested sections past the 508th, and those of a sheet's nested row groups and a slide's nested groups past the 505th). They are now scanned with `DeepNames`, which gives such elements as elements, their end tags counted and not matched, counted in the scanner's `limit.exceeded` ("N elements nested too deep read without their end tags matched to their start tags", where it said "read as part of their ancestor"). The reader reads tables, rows, lists, sections, frames, groups, notes, comments and spans inside one another by recursion, which that bound kept within 512 elements: it now follows them as such to 512 levels of its own (a table in a table cell is two, a span in a span one), so that a file nested no deeper than the scanner's bound reads as it did, and reads an element nested deeper without recursion, with all it holds, as the text of its paragraphs, each paragraph read as any is but with the text of its runs alone: without the tables, lists, frames, notes and comments in it, its pictures and embedded objects, or the formatting, links and hidden text of its runs, said in a new `limit.exceeded` with the number of such elements. A formula's MathML in a flat file's `content.xml` is read as its structure to 512 elements deep in it and as its text past that, said with its count too. Neither the stack nor the memory a reading takes grows with the depth: a document nested a million elements deep, in each of nine shapes, is read with at most 1 MB allocated. The other streams (styles, metadata, manifest, an embedded object's members) keep `FlattenDeep`.
  - `TestDeepContainers` (tables, row groups, sections, lists, frames, notes and a formula in a text document, row groups in a spreadsheet, groups on a slide; each fails on the main branch), `TestDeepHostile` (a million elements deep in nine shapes, a ceiling of 16 MB allocated; fails on the main branch, whose readings lose the text); `TestDeepNesting` now expects the scanner's new message and the reader's warning for the span past its 512 levels; `FuzzContent` has two seeds nested past both bounds.
  - Over the shared corpus's OpenDocument files and the encrypted fixtures (198 dev files, 68 held-out), JSON and Markdown against the main branch, 0 files missing: every file byte for byte the same, exit statuses too (the held-out files by hash).
- **A master page no slide or page uses is read only when asked, by go-fast-core v0.7.0's `Options.UnusedMasters` (flag `-unused-masters`), and is then in the stored part by the stored kind `master`.** Without the option, the default, nothing changes: such a master page is not read, and nothing of it is given or counted, its event handlers neither; the output is the main branch's, byte for byte. go-fast-ooxml and go-fast-msbin read a `.pptx`'s layouts and masters and a `.ppt`'s masters under the same option, so that the three give the same. With the option: its own text, pictures and tables and its notes master's own text, as a slide or notes page that used it would be given them, each block with `stored=master`, the master page's name in `name` (`style:display-name`, else `style:name`) and its place in styles.xml; what the event handlers of its shapes would run with them, as `macro`, counted in `input.active_content`. Its placeholders are filled only by a slide and are not given; a field in its own text shows what the file writes in it. Only with the whole document (`Options.Parts` unset): a slide left out may use it. A presentation with no slide has its master pages there too. A stored part of pictures alone says `part.image_only`, as a slide of pictures does (it said nothing; only such a master page's pictures make one). The macros the document holds (the modules of its Basic libraries and its scripts) are in the stored part with the option or without it, as before. New flag `-unused-masters` in `gofastodf`, from go-fast-core's `AddUnusedMastersFlag`. `TestUnusedMasterPageStored`, `TestUnusedMasterPagePictureOnly` (each fails on the main branch; the first also holds the default to no stored part and no `input.active_content`), `TestNoSlidesWithMasters` and `TestMasterPageText` (without the option as on the main branch; with it, the unused master pages in the stored part and the slides the same), `TestUnusedMastersFlag`.
  - Over the shared corpus's OpenDocument files (192 dev, 68 held-out), JSON, against the main branch, 0 files missing: without the option, every file byte for byte the same, exit statuses and messages too (the held-out files by hash). With `-unused-masters`: 2 dev files change and no held-out file. One gains a stored part with an unused master page's two pictures and its footer text; the other gains the actions of two buttons on an unused master page, and with them `input.active_content`. JSON +0.14% over all 260. Instructions over the 90 dev presentations and drawings, the whole command, the collector off, one thread, each file the least of five runs: without the option 0.07% more than the main branch on go-fast-core v0.6.6 (the v0.7.0 pin with it), with it 0.43% more.
- **A text document's body is read in pieces of 4,096 blocks or more and joined once, into an array of the part's length: a long body is no longer grown by append as one array and then copied into its part. With go-fast-core v0.7.0 (the entry below), `TestAmplification` failed under `-race` in 9 of 20 runs.** Grown as one array, the body was copied at each growth, the old array and the new held at once, then copied once more into the part, after the headers. Under a decompression limit of 16 MiB, the 229,786 short paragraphs of `TestAmplification`'s `content.xml` and `encrypted content.xml` cases (54 MiB of blocks) took 333 MiB of arrays to grow and 54 MiB more for the part; with v0.7.0's 248-byte `Block` the last growth falls at 228,285 blocks, near the end, to an array of 68 MiB, and the case's peak under `-race` went past its bound of 288 MiB (16 times the limit, and 32 MiB): 296 MiB. Now the blocks take 54 MiB in pieces and 54 MiB for the part. `Extract` alone on that input, without the race detector: a peak of 129 MiB where it was 219 to 239 MiB (190 with v0.6.6), 132 MiB allocated where it was 407. The two cases at the 16 MiB limit, the test's own measure (the peak includes go-fast-core's `Validate` of the document, run after `Extract`), 20 runs each under `-race`, the most of all runs, with v0.6.6: 234 MiB where it was 282; with v0.7.0: 230 MiB where it was 296 (9 runs over the bound); 10 runs each without it: 219 MiB where it was 267, and 214 where it was 282. A body not cut into pieces is the part's array, the headers moved in before its blocks, where all were copied into a new array. The body is cut only between elements of the body, of a section or of a list, never while a drawing, which holds the index of its first block, is read. `TestSpilledBodySame` reads a text document cut into pieces of each length from 1 to 40 blocks and uncut, and wants the same JSON byte for byte (it fails if a piece is taken while a drawing is read). Over the shared corpus's OpenDocument files (192 development, 68 held out; 0 missing), against the main branch with v0.7.0, JSON with default options, JSON with `-spans -cells -images data`, and Markdown with `-furniture -loc-markers`: byte for byte the same, exit statuses and messages too, the held-out files compared by hash; the same again with the body cut at every block. No development file's body reaches 4,096 blocks. Over the 192 development files, one worker, one thread, the collector off, the least of five runs: 27,376,048 bytes allocated where it was 27,559,600 (0.67% less), 159,867 allocations where it was 159,858, and 641.2 million instructions (the whole process) where it was 641.0 million (0.02% more).
- **Pins go-fast-core v0.7.0 (from v0.6.6): reading allocates a little less, and the output is unchanged.** v0.7.0 makes `Location.Chars` and `CharsLength` `uint32`, not `int64`, so that a `Block` is 248 bytes again, not 256: an object of more than 512 bytes that holds pointers carries an 8-byte header inside its size class, so from 256 bytes every array of a `[]Block` grown by append from 3 blocks up took the next size class (go-fast-core: 10 to 20 percent more bytes for such arrays). This library does not name the two fields; the JSON and schema 0.4 are unchanged. Measured with one worker, the collector held off, each file's least of 15 readings (5 rounds of 3; a round of 3 alone varied by up to a few percent from one run to the next), in MB of 10^6 bytes: over the shared corpus's 192 development OpenDocument files, 26.71 MB allocated where it was 27.26 (2.0% less; 97 files less, 1 more), and one allocation fewer. Over the shared corpus's OpenDocument files (192 development, 68 held out), JSON with default options, against the main branch: byte for byte the same, exit statuses and messages too, the held-out files compared by hash.
- **Pins go-fast-core v0.6.6 (from v0.6.4); the output is unchanged.** v0.6.6 declares the fields of `Block`, `Span` and `Part` in the order that leaves the least padding: a `Block` takes 256 bytes (248 with v0.6.4; v0.6.5's `Location.PageLabel`, a string this library does not fill, made it 264), a `Span` 56 where it took 64, and a `Part` 112 where it took 120. core's `AppendJSON` and `JSONWriter`, which the command writes with, write the keys in the order of the schema as before; `encoding/json` on a document now gives the same keys and values in another order. v0.6.5's `inflate.Decompressor`, through which go-fast-core's `ziprecover` reads a package's deflated members, no longer gives back to its pool a buffer too small for the member it read, where every larger member then had a buffer made for it. v0.6.6 also adds the stored kind `master`, which this library gives with `Options.UnusedMasters` (the first entry). Over the shared corpus's OpenDocument files (192 development, 68 held out), JSON with default options, against the main branch: byte for byte the same, exit statuses and messages too, the held-out files compared by hash.
- **What a presentation's master page puts on a slide follows go-fast-core's rule for a master's content, the same in `.odp`, `.pptx` and `.ppt`.**
  - A slide whose drawing-page style declares `presentation:background-objects-visible="false"` is given its master page's own text, pictures and tables all the same, with the reason `hidden`; it was given none.
  - The handout master (`style:handout-master`) is read: its header and footer placeholders, filled from the declarations it names and hidden where its drawing-page style switches them off, and its own text and tables, with what their actions would run, are given once, after the first slide's blocks, as go-fast-ooxml and go-fast-msbin give a handout master's. Its date and page-number placeholders, the frames of the slides it prints and its pictures and objects are not read, nor counted, as there. Its event handlers were counted and given in the stored part, as the document's; they are now given with its text.
  - What the event handlers of a frame on a notes page or on the notes master would run follows the frame's blocks, after the note or the notes master's text on each notes page, as the README says of speaker notes and as a slide's frame's does; it was in the stored part.
  - **A placeholder or a notes master's header or footer that a slide switches off no longer changes the next slide's copy.** Marking a copy hidden wrote over the spans the master page's copies share, so a later slide that shows it lost a span declared hidden and had another twice. Each hidden copy now has spans and table regions of its own.
  - `TestHandoutMaster`, `TestMasterSpansOnSlidesThatHideIt`, `TestNotesFrameActions` (each fails on the main branch); `TestMasterPageText` holds the hidden copies; `TestNoSlidesWithMasters` holds a presentation with no slide, whose styles.xml is not read for a handout master.
- Over the shared corpus's OpenDocument files (192 dev, 68 held-out), JSON with default options, against the main branch: no file changes, the JSON byte for byte the same; no dev file has a handout master with text or a declared header or footer, a slide that switches off its master's objects, or an event handler on a notes page or notes master. Instructions over the 90 dev presentations and drawings, one worker, the whole command, three runs each: from 0.08% fewer to 0.13% more.
- **What an event handler or a link that runs a macro runs is given as an action, in the shape go-fast-msbin, go-fast-ooxml and go-fast-pdf give one**: a `code` block with no language, `stored=macro`, of one line, `Action `, what it does, its target and its event as the file writes them, after what it belongs to or in the stored part, recording its element's location.
  - Each event handler (`script:event-listener`, `presentation:event-listener`) was a `note` of type `field`, `stored=field_code`, `field` `event-listener`, its text the event first (`dom:click: vnd.sun.star.script:Standard.Module1.Main?language=Basic&location=document`, `dom:click: show #two`). It is now `Action run macro: vnd.sun.star.script:Standard.Module1.Main?language=Basic&location=document (on dom:click)` (the `xlink:href`, or else the `script:macro-name`), and on a slide `Action `, the `presentation:action` as written, then its target (`Action show: #two (on dom:click)`, `Action execute: /usr/bin/tool (on dom:click)`, `Action verb: 1 (on dom:click)`, `Action sound: bell.wav (on dom:click)`, `Action next-page (on dom:click)`), where it was, with the same location. `-stored=macro` now gives them, not `-stored=field_code`.
  - A link whose address runs a macro or script (`vnd.sun.star.script:`, `macro:`, `javascript:`; a `text:a`, a `draw:a`, an image map area) was counted, and its address given only with `Options.Spans` (or as a picture's `Image.Href`). It is now also an action, `Action link: ` and its address, after the paragraph, the drawings in the link or the area's notes, at the link's element.
  - **Event handlers that were neither counted nor given now are both**: those of a form control (`office:event-listeners` in `office:forms`, as LibreOffice binds a button's macro), given after the control's blocks where a `draw:control` places it, and in the stored part with the control's for one placed nowhere; those of a form itself, in the stored part; those of a sheet (`office:event-listeners` in `table:table`), after the sheet's blocks; and the macro a content validation runs on a value it does not allow (`table:error-macro`), in the stored part. A form control or a form whose `xlink:href` runs a macro or script is counted as a link that does, and given as one (a form's is no longer counted among form targets, in `input.external_reference`). The handlers held for form controls are bounded by the same 16,384 as one list of handlers, past which they are counted in `input.active_content` and in `limit.exceeded` ("event handlers past the first 16384 were counted and not given"), and not given.
  - An action keeps its kind wherever what it belongs to is read: in a table cell, a comment, a footnote or speaker notes it stands after the table, the comment, the footnote or the note, and is not part of their text; in a header, a footer, a slide's placeholder or a master page's shape it is not made a header, footer or heading (a master page's is given on each slide that shows the master, as its text is). `TestActionsStandApart` (fails without it).
  - `input.active_content` says so: event handlers and links that run a macro or script are now "(read as text into the stored part)", in core's words (`1 event handler (read as text into the stored part), 1 macro module (read as text into the stored part); none of it is run`). A `text:execute-macro` field stays a field note naming its macro, as a Word `MACROBUTTON` field's code is in go-fast-ooxml and go-fast-msbin; an event handler written inside it is an action, given before the field's note.
  - `TestActionTargets` (a text document, a spreadsheet, a presentation and a drawing, each packaged and flat: a script link and a `javascript:` link, an event handler inside `text:execute-macro`, one outside any list with only a `script:macro-name`, a form control's handler placed in a cell and on a page, a button whose address runs a macro, a sheet's handler, a validation's error macro, a form's own handler and an address of a form that runs a macro, a control placed nowhere, and the slide actions `execute`, `verb`, `show`, `sound`, `next-page`, a script handler on a shape and a `draw:a` that runs a macro; each line, its part and the bytes of its element), failing on v0.12.0; `TestEventsBound`. `TestActiveAsText`, `TestImageMap`, `TestFrameEventListeners` and `TestActiveAndEmpty` hold the new shape and message. README: `input.active_content`, the image map row, the stored part's locations and the bound on event handlers say so.
  - Over the 260 OpenDocument files of the corpus (192 development, 68 held out; JSON at the default limits, with `-spans -cells -images data`, and Markdown with `-stored -furniture -loc-markers`): 6 development files change, in all three: in 4 the 4 event handlers that were field notes are actions at the same locations, in 2 the handler of a form control, counted and given nowhere before, is an action (a list box's in a spreadsheet cell, a button's on a drawing's page), and in all 6 the `input.active_content` message changes (the spreadsheet had none before); 3 held-out files change the same way, their 3 field notes become actions at the same locations and their message changes. No other block or warning changes.

## v0.12.0

- Pins go-fast-core v0.6.4 (from v0.6.3). What it changes here:
  - **A document type declaration out of place no longer stops a stream; what follows it is read, and the document says so.** Inside or after the root element, or after another declaration, core's scanner (which reads every stream here without `Markup`) stopped at one (`xmlscan.ErrDTD`): `content.xml` failed there (`part.failed`, and everything after it was lost), and `styles.xml`, `meta.xml` and the manifest were read only as far as it (`input.stream_damaged`). It now passes over it and reads on: nothing it declares is read, and a reference to an entity it declares is kept as written. Each such declaration is counted in the document's one `input.repaired` warning (severity warning) by core's `Malformed.Message` ("1 document type declaration out of place or not written "<!DOCTYPE"", and "1 reference to an entity that is not declared" for each such reference); one with an internal subset is also said first, in core's words (`xmlscan.InternalSubsetMessage`: "1 document type declaration with an internal subset passed over: nothing it declares is read, so a reference to an entity it declares is kept as written and counted as one to an entity not declared"), counted over every stream read, a stream read twice (`styles.xml`, the one document of a flat file) once. `odpkg.NoteCuts` and `Cuts` carry the scanner's new count of them (`Stats.InternalSubsets`). The first declaration of a stream, before its root element, with an internal subset, still stops it, as before. `TestDoctypeOutOfPlace` (inside the root element with and without a subset, a second one in the prolog, in `styles.xml` and `content.xml`, in a flat file) fails on v0.6.3 and, for the declarations with a subset, on v0.6.4 without the reporting; `TestNoteCutsCarriesInternalSubsets`. README: the `input.repaired` row says so.
  - Over the 260 OpenDocument files of the corpus (192 development, 68 held out), output is byte for byte the same as with v0.6.3: JSON at the default limits, with `-spans -cells -images data`, and at ten values of `MaxDecodedBytes` from 1,000 to 1,000,000 bytes, and Markdown with `-stored -furniture -loc-markers`.
- Pins go-fast-core v0.6.3 (from v0.6.2). What it changes here:
  - **A tag, processing instruction or character reference longer than the scanner's token limit (16 MiB) is cut there, and the stream is read on after it**, in a package and in a flat file alike (core's `xmlscan.Stats.TagsCut`, `PIsCut` and `RefsCut`), said in the scanner's one `limit.exceeded` ("1 tag longer than the token limit cut"). A start tag keeps its name and its attributes as far as the limit holds them, a value that does not fit cut, and the rest of the tag is not read; a character reference longer than the limit is kept as written, as text. With v0.6.2 the stream failed there (`part.failed`, "content.xml could not be read to its end: xmlscan: a tag is larger than the token limit"), and everything after it was lost: a paragraph whose link held a `data:` address of 20 MiB took every paragraph after it with it. The README says so beside the bound on nesting. `part.failed` still says a stream that another error ends (XML the scanner cannot read past, a member that cannot be decompressed or decrypted). `TestLongAttribute` (.odt, its content.xml deflated without being held, and .fodt, made as it is read).
  - **`odpkg.NoteCuts` and `Cuts` carry every count of the scanner's bounds** with core's `Stats.MostCuts` and `AddCuts`, where they copied six counts one by one: `DoctypesCut` (which core v0.6.3 counts for a declaration read without `Markup`, as here) and the new counts were left out, and a count a later core adds is now carried too. `TestNoteCutsCarriesEveryCount` sets each count of `xmlscan.Stats` in turn.
  - Over the 260 OpenDocument files of the corpus (192 development, 68 held out), output is byte for byte the same as with v0.6.2: JSON at the default limits, with `-spans -cells -images data`, and at ten values of `MaxDecodedBytes` from 1,000 to 1,000,000 bytes, and Markdown with `-stored -furniture -loc-markers`. No file has a construct longer than the token limit.
- Pins go-fast-core v0.6.2 (from v0.6.1, whose `xmlscan.Stats.Malformed` the entries below use). What it changes here:
  - **Well-formed XML that the decompression limit cuts no longer says `input.repaired`.** A member's reader ends it with the limit's error; where the cut fell just after a `&` or inside a character reference, v0.6.1 counted what the cut left unfinished (`1 "&" that starts no reference`, `1 character reference without its digits or ";"`), so XML with nothing wrong in it had `input.repaired` beside its `limit.exceeded`, depending on where the cut fell. Core now counts nothing the end of the input cuts short, and reads the bytes before a reader's error to it. In a text document cut at a budget every 61 bytes, 670 of 6,509 cuts said so with v0.6.1 and none now; the blocks are the same, their text and locations, but for the last one, the paragraph the cut falls in, whose `Loc.Length` is 1 or 3 bytes longer in 201 of the cuts: the bytes before the limit's error that v0.6.1 dropped unread. `TestDecodeLimitCutIsNotMalformed`.
  - **An end tag's name is counted as its start tag's is**: an element whose name breaks a rule of names (`<a$b>y</a$b>`, `<text:a:b>`) is now 2 places in `input.repaired`, one for each tag, where it was 1.
  - **A comment or CDATA section left open at the end of a stream is read to the end before the stream fails** (`part.failed`), so what it holds is counted (a control character in it, for one) however the stream comes in, and the failure gives the offset of the end of the stream, where it gave that of the comment's start. `TestMalformedXMLIsSaidEndTags` (both).
  - Over the 260 OpenDocument files of the corpus (192 development, 68 held out), output is byte for byte the same as with v0.6.1: JSON at the default limits, with `-spans -cells -images data`, and at ten values of `MaxDecodedBytes` from 1,000 to 1,000,000 bytes (which cut up to 134 development and 53 held-out files), and Markdown with `-stored -furniture -loc-markers`. No file has `input.repaired`, before or after.
- **XML that breaks a rule of XML is reported** (with go-fast-core v0.6.1's `xmlscan.Stats.Malformed`). Where a stream's XML breaks a rule of XML 1.0 that the scanner reads past (an attribute value holding `<`, a `&` that starts no reference, a comment holding `--`, text after the root element, and the others core's README lists), what is written is read as before, and the document now says so with `input.repaired` at severity `warning`, the places of all the streams read summed (a stream read twice counted once), in core's words: `2 places break the rules of XML, read as written: 1 attribute value holding "<", 1 comment holding "--"`. A document that has `input.repaired` already (a damaged archive) has it once, the two messages joined with "; ". Before, nothing said so. `TestMalformedXMLIsSaid`, `TestMalformedXMLIsSaidOnce`, `TestMalformedXMLIsSaidMoreRules` (an attribute given twice in one tag, `]]>` in text, a namespace declaration not allowed).
- **Every block of the stored part records its location.** The stored part has no `Path` of its own, and its blocks had no `Loc`: user-defined properties (`meta:user-defined`), macro modules, scripts (`text:script`), declared user fields, named ranges and expressions, database ranges, and form controls no `draw:control` places. Each now has the offset and length of its element and names its stream in `Loc.Path`: `meta.xml`, `content.xml`, `styles.xml`, or a Basic module's own member (`Basic/<library>/<module>.xml`, its `script:module` found past the declaration and document type before it); in a flat file the file itself, with no `Path`. Over the 260 OpenDocument files of the corpus, 64 blocks of the 192 development files and 29 of the 68 held out gain a location. `TestStoredLocations` (.odt, .ods, .fodt, .fods).
- **What active content runs or does is given as text, and what cannot be is counted in `input.unread_content`** (severity warning), beside `input.active_content` (info), which now says so of each kind (go-fast-core's rule: active content is info because what it runs is read as text):
  - Files of scripts in another language (`Scripts/<language>/...`) are read into the stored part as `code` blocks, `stored=macro`, `name` the file's, `language` the folder's (`python`), as Basic modules are; a `text:script` whose code is in a member of the package (`xlink:href`) is read from it, and counted once. A file that is not text is a "script file not read", counted in `input.unread_content`. They were counted and not read.
  - Each event handler (`script:event-listener`, `presentation:event-listener`) is a `note` of type `field`, `stored=field_code`, `field` `event-listener`, its text the event and what it runs or does (`dom:click: vnd.sun.star.script:Standard.Module1.Main?language=Basic&location=document`, `dom:click: show #two`), after the blocks of the paragraph, frame, shape or image map area it belongs to, or in the stored part for the document's own. They were counted only.
  - A `text:execute-macro` field gives the macro it runs (`text:name`) as a field note after its paragraph, `field` `execute-macro`.
  - Each DDE connection (`text:dde-connection-decl`, `text:dde-source`, `office:dde-source`) is a field note with the program, file and item it asks for, one a line, and the connection's name in `Attrs["name"]`: a section's before the section's text, a sheet's after its blocks, a declaration or a table's link in the stored part.
  - An applet (`draw:applet`), whose code is compiled, is counted in `input.unread_content` too.
  - A library of macros linked from another file (`ooo:library-linked`) is counted in `input.external_reference` ("a linked macro library").
  - A Basic module whose code cannot be read: its member encrypted with the password of its library (as LibreOffice keeps the source of a library with a password; the compiled code beside it, `<module>.bin`, is the same module, counted once), a `<module>.bin` alone, a member with no `script:module`. It was counted as a macro module "read as text into the stored part", which it was not, and each `.bin` as one more; it is now a "macro module not read", counted in `input.unread_content`.
  - Bounds that dropped content with no warning now raise `limit.exceeded` with a count: modules of macros past 4,096, and event handlers past 16,384 (counted, not given).
  `TestCodeNotRead`, `TestActiveAsText`; `TestDDE`, `TestImageMap`, `TestFrameEventListeners` and `TestActiveAndEmpty` now hold the notes and code blocks. Over the 260 files of the corpus: on the 192 development files, 5 gain blocks (3 event handlers on slides and 1 on a sheet, 1 Python file read) and 1 changes its `input.active_content` message; on the 68 held out, 3 gain blocks (3 event handlers), no warning changes.
- **A Basic module the decompression limit cuts off says so** with `limit.exceeded` ("the code of modules of macros was cut off there or not read", with the count): what was read before the limit was kept with no warning. A file of scripts it stops says so the same way ("files of scripts were not read"). The README now also lists the 16 MiB bound on a module's code among the bounds that cut content.
- **A header or footer laid out as a table records its location.** The table becomes one `header` or `footer` block, its rows as lines of tab-separated cells, and that block had no `Loc`; it now has the table's (`styles.xml`, or the file itself when flat, with the table element's offset and length), which `-loc-markers` gives before it in Markdown and text. `TestHeaderTableLoc`.
- **The note a tracked deletion becomes records its location**: the `text:deletion` element that holds the deleted text, in `content.xml`. It had no `Loc`, both where the body marks the deletion and at the end for one the body does not mark. `TestDeletionLoc`.
- The README's status line names v0.12.0 on go-fast-core v0.6.4; it named v0.10.2 on v0.4.5.
- **XML nested deeper than 512 elements no longer loses the rest of the stream.** The scanner ended the stream at such an element (`part.failed`, "elements nested too deeply"), so everything after it was lost: a paragraph nested in 600 `text:span`s took every paragraph after it with it, in a package and in a flat file alike. The elements past the bound are now read as part of the element around them, their tags passed over and their text kept (the paragraph's text is read), counted in the one `limit.exceeded` the scanner's bounds raise ("bounds of the XML scanner reached: 92 elements nested too deep read as part of their ancestor"), and the stream is read on (go-fast-core's `xmlscan.Options.FlattenDeep`). Files nested no deeper read as before: JSON and Markdown (with headers and footers) over the 260 OpenDocument files of the corpus (192 development, 68 held out) are byte for byte the same. `TestDeepNesting` (.odt and .fodt), `TestNestingAtTheBound`.

## v0.11.0

- **The module moved to `github.com/go-fast-docs/go-fast-odf`**, with the repository, which is now in the go-fast-docs organisation. Import it by its new path. Earlier versions stay available under the old path, `github.com/AOShei/go-fast-odf`, from the Go module proxy.
- Pins go-fast-core v0.5.0, the same move for core: its types now come from `github.com/go-fast-docs/go-fast-core`, which is why the minor version goes up. The documents the library returns are unchanged.
- The command's note for an embedded file it does not read, which points to the command gofast and appears in the document's warnings, names `github.com/go-fast-docs/go-fast`.

## v0.10.3

Memory held in proportion to the limits, as go-fast-core's `limittest` asks of every library: a small file that stands for far more must cost memory in proportion to `MaxDecodedBytes` and `MaxTextBytes`, not to what it stands for. `TestAmplification` (new) reads 20 such files under limits of 4 and 16 MiB; a case about the text limit sets the decompression limit to the same, the documented bound on what is held decompressed. Output unchanged over the 192 dev ODF files (JSON, by default and with `-images data -spans -parts 1-2`).

- **Every slide, page and sheet is charged to the decompression budget as it is made.** A part cost some 1 KiB of memory however little it held, and nothing charged it: an empty `<draw:page/>` (12 bytes) or `<table:table/>` held about a hundred times the decompressed bytes it took, and the parts were then copied once more into the document. Each is now charged `BlockCost` to `MaxDecodedBytes` before it is made, and one that does not fit stops the reading there with `limit.exceeded` (the decode limit's message, on the last part); the parts are kept in place, not copied. Empty slides (standing for 1600 MiB), peak at 4 and 16 MiB: 355 and 1383 MiB before, 58 and 132 MiB now; empty sheets: 142 and 426 MiB before, 31 and 75 MiB now (the same under the text limit). `TestAmplification/empty_slides`, `empty_sheets`, now also under the text limit.
- **An embedded file the decompression limit stops is listed with `limit.exceeded`**, not `child.failed` ("odpkg: decompressed size limit reached"): an OLE object's member, a sub-document's members. It is listed in `Children` as before, with the decode limit's message. `TestAmplification/OLE_object_member`; in `nested_documents` under the lower limit, the document past the deepest read.
- **A picture held in a flat file in base64 is charged to the decompression budget as it is read**, not once all of it (up to 64 MiB) was held. Peak at 4 and 16 MiB: 22 and 64 MiB before, 12 and 42 MiB now. A picture past 64 MiB of base64 is now charged for what was read of it. `TestAmplification/base64_picture`.
- **`text:s` costs no allocation of its own**: the spaces were copied out of a shared run of 64 KiB on every `text:s`. Counted spaces (4 GiB of spaces in 1.6 MiB of XML), peak at 4 and 16 MiB: 12.5 and 36.6 MiB before, 8.6 and 20.7 MiB now. `TestAmplification/counted_spaces`.
- A sub-document packed again to be handed on, and the package an encrypted package holds, were already bounded by and charged to `MaxDecodedBytes` (each byte inflated is charged as it is read); under the text limit alone they were bounded only by its 2 GiB default (3584 and 2629 MiB held). With both limits set: 8.0 and 32.5 MiB, and 28.9 and 53.9 MiB. `TestAmplification/nested_sub-documents`, `encrypted_package`.
- `BenchmarkExtract`: one allocation fewer a document (two for the presentation), time within the machine's noise.
- Pins go-fast-core v0.4.9, for `limittest` (tests only).

## v0.10.2

- Pins go-fast-core v0.4.5: non-ASCII text is cleaned in whole stretches (French text about a fifth faster to clean, CJK text twice as fast); output unchanged (Markdown and text the same as v0.10.1 over the 192 dev files).

## v0.10.1

- **Places in the Markdown and text output** (`-loc-markers`, go-fast-core v0.4.2; the source-traceability audit's fix 4): a line before each block that has a place, its part and its location as the JSON gives it (`<!-- loc body 1 offset=1234 length=310 -->` in Markdown, `[loc ...]` in text), so that a chunk of the rendered text keeps its citation. Off by default. Pins go-fast-core v0.4.2; output otherwise unchanged.

## v0.10.0

- **Every embedded document says where it stands** (`Source.Origin`, go-fast-core v0.4; the source-traceability audit's fix 9): the part its frame is in (the text body, a slide, a sheet; none on a master page, which every slide shares) and the frame's place (`draw:frame`'s bytes in its stream, or in a flat file). **The frame's replacement picture names its document** (`Attrs["child"]`). Pins go-fast-core v0.4.1.
- **The command writes embedded documents as documents of their own with `-children=separate`**, at any depth, each after its parent with its `source.origin`. `TestChildrenSeparate`; `TestEmbeddedDrawing` checks the origin is the frame's bytes.
- Over the shared corpus's ODF files (dev and held-out, held-out run and counted only): output the same but for the 3 files with embedded documents, which gain their origins.

## v0.9.0

Source traceability for ODF text (the audit's fix 2: ODT blocks had no place but an `xml:id` or bookmark, ~2%). Pins go-fast-core v0.4.0.

- **Every block records its location**, `Loc.Offset`/`Length`, the bytes of its element in its stream: the text body's `Part.Path` is `content.xml` (new), and a block from `styles.xml` (a header's or footer's paragraph) names it in `Loc.Path`, as does every block of a spreadsheet, presentation or drawing (whose parts name no stream; their cell ranges and boxes are kept). A paragraph or heading its `text:p`/`text:h`, a table its `table:table` and **each row its `table:table-row` in `Table.RowLocs`** (new; a repeated row's place shared by its repetitions), a footnote its `text:note`, a comment its `office:annotation`, a picture, formula or chart its `draw:frame`. A flat file's places are in the file itself and name no stream.
- Over the shared corpus's dev ODF files, every placed block's bytes begin and end at the element it came from; 94% of ODT blocks are placed (the rest: stored data, and 3 notes of tracked deletions), and every block of presentations and drawings but stored data. Output otherwise the same, dev and held-out (held-out run and counted only), with and without spans. `TestTextPlaces` (a package and its flat form); `FuzzFlat` checks every place is in the flat file (240 s).
- Cost on the dev ODF files: +0.4% instructions, +0.2% bytes.

## v0.8.0

- **A document held whole in a flat file is handed on, and listed in `Children`.** In a flat file (`.fodt`, `.fods`, `.fodp`, `.fodg`), LibreOffice writes an embedded text document, spreadsheet, presentation or drawing whole in its frame's `draw:object`, as an `office:document`. It was counted in `input.unread_content` ("embedded document held in a flat file") and not read. Its bytes are now handed to `Options.ExtractChild` as a flat file of their own (media type `…-flat-xml`, by its body element), named by the frame or else `object`, with the file's XML declaration and the namespace declarations of the file's root that it lacks, as the documents of a package are handed on packed. Formulas and charts held so are read in place as before. One whose bytes cannot be taken out as they stand (read from an entity's replacement, a file not in UTF-8) is still counted. **Changes output**: such files gain a child and lose the warning. Checked on LibreOffice's own flat form of the corpus's `lo-bnc822341.odp`: the child's text is that of the packaged file's child. No file of the shared corpus has such a document (odf-flat, odt, ods, odp, odg, dev and held-out, held-out run and counted only): none changes. `TestFlatHeldDocument`, `TestEmbeddedDrawing`; `FuzzFlat` now reads held documents (12.8 M inputs).

## v0.7.1

- **Pins go-fast-core v0.3.1; embedded files are handed over with `OwnedBytes`.** Every embedded file given to `Options.Child` (a sub-document packed as a package of its own, an OLE object's member or what core's `oleobject` takes out of it, an object of a flat file decoded from base64) is read into a buffer of its own, and is now handed over as `gofastcore.OwnedBytes(data)` instead of `bytes.NewReader(data)`, so that go-fast-pdf reads an embedded PDF in place, without a second copy. The output is unchanged.

## v0.7.0

- **A script's or macro's language is `Block.Language` (go-fast-core v0.3.0, schema 0.4)**, `"language"` on the block in JSON, where it was `Attrs["language"]`: `text:script` code and Basic modules in the stored part.

## v0.6.0

- **Requires Go 1.26** (was 1.25), the oldest Go release still supported, as every module of the series now does (go-fast-core's README, Series conventions: the minimum follows Go's supported releases). CI tests Go 1.26 and the latest stable release.
- **Performance: the attributes of a style element are found in one
  pass.** Reading a style, its text properties, its paragraph, table and
  drawing-page properties and a list level, the reader looked up each
  attribute it takes with its own pass over the element's attributes
  (about ten for text properties). It now notes in one pass which of the
  names it takes the element has, and looks up only those; an attribute
  whose prefix is the element's, or one already resolved on it, is read
  at its place. The answer is the same in every case: the first
  attribute in the namespace wins, an undeclared prefix ends the scan
  where it did, and a value is decoded only where it was. A style's name
  is turned into a string once, not twice, and its family, when one ODF
  defines, not at all. Measured with the processor's instruction counter
  in process, one worker, best of five rounds with base and head in
  turns, over the bench sets, library only:

  | Set | Instructions | Allocations |
  |---|---|---|
  | ODT (2,457) | -2.23% (27.73 to 27.11 billion) | -28.7% (6.46 to 4.60 million) |
  | ODS (1,265) | -0.19% (87.21 to 87.05 billion) | -4.3% (14.39 to 13.77 million) |
  | ODP (61) | -0.68% (3.298 to 3.275 billion) | -20.7% (372,640 to 295,490) |

  The rounds of one tree differ by up to 0.44% (ODS), so the ODS change
  is noise. Bytes allocated -2.5% (ODT), -0.3% (ODS), -1.0% (ODP).
  Output (JSON with spans, Markdown, JSON with cells) identical over
  every ODF file of the shared corpus (dev and held-out), the bench sets,
  the fixtures and the inputs the tests and fuzz seeds pass to `Extract`
  (8,555 files).

- **Performance: style elements the library does not use are skipped**
  (from the second benchmark). Reading styles.xml and the automatic
  styles, the fonts (office:font-face-decls), the data styles (number:*),
  what properties elements hold beyond their attributes (tab stops, the
  complex colours LibreOffice writes, background images), the label
  alignment of list levels, the placeholders of presentation page layouts
  and the header and footer styles of page layouts are passed over with
  the scanner's `Skip`, which does not read their attributes or decode
  their text. A list level's label text properties are still read where
  the list style sits within a style (as Impress writes them).
- **Performance: a sheet's cells keep the last eight cell styles resolved**,
  not only the last one: cells that alternate between a few styles (a
  column's default, a cell's own) no longer look each one up again.
- Measured with the processor's instruction counter in process, one
  worker, best of five rounds with base and head in turns, over the bench
  sets (2,457 ODT, 1,265 ODS, 61 ODP), library only:

  | Set | Skipping alone | Eight styles alone | Both |
  |---|---|---|---|
  | ODT | -1.57% | -0.14% | -1.42% |
  | ODS | -0.08% | -0.48% | -0.74% |
  | ODP | -0.71% | +0.04% | -0.75% |

  The rounds of one tree differ by up to 0.4% (1.0% once), so changes
  that small are noise. ODS allocations -10.1% (16.01 to 14.40 million);
  the others' allocations unchanged. Output (JSON with spans, Markdown,
  JSON with cells) identical over every ODF file of the shared corpus
  (dev and held-out), the bench sets and the inputs the tests and fuzz
  seeds build, except two fuzz-mutated inputs whose content.xml already
  could not be read to its end: the warning gives the same byte but now
  names the mismatched end tag, where before it named an undeclared
  prefix inside a skipped element.

- **Pins go-fast-core v0.2.3.** The command uses core's
  `Document.Remarks` (the line on standard error naming a document's
  warnings of severity error) and `PointToGofast` (the message of an
  embedded file it does not read names `gofast`) in place of its own
  copies; what it writes is the same.
- **The command's message for an embedded file it does not read names
  `gofast`**: such a file is listed with `child.unsupported`, and the
  message now ends "the command gofast of github.com/AOShei/go-fast reads
  embedded files of every go-fast format", as in every go-fast command.
- **The command says where embedded files of other formats are read.**
  They are still listed only; the command's documentation and the README
  now name the umbrella command `gofast` of go-fast, which reads documents
  with files of other formats in them. Library commands hand embedded
  files only to the extractors they already import, one way
  (go-fast-core's README, Dependencies). Documentation only.
- **Pins go-fast-core v0.2.4; the command writes JSON with
  `Document.AppendJSON`** (core's README, JSON) in place of a
  `json.Encoder`, with the same options (no HTML escaping; indented by
  two spaces for one input, one line per document for several) and the
  same newline after each document. The JSON is appended to one buffer,
  reused from one document to the next and let go after a document that
  leaves it larger than 64 MiB: between documents the command keeps at
  most that much, as much as the largest JSON written so far (39 MiB,
  indented, for the largest of the files below). The output is the same
  byte for byte: over the shared corpus's OpenDocument files, the bench
  sets' ODT, ODS and ODP files and the fixtures (4,049 files, held-out
  files run and counted only), as JSON with one input and with several,
  each with spans and without, and as Markdown with one input and with
  several, standard output, standard error and the exit status are
  those of the command before. Measured with the processor's
  instruction counter over the whole process (every thread), the command
  over the 4,049 files as JSON with `GOMAXPROCS=1`, the code before, the
  code before with only core v0.2.4, and this change in turns, best of
  5: 158.80 to 134.43 billion instructions (-15.3%): core v0.2.4 alone
  (its inflate and xmlscan) -3.3%, and `AppendJSON` a further -12.5%.
  Peak resident memory, least of 5 runs: 178.8 to 215.4 MiB (227.0 with
  core v0.2.4 alone), where the runs of one build differ by up to 59 MiB.

## v0.5.0

- **Performance: fewer allocations on slides and in paragraphs** (F6,
  from the second benchmark): putting a page's shapes in order reuses
  its buffers and writes the blocks straight into the slide's (it made
  `titles`, `rest` and `out` afresh for each page, and `addMasters` a
  sorted copy, a slice for each placeholder and copies of the master's
  blocks for each slide); a paragraph's style name is made a string once,
  not twice, when it is looked up; and the elements of a paragraph are
  switched on by the scanner's bytes of their names, not a string made
  of each. Over the bench sets, best of three rounds against main:
  ODP allocations -12.2% (429,791 to 377,466), bytes -10.4% (86.7 to
  77.7 MB), instructions -0.5%; ODT allocations -11.5% (7.39 to 6.54
  million), bytes -1.1%, instructions -0.5%; ODS allocations -1.0%.
  Output identical over the corpus and the bench sets.
- **Pins go-fast-core v0.2.2** (was v0.2.1), whose `oleobject.Inspect`
  gives a storage whose only stream that could hold the file is empty
  (a CorelDRAW or WordPerfect object with an empty `contents` beside its
  own streams) as the object itself, `Storage`, handed on whole as
  `application/x-ole-storage`. odf's fallback in `oleObject` for an empty
  stream, which did the same, goes. Its `xmlscan` now matches an end tag
  to its start tag byte for byte and takes a prefix that is not declared
  as an error. Over the OpenDocument sets of the shared corpus and the
  fixtures (266 files, the held-out ones run and counted only) and the
  bench set (3,783 files, which hold the 10 such objects), as JSON with
  spans and cells, the output is byte for byte the same.
- **Pins go-fast-core v0.2.1**, whose `oleobject.Inspect` takes the
  stream that holds an embedded object, and a Word, Excel or PowerPoint
  document its class names whose streams are there, over an empty
  `contents` beside it. odf's workaround, which handed every object whose
  stream was empty on whole as the manifest names it, goes. Of the 18
  bench objects it handed on so, 3 are now Excel workbooks (`Object
  1.xls`, `application/vnd.ms-excel`) and 5 Word documents (`.doc`,
  `application/msword`); the other 10 (9 CorelDRAW drawings, 1
  WordPerfect document) have only an empty `contents` among the streams
  core knows, which v0.2.1 still takes: odf hands them on whole as
  `application/x-ole-storage`, as core names another program's compound
  document (they were `application/vnd.sun.star.oleobject`). Nothing
  else changes over the corpus and the bench sets; the held-out files do
  not change. Of the rest of v0.2.1, the faster `cfb` name index serves
  the reading of OLE objects; `numbering` and `element_data` are not
  used here.
- **Speaker notes are text with its formatting, as in go-fast-ooxml**
  (Andrew, 2026-12-01):
  - a picture, a chart, another embedded object or a sound or video on a
    notes page or the notes master is no longer given as a block (or an
    embedded document) but counted in `input.unread_content` with
    go-fast-ooxml's kinds ("picture in speaker notes", "chart in speaker
    notes", "object in speaker notes", "audio or video clip in speaker
    notes"), an object and its replacement picture once;
  - a list item's label in the notes is not given, as go-fast-ooxml gives
    none (it was put in the note's text);
  - the notes master's header, footer and own text after a slide's notes
    come in the order the notes master stores them, as go-fast-ooxml
    gives them (its own text came first); as before, and as go-fast-ooxml
    gives them only for a slide with a notes slide, only a slide with a
    notes page (`presentation:notes`, which LibreOffice writes for every
    slide) has them.
  Corpus and bench sets: one bench ODP file changes (3 notes lose their
  label "1."); no notes there hold a picture or an object.
- **Performance: a sheet's regions are found in one pass** (O16): the
  cells of a band are put in their column groups by a search among the
  groups, not a pass over the band for each group, which cost the band's
  cells times its groups (rows x columns^2/4 for columns filled and empty
  in turn). A band of 50 rows and 2,000 such columns: 231 to 27 ms
  (`BenchmarkFindRegionsWide`). No sheet of the corpus or the bench sets
  is like that: their counts do not change (within 0.5%), and the output
  is the same; `TestFindRegionsSame` checks the regions against the way
  they were found before on 20,000 random sheets.
- **Performance: the last paragraph style resolved is kept** (with P-8):
  paragraphs one after another, and the cells of a sheet, mostly share
  one style, which was looked up again for each. Bench ODS: 93.0 to 90.6
  billion instructions (-2.6% more; -9.7% with P-8 and O16 against the
  round's features before them, -9.7% against v0.4.6's main too); ODT,
  ODP and the corpus unchanged (within 0.8%). Output identical.
- **Performance: a sheet's cells are read faster** (P-8): a cell's
  attributes are read in one pass over them (core v0.2.0's
  `xmlscan.AttrAt`) instead of an `Attr` call each, and the last cell
  style resolved is kept, as neighbouring cells mostly share one. The
  1,265 bench ODS files take 7.5% fewer instructions (100.5 to 93.0
  billion, best of three rounds, the branches in turns); the other sets
  are unchanged (within 0.8%). The output is the same, byte for byte, over every
  ODF file of the corpus and the bench sets.
- **A cell of a value type core does not name gives no value detail**:
  with `Options.Cells`, a sheet's cell whose `office:value-type` is not
  one of OpenDocument's (`float`, `percentage`, `currency`, `date`,
  `time`, `boolean`, `string`) gave its `office:value` with no type, which
  `Validate` rejects. Found by fuzzing (`FuzzSheet`); the input is kept
  as a seed. No file of the corpus or the bench sets has one.
- **Macros are read into the stored part**, as go-fast-ooxml reads a VBA
  project's: the code of each module of a Basic library
  (`Basic/<library>/<module>.xml`, and a flat file's `ooo:module`), a
  `code` block, `stored=macro`, with its `name`, `language` and
  `Attrs["library"]`; `input.active_content` says the macro modules were
  read as text into the stored part. Files under `Scripts/` (other
  languages) count as script files and a linked library as a linked
  macro library, neither read. The macros were counted only, so the
  warning, at info, spoke of content left out (core: never info). A flat
  file's `office:scripts`, read twice (for the styles and the content),
  is counted once. Dev: 5 modules in 5 files; held-out: 4 in 3; bench: 4
  in 2.
- **Slides and drawing pages read as go-fast-ooxml reads .pptx slides**
  (O3, O7, O8, O9; one change, the four share the reading of a page):
  - **Size and boxes** (O7): a slide or page has `Width` and `Height` in
    points from its master's page layout, and every block from a shape
    has `Loc.BBox`, the shape's box in points, from `svg:x/y/width/height`,
    `draw:transform` (its upright box once turned, scaled, skewed, moved)
    or a line's two ends; a group has its shapes' box. Notes pages give
    no boxes (their places are not the slide's).
  - **Reading order** (O8): the title first, then go-fast-core's `order`
    by the boxes, as go-fast-ooxml and go-fast-msbin order slides (shapes
    that start beside each other from the left; a group as one thing,
    its shapes ordered within; off the slide after on it; no place last).
    It was the exact `svg:y`, then `svg:x`, and a shape with no place took
    the place of the one before.
  - **Footer, date and page number** (O3): the footer, date-time and
    page-number placeholders of a slide's master are given on each slide
    as `footer` blocks (a header placeholder as `header`), filled with
    the footer and fixed date the slide names
    (`presentation:footer-decl`, `date-time-decl`), its number and the
    number of slides, read with the slide's own shapes, and `hidden`
    where the slide's drawing-page style switches them off
    (`presentation:display-footer="false"` and the others). They were
    lost: the footer on every slide of a deck, with no warning.
  - **Subtitle and notes** (O9): a subtitle is a heading of level 2; the
    speaker notes are a `note` of type `speaker` for each paragraph (they
    were one note for the whole page, tables flattened into it), a table
    stays a table; a page-number field shows the slide's number (it gave
    `<number>`); after the notes, the notes master's header and footer
    placeholders, filled as the notes page declares and hidden where its
    style switches them off, and its own text. The notes page's date and
    page number placeholders are not read, as in go-fast-ooxml.
  Bench set: all 61 ODP files change: 1,517 slides gain a size and
  14,843 blocks a box; 1,656 footers (1,318 of them hidden by the slides'
  switches, mostly page numbers LibreOffice switches off), 157 subtitles.
  Dev: 87 files (138 slide and page sizes, 561 boxes, 101 footers, 9
  slides that had no text now have their footer); held-out: 26 files.
- **A sheet's blocks follow their cells** (O1, core's rules 8 and 9, as
  go-fast-ooxml orders them): a table at its first cell, a comment at its
  cell, a drop-down list at the first cell it is for, a drawing at the
  cell it is anchored to; at one cell a table, then notes, then drawings;
  a comment or list on a cell of a table follows that table directly, in
  the order of the table's cells, comments before lists at one cell. All
  the tables came first, then every comment, then every list. **A
  drawing anchored to a cell** (a text box, picture or chart that is a
  child of `table:table-cell`) is blocks of its own at the cell: its text
  was read into the cell's text, and a chart's title and data became
  cells. Bench set: 198 ODS files change; 7,614 paragraphs, 12 list items
  and 69 chart captions come out of cells, which leaves 79 tables that
  held only them; dev: 3 files (the notes move up to their tables, and
  one text box leaves its cell); held-out: none.
- **Cell links in the tables of texts, slides and drawings** (B6): with
  `Options.Spans`, a cell that holds a link says where it links to (its
  first link) in `Table.Cells`, as a sheet's cell does and as go-fast-rtf
  gives a table's; the link was only a span lost in the cell's text.
  Bench set: 862 cells in 99 ODT files and 23 in 1 ODP file; the corpus:
  none.
- **DDE connections are active content** (O5), as a `DDE` field is in
  the Word libraries (core's `fieldcode`): each `text:dde-connection-decl`,
  a section's `text:dde-source` and a sheet's `table:dde-link` or
  `office:dde-source` ("1 DDE connection, which asks another program for
  data"). They were not reported, but a section's `text:dde-source`,
  which counted as a linked section in `input.external_reference` and no
  longer does. The data last received stays the text. No file of the
  corpus or the bench sets has one.
- **A script is not text** (O4): the code of a `text:script` was read
  into its paragraph ("Before alert('x'); after.") and not counted. It is
  now a `code` block of the stored part, `stored=macro`, `language` its
  `script:language`, as go-fast-html stores a script, and counts in
  `input.active_content` (read as text into the stored part); a script in
  another file counts there as a linked script and, outside the package,
  in `input.external_reference` ("a script"). No file of the corpus or
  the bench sets has one.
- **Index marks keep their entries** (O13): the entry an index mark in
  point form adds (`text:alphabetical-index-mark`, `text:toc-mark`,
  `text:user-index-mark`, its `text:string-value` after an alphabetical
  entry's keys) is a `note` of type `field` after its paragraph, stored as
  a field code, as go-fast-ooxml and go-fast-rtf give Word's `XE` and `TC`
  fields. It was left out. No file of the corpus or the bench sets has
  one.
- **Form targets are outside references** (O12): where a form sends its
  data (`form:form`'s `xlink:href`) and the database it reads
  (`form:connection-resource`) count in `input.external_reference`
  ("a form target", "a data source"), as go-fast-html counts a form's
  `action`. No file of the corpus or the bench sets has either.
- **A paragraph is anchored by the bookmark that starts it** (O10):
  without an `xml:id` (which LibreOffice rarely writes), `Loc.Anchor` is
  the name of a `text:bookmark` or `text:bookmark-start` before any of the
  paragraph's or heading's text, as go-fast-rtf and go-fast-msbin anchor
  one. Bench set: 1,608 anchors in 255 ODT files (none had one); dev: 13
  in 3 files; held-out: 4 in 3 files.
- **Cost of reading style kinds** (with O6): what a paragraph style's
  name declares is worked out once for each style and the styles that
  inherit from it, automatic styles ("P12") are passed over, and the
  resolved style keeps it as a number. O6 as first written made the
  bench ODT files take 2.5% more instructions; with this, the round's
  features cost 1.6% there (28.2 to 28.6 billion; against v0.4.6's
  main, with core v0.2.0's gains, -0.3%). Output identical.
- **Paragraph styles that declare a kind** (O6, go-fast-core's
  `KindOfStyle`, the one table go-fast-ooxml, go-fast-msbin and
  go-fast-rtf read): a `text:p` in `Title` is a heading of level 1 with
  `Attrs["style"]` `title`, in `Subtitle` one of level 2 with `subtitle`,
  in `Quotations` (and Quote, Intense Quote, Block Text) a `quote`, in
  `Preformatted Text` (and Source Code, Plain Text and the others) a
  `code` block, through `style:parent-style-name`, also when the file
  names a parent it does not define. "Horizontal Line" is read by the
  same table (case and escapes as core reads them). They were plain
  paragraphs. Bench set: 56 ODT files, 43 headings, 50 quotes and 206
  code blocks (19 files use Preformatted Text, mostly for prose converted
  from text or HTML: a named style is a declaration); dev: 1 heading;
  held-out: 1 file, 57 quotes.
- **A table in a header or footer is one `header` or `footer` block**
  (O2, core's rule for authors 6), its rows as lines of tab-separated
  cells, as go-fast-ooxml and go-fast-msbin give one; it was a `table`
  block, not furniture, which the renderers showed. One that a switched
  off header or footer holds is hidden with it, and one repeated in two
  master pages is given once, as paragraphs are. Bench set: 51 tables in
  37 ODT files become 45 blocks (6 were repeats); dev: none; held-out: 1
  file.
- **README** (O14): the status line says main is on go-fast-core v0.2.0
  for v0.5.0; sparse regions raise `table.region_split`, not
  `odf.region_split`; the warnings section describes this round's
  wording and rules. The speed table and `bench/README.md` are refreshed
  by the benchmark pass before the release.
- **OLE objects are unwrapped** (O11, with go-fast-core v0.2.0's
  `oleobject`, as every go-fast library unwraps them): the file an
  object packager wrapped is handed on with its own name, a `Package`
  stream (an OOXML file) or `CONTENTS` as the file it is, a Word, Excel
  or PowerPoint document stored as the object's streams with its
  extension and media type (`Object 1.xls`,
  `application/vnd.ms-excel`); an `Equation Native` object is counted as
  an equation in `input.unread_content`, and a linked object in
  `input.external_reference`. They were handed on as LibreOffice stores
  them, a compound file named `application/vnd.sun.star.oleobject`, which
  no extractor reads. A flat file's OLE object (`office:binary-data` in
  `draw:object-ole`) was not handed on at all, and now is. A member that
  is not a compound file, or whose file is an empty stream (17 Excel
  objects of the bench set have an empty `contents` stream beside their
  `Workbook`, which `oleobject` takes first), is handed on whole as
  before. Over the corpus and bench files, of 59 objects: 17 files in
  streams (the 3 of the dev set among them), 5 Excel workbooks, 18
  compound documents of other programs, 1 equation, 18 handed on whole
  (17 with an empty stream, 1 not a compound file).
- **Breaking: user-defined properties are stored data** (core v0.2.0's
  stored kind `custom_property`): each `meta:user-defined` is a paragraph
  of the stored part, first there, its value as text and its name in
  `Attrs["name"]`, as every go-fast library now gives a property the
  author or a program defined. It was `Metadata.Extra["custom:<name>"]`.
  Over the corpus and bench files: 3,170 properties in 730 files (54 in
  12 dev files, 22 in 2 held-out, 3,094 in 716 bench files). The program
  that wrote the file stays `Metadata.Application` only (core removed
  the stored kind `generator`, which this library never wrote).
- **Breaking: the deprecated warning constants are removed** (Andrew,
  2026-12-01, with the minor release): `WarnUnreadContent`,
  `WarnRegionSplit`, `WarnFormulaNoValue`, `WarnPartDamaged` and
  `WarnControlCharsRemoved`, which had core's shared values since v0.2.0,
  and `WarnPropertyTruncated` (`odf.property_truncated`), raised by no
  version since v0.1.2. Use go-fast-core's `WarnInputUnreadContent`,
  `WarnTableRegionSplit`, `WarnTableFormulaNoValue`,
  `WarnInputStreamDamaged` and `WarnTextControlCharactersRemoved`. The
  codes raised do not change.
- **What the XML scanner's bounds cut is said** (core v0.2.0,
  `Stats.Cuts`): attributes past the 1,024th of one tag, attribute values
  cut, element names kept in part, namespace declarations not read,
  entity references not expanded and elements nested too deep, over every
  stream read (the manifest, `meta.xml`, `styles.xml`, `content.xml`,
  embedded formulas and charts), are one `limit.exceeded` (error) on the
  document worded by core's `CutMessage`. They were dropped without a
  word. A stream read more than once (`styles.xml`; a flat file, read
  once for each of its streams) counts once. No file of the corpus or
  the bench sets reaches a bound.
- **Warnings follow go-fast-core v0.2.0's rules and wording.**
  - `input.active_content` is worded by core's `ActiveContentMessage`,
    each kind with its number: macro modules (each module of a Basic
    library, each file of another language's scripts, each `ooo:module`
    of a flat file), event handlers (each `script:event-listener` or
    `presentation:event-listener`), links that run a macro or script,
    fields that run a macro (`text:execute-macro`), applets. It said
    "the document holds macros, scripts or event handlers". An
    `office:scripts` whose libraries hold no module (LibreOffice writes
    one, empty, in every flat file) and a Basic directory with no module
    no longer count: 19 dev and 5 held-out files of the corpus, all flat
    files, lose a warning about macros they do not have. The 6 dev, 3
    held-out and 9 bench files with macros, handlers or macro links keep
    it, with their kinds.
  - The text and decode budgets' `limit.exceeded` are worded by core's
    `TextLimitMessage` and `DecodeLimitMessage` ("the limit on text
    (Limits.MaxTextBytes) was reached; the document is cut off there").
  - `part.no_text` is info, as core says (nothing is missing from the
    output); it was a warning. 1,110 parts of the corpus and bench files
    say so (1,056 empty sheets).
  - A shared code is raised once for the document: control characters
    removed from the text and from the properties are one
    `text.control_characters_removed` ("3 ... were removed from the text
    (1) and the document properties (2)"), and the manifest, `meta.xml`
    and `styles.xml` that could not be read to their end are one
    `input.stream_damaged` naming each; a second stream that fails on a
    part is said in the part's one `part.failed`. No file of the corpus
    changes by this.
- **Pins go-fast-core v0.2.0 (schema 0.3).** Every document now says
  `schema_version` 0.3. An embedded document past core's depth limit
  (`Limits.MaxDepth`) is a stub with `limit.exceeded` (error), no longer
  `child.not_extracted`: reaching the bound is a cut like any other. The
  pin alone changes nothing else over the corpus's OpenDocument files
  (192 dev, 68 held-out) and the 3,783 bench files.

- **`input.unread_content` is one warning, worded by core's
  `UnreadContentMessage`**, as in every library: `2 embedded objects, 1
  floating frame, 1 plug-in`, where there was one warning a kind, `2
  embedded objects not read`, and plug-ins and floating frames were one
  kind. The counts do not change. No file of the corpus raises it:
  nothing there changes.
- **Pins go-fast-core v0.1.34** (after v0.1.33): `UnreadContentMessage`
  (used below), the DOS code pages 437 and 850 and 20 GB18030 pairs
  corrected in core's `charset`, which this library does not use (an
  OpenDocument file is XML in UTF-8). The pin alone changes no document
  over the corpus's OpenDocument files (192 dev, 68 held-out).
- **`Image.Href` is given whatever `Options.Spans` says** (Andrew's
  decision D5, as go-fast-ooxml, go-fast-msbin and go-fast-rtf give it):
  it is the image's own field, not a span, for a picture in a `draw:a`
  and for one in a `text:a`. It still counts against the text budget.
  With spans on nothing changes; with spans off, over the corpus, the one
  dev file with a linked picture (`tika-testODTEmbeddedImageLink.odt`)
  gains its address, and nothing else changes.
- **Image map areas keep their address.** The notes of an image map's
  area (its `svg:title` and `svg:desc`) carry the area's address as a
  link span over their whole text, with `Options.Spans`; the address was
  not given. go-fast-html gives the notes of an `area` the same link. An
  area with an address and no title or description has no note, and its
  address is still not given; an area with `draw:nohref` has no link. No
  file of the corpus has an image map: nothing there changes.
- **`Image.Href`** (core v0.1.33): a picture inside a drawing's link
  (`draw:a` around a frame, or around a group of frames; in a text, on a
  slide or a page) or inside a text link (`text:a` around a frame in a
  paragraph) has the link's address, as a link span over text has it,
  with `Options.Spans` as links are. It counts against the text budget.
  `Markdown()` writes the link around the picture. go-fast-html gives a
  picture inside an `a` the same way. Over the corpus with spans on, the
  one dev file with a `draw:a` (`tika-testODTEmbeddedImageLink.odt`)
  gains its picture's address; no held-out file changes; with spans off
  nothing changes.
- **`input.external_reference` is worded by core's
  `ExternalReferenceMessage`**, as in every library, and names the kinds
  of reference found, in the words go-fast-html uses for the same things.
  It always said `(linked pictures, linked sections)`, whatever was
  found, and `1 references`; a linked table was called a linked picture
  or section. Now: `1 reference to a file or address outside the document
  (a linked table); nothing was fetched`. The metadata's instruction to
  reload from an address (`meta:auto-reload`) is `an address to reload
  from`, as go-fast-html words `<meta http-equiv=refresh>` with an
  address, and is one reference in the number, as core counts a reference
  of the file as a whole: it was added after the number (`; and an
  instruction to reload the document from an address`), or alone was a
  sentence of its own. The references in the content are counted as
  before. Over the corpus, the message of the 4 dev files that have one
  changes (a linked table in 2, a linked picture, a linked section); no
  held-out file has one, and no file an instruction to reload; nothing
  else changes.
- **Pins go-fast-core v0.1.33** (after v0.1.31). The pin alone changes
  no output: over the public corpus's OpenDocument files (192 dev, 68
  held-out) and the repository's test data, with spans on and off, every
  document is the same as on v0.1.31.
- **A table's header rows may be all its rows**, where the file declares
  them so: a one-row table on a slide whose first row takes the header
  styles, a table whose rows are all in `table:table-header-rows`, a
  chart's data table, a sheet region within the print titles. A table had
  to keep one row of body before, while go-fast-ooxml gives a one-row
  PowerPoint table with `firstRow` one header row; core allows it
  (`HeaderRows`). Over the corpus: one dev table (`lo-tdf159666.odg`) and
  one held-out file change.

- **The titles and descriptions of an image map's areas are read.**
  `draw:image-map` in a frame was skipped. Each area's `svg:title`
  (LibreOffice's alternative text of the area, HTML's `area alt`) and
  `svg:desc` are now `note` blocks of type `attribute`, as go-fast-html
  gives an area's `alt`, after the frame's picture, also with
  `ImagesNone`; a description that repeats the title is given once. An
  area's address is an ordinary hyperlink, so it raises no
  `input.external_reference`; an address that runs a macro, and an
  area's event handlers, raise `input.active_content`. No file of the
  corpus or of the repository's testdata has an image map: nothing
  changes there.

- **A frame's event handlers are active content.** `office:event-listeners`
  in a `draw:frame` was skipped, so a frame's handlers (what it runs when
  clicked) did not raise `input.active_content`; they now do, as
  handlers elsewhere in the document do. Over the corpus nothing
  changes: the one dev file with a frame's handlers
  (`tika-testODSMacro.ods`) has macros and had the warning already.

- **The text of a QR code and of a signature line is read.** LibreOffice
  keeps the text a QR code encodes in `loext:qrcode office:string-value`
  and a signature line's suggested signer (name, title, e-mail address)
  and instructions to the signer in attributes of `loext:signatureline`,
  both in the frame beside the picture; they were skipped. Each is now a
  `note` of type `attribute` (core's type for text an element keeps in
  an attribute), `Attrs["attribute"]` the attribute's name, after the
  frame's picture, with no display reason as every attribute note, and
  also with `ImagesNone`. Over the corpus with spans and cells on: 1 dev
  file changes, `lo-qrcode-properties.odt` gaining
  "www.libreoffice.org" (and, with `-images none`, losing its
  `part.no_text`); nothing else changes.

- **Text written on a picture is read.** `draw:image` can hold
  paragraphs and lists (LibreOffice writes the text typed on a picture
  there), which were skipped. They are now blocks after the picture's
  `image` block, in the frame's place in the reading order and with the
  frame's display reasons, also with `ImagesNone`, which gives no
  `image` block. Other forms of the same picture in the frame are still
  not read. Over the corpus with spans and cells on (and again with
  `-images none`): 1 dev file changes, `lo-MixedTest2.odg` gaining
  "ABC" and "SVG With Text" after its SVG picture; 1 held-out file
  gains 12 paragraphs; nothing else changes.

- **A table in a frame whose first row takes its template's header
  styles has one header row.** Impress writes
  `table:use-first-row-styles="true"` where PowerPoint writes
  `a:tblPr firstRow="1"`, which go-fast-ooxml makes one header row. A
  table directly in a frame (slides, drawings' pages, frames in text
  documents) that declares no `table:table-header-rows` now has its
  first row as `HeaderRows: 1` when it says so; a table of one row has
  none, as before (a table's header rows are fewer than its rows). A
  table in a text document's body or in a text box keeps the rule that
  only `table:table-header-rows` declares header rows. Over the corpus
  with spans and cells on: 2 dev files (of 192 OpenDocument files)
  change, 3 tables gaining a header row and nothing else; no held-out
  file (of 68) and no file of the repository's testdata changes.

- **A table directly in a frame is read.** Impress and Draw write a
  table as `table:table` in a `draw:frame`, which the frame reader
  skipped: the table was lost with nothing said, and a slide holding only
  a table had `part.no_text`. It is now a `table` block at the frame's
  place, read as any other table, named by its own `table:name` or else
  the frame's `draw:name`, hidden when the frame is not displayed (its
  own `draw:display` or its layer's), as go-fast-ooxml gives a table on a
  PowerPoint slide. The picture of the table LibreOffice keeps beside it
  (`TablePreviewN.svm`), given until now as an `image` block, is not
  given: it is a drawing of the table. The same path serves slides,
  drawings' pages and frames in text documents.
- Over the corpus with spans and cells on, against v0.4.6: 4 dev files
  (of 192 OpenDocument files) change, and only so: 5 tables recovered,
  7 table pictures no longer given (two of them of tables with no
  text); no held-out file (of 68) and no file of the repository's
  testdata changes.
- **`input.external_reference` is a warning,** as every other go-fast
  library raises it (go-fast-html raises it at warning for the same
  event, a `<meta http-equiv="refresh">` to another address). It was
  info here, both for links out of the document (linked pictures,
  linked sections, plug-ins and floating frames, linked objects) and for
  the metadata's instruction to reload the document from an address
  (`meta:auto-reload`). Only the severity changes: in 4 dev
  files of the corpus (of 192), and no held-out file (of 68).

## v0.4.6

On go-fast-core v0.1.31, as v0.4.5.

- **Comments on a slide or a drawing's page are read.** They were left
  out: LibreOffice writes them as `officeooo:annotation`, which the
  slide reader skipped. Each is a `note` of type `comment` with its
  author and date, after the page's content and its speaker notes: it is
  placed at a point of the page, on no shape (core's rule 9). No corpus
  file has one (10,313 dev and 3,414 held-out files give the same output).

## v0.4.5

Pins go-fast-core v0.1.31 (after v0.1.30).

- **Endnotes follow the block they stand in,** as footnotes do (core's
  rule 9): a paragraph, a heading or a list item, or the table for one in
  a table cell. They were all given at the end of the body. Notes in one
  block follow it in the order they stand there.
- **Core v0.1.31** keeps the text handed to `Append` off the heap; the
  output does not change.
- Over the corpus with spans on, against v0.4.4: one dev file (of
  10,313) changes, in the order of its blocks only (an endnote now
  follows its list item); no held-out file (of 3,414) changes.

## v0.4.4

Pins go-fast-core v0.1.30 (after v0.1.29).

- **A table in a note, comment or cell is written by core's
  `Lines.AddTable`,** in place of this library's `tableLine`: the same
  rows on lines, cells by tabs, and spans for collapsed rows and columns
  with their line breaks and tabs. What changes, core's rule for a table
  written as lines, the plain text renderer's: a line feed or tab inside
  a cell is a space, so that a row is one line (a cell of two paragraphs
  was two lines), and the table's text is not trimmed of its own, the
  block's ends are.
- Over the corpus with spans on, against v0.4.3: no dev file (of 10,313)
  and no held-out file (of 3,414) changes; none has a table in a note or
  cell with a line feed in a cell or white space at its ends.

## v0.4.3

Pins go-fast-core v0.1.29 (after v0.1.28).

- **v0.1.28 took time in the square of a run's length** when cleaning
  removed a character from it (a control character such as the U+0080
  of `&#128;`): one at the end of a long paragraph could take seconds.
  v0.1.29 reads such a run in one pass. The output is the same as
  v0.4.2's for every corpus file (10,313 dev, 3,414 held-out, spans on).
  Release on this, not on v0.4.2.

## v0.4.2

Pins go-fast-core v0.1.28 (after v0.1.26).

- **The paragraphs of a note, comment or cell are joined by core's
  `blocktext.Lines`,** in place of this library's own joining. What it
  did stays (a paragraph hidden whole goes with the line break that sets
  it apart), and two things change:
  - **A table there with a collapsed row or column** no longer hides the
    whole table: each display region is a span of its own, a collapsed
    row with its line break, a collapsed column with its tab, so that
    taking them out gives the rest of the table. Before, every reason of
    the table went on the whole of its text.
  - **The line break a hidden first paragraph takes** is part of its
    span, where it was a span beside it.
- **A line break inside hidden text is hidden, and keeps the white space
  shown before it.** `text:line-break` was written with no span, as
  shown, since only text opened a span with its run's reasons; it is now
  in a span with them, and core v0.1.28 keeps the space before it:
  "four " and a hidden line break give "four \nfive." with the line feed
  hidden, which shows "four five.".
- **The README** states the rule for hidden spans, says that XML,
  cleaning and display reasons are go-fast-core's `xmlscan`, `clean` and
  `hidden` (it still said copies of go-fast-ooxml's), and gives the
  release in its status line.
- Over the corpus with spans on, against v0.4.1: no dev file (of 10,313)
  and no held-out file (of 3,414) changes; none has a collapsed row or
  column in a note or cell, or a hidden line break after a space.

## v0.4.1

Pins go-fast-core v0.1.26 (after v0.1.23).

- **A hidden passage's span gives the text the file shows** (core
  v0.1.26). The span covers the white space the document loses with the
  passage: in "Visible <hidden>secret</hidden> end." it is "secret ", as
  the two spaces around it are one once it is not shown; a passage at the
  end of a paragraph covers the space before it. Taking the spans out of
  the text gives the text shown, where core's `DisplayedText` used to
  keep one space where two were left.
- **A hidden paragraph in a note, comment or table cell goes with its
  line break.** The paragraphs of a note are joined one a line; a
  paragraph hidden whole now has the line break before it in its span
  (the one after it, when it is the first), so a footnote "Seen", hidden
  "all unseen", "seen again" shows "Seen\nseen again", not with an empty
  line between.
- **Styles and links cover no white space at their ends, no-break spaces
  included** (core v0.1.26).
- **Core v0.1.24 and v0.1.25** (`Cut`, `AppendClean`, `Pos`, a span
  opened before a tab kept as written, `hidden.Settle` taking spans in
  any order) change nothing here.
- Over the corpus with spans on, against v0.4.0: no dev file (of 10,313)
  and no held-out file (of 3,414) changes. Speed over the 192 dev files,
  CPU of the command: the same (0.53 to 0.55 s against 0.55 s).

## v0.4.0

Pins go-fast-core v0.1.23 (after v0.1.13).

- **The text of a paragraph is built by core's `blocktext`,** in place of
  this library's own buffer: white space collapsed as OpenDocument asks
  (`text:s` and `text:tab` kept as written), the spans of runs kept and
  joined by the builder, the text cleaned and display reasons placed.
  `whole`, the label put into the text of furniture, and the shift of
  spans when notes and cells are flattened use core's `SetDisplayWhole`,
  `MarkerInText` and `AppendSpansShifted`.
- **What changes in the output,** the builder's rules, the same in every
  library that uses it. Over the corpus with spans on, against v0.3.2, 3
  of 10,313 dev files change (and 2 of 3,414 held-out files):
  - **A line break (`text:line-break`) drops the white space before it,**
    as a line break does in every library on the builder: a title
    "Medical Providers \nPrimary Roles" is "Medical Providers\nPrimary
    Roles".
  - **A span covers no white space at its ends,** and a span over white
    space only is dropped: a bold "name " is "name".
  - **Runs that say the same, a space apart, are one span:** two bold
    words with a plain space between are one bold span.
- **Speed,** in instructions against v0.3.2, one thread, over the 192
  OpenDocument dev files: -0.3 %; cycles the same.

## v0.3.2

- **Hidden pictures are reported hidden.** A picture is hidden by
  whatever hides what it is anchored in, and two cases were missed:
  - a picture with no alt text was never marked, whatever hid it (a
    hidden paragraph style or span, a hidden paragraph in a text box);
  - no picture in a hidden section, or in a paragraph hidden by a
    hidden-paragraph field, was marked, with alt text or without.

  The drawings anchored in a paragraph (pictures, text boxes) now take
  the reasons of its section and of a hidden-paragraph field. Stored data
  among them (a field code in a text box) takes no reason, as before.
  Found by a survey of the libraries' span and display arithmetic. Over
  the corpus no file changes.

## v0.3.1 (2026-11-27)

- **go-fast-core's shared packages** (core v0.1.13): XML is read with
  its `xmlscan`, strings cleaned with its `clean` and the display of text
  placed with its `hidden`, in place of this library's copies of
  go-fast-ooxml's. The output of the corpus (260 files) is the same but
  for one error message; reading takes 13 % fewer instructions over it,
  as the shared scanner has go-fast-ooxml's speed work (prefix cache,
  attributes by offsets) that this library's copy lacked.
- A file that is markup but not well-formed before its first element is
  still refused as a document of another kind (`ErrUnsupported`), now
  with the message "markup that is not an OpenDocument file".
- `gofastodf -stored=` also accepts `shape_data` and `linked_data`, the
  stored kinds go-fast-ooxml's Visio drawings use (core v0.1.10).

## v0.3.0 (2026-11-26)

- **Drawings are read**: `.odg`, the template `.otg` and the flat `.fodg`
  (`office:drawing`, written by LibreOffice Draw). A drawing holds the
  same `draw:page` elements as a presentation and is read the same way:
  one part of kind `page` per page, named by its `draw:name`; its shapes
  in reading order; the text of its master page on each page that shows
  it, as `header` or `footer` by the half of the page it stands in (29.7
  cm when the page layout gives no height); a shape on a layer with
  `draw:display="none"` `hidden`. `Formats()` adds `odg` and `fodg`; a
  drawing whose media type is not a standard one (one old producer wrote
  `application/vnd.oasis.opendocument.drawing`) is known by its body. The
  command walks `.odg`, `.otg` and `.fodg` in directories and reads
  embedded drawings. See the README's "How a drawing maps".
- **Reading order on slides and pages**: a line, connector or measure,
  which has no `svg:x`/`svg:y`, stands at its start point
  (`svg:x1`/`svg:y1`), and a group with no position of its own (as
  LibreOffice writes groups) where the first shape in it with a position
  stands; both used to take the place of the item before them. No
  presentation in the public corpus changes (126 dev and 48 held-out
  ODF files, byte-identical).
- A drawing held whole in a flat file's `draw:object` is said with
  `input.unread_content`, as a text document, spreadsheet or
  presentation held there already was; it was left out without a word.
- `FuzzDrawing` fuzzes the content of a drawing; CI runs it.
- **A document type declaration that declares nothing is skipped**, not
  refused. Files written around 2005 open `META-INF/manifest.xml` and
  embedded formulas with one (`<!DOCTYPE manifest:manifest PUBLIC "..."
  "Manifest.dtd">`); the manifest was said `input.stream_damaged` and the
  formula left unread (`input.unread_content`). A declaration with an
  internal subset, the only place entities can be declared, is still
  refused, as is one after the root element begins or a second one; an
  external DTD is never fetched. In the public ODF corpus, in JSON with
  and without cells, spans and images: 3 of 192 dev files (1 `.odt`, 2
  `.odg`) lose the false warning and nothing else changes; 1 of 68
  held-out files, an `.odt`, gains its formula; the rest are
  byte-identical.

## v0.2.2 (2026-11-24)

- **A zip archive cut short is recovered by go-fast-core's `ziprecover`**
  (go-fast-core v0.1.6, was v0.1.5), which is the recovery this library
  had copied from go-fast-ooxml, now shared by every go-fast library. The
  copy (`internal/odpkg/recover.go`) is gone, and `input.repaired` is
  worded by core, with the same text. JSON, text and errors are
  byte-identical on 3,783 ODF files, whole and cut at four places. Core's
  version also recovers two cases this copy did not: a file cut just after
  a zip stored in it, and stored members whose sizes follow their data.

## v0.2.1 (2026-11-24)

The tag v0.2.1 was made after the change to go-fast-core's `inflate`
was merged, so v0.2.1 includes it; its tree lists it under
"Unreleased".

- **go-fast-core v0.1.5** (was v0.1.2): `Document.Text` and `Markdown`
  allocate their result once (v0.1.4), and package `inflate` (v0.1.5).
  The output is unchanged.

### Faster

- **Zip members are decompressed with go-fast-core's `inflate`**
  (go-fast-core v0.1.5), about twice as fast as
  `compress/flate`, and so are the members of an encrypted package. On
  2,457 ODT files one worker takes 1.73–1.78 s instead of 2.03–2.07 s,
  and 24 workers 0.25–0.26 s instead of 0.28–0.29 s; ODS 5.0 s instead of
  5.2–5.4 s, ODP 0.22 s instead of 0.26 s (one worker). The peak with 24
  workers is 10–25% higher (ODT 162–186 MB instead of 151–172). JSON and
  text are byte-identical on 3,783 files. A damaged member keeps up to
  32 KiB more of its text before the error.

- **An absent number attribute costs nothing.** A number read from an
  attribute that is not there (a run of spaces with no count, a list
  level with no start value) made an error value each time. On 2,457 ODT
  files, 591 MB allocated becomes 558 MB; ODS 2,578 to 2,540 MB, ODP 66
  to 62 MB. JSON and text are byte-identical on 3,783 files.

- **A document's styles are reused for the next.** The style set's
  maps, emptied, keep their room; its styles and list styles come from
  slabs kept with it; the chain of a style's parents is walked without a
  map. On 2,457 ODT files, 981 MB allocated becomes 637 MB, and 24
  workers take 0.28–0.30 s instead of 0.34–0.36 s, for a peak of 140–172
  MB instead of 117–132. One worker: 2.05–2.15 s instead of 2.18–2.24 s.
  ODS allocates 2% less and ODP 15% less. JSON and text are
  byte-identical on 3,783 ODT, ODS and ODP files.

- **Spreadsheets allocate a quarter of what they did.** On 1,265 ODS
  files from Common Crawl (90 MB), reading every file allocates 3.1 GB
  instead of 11.3 GB, one worker takes 4.8 s instead of 7.6 s, and 24
  workers 0.81 s instead of 1.76 s (the garbage collector held the
  workers back). A row's cells and a cell's blocks are read into buffers
  kept for the next, paragraphs reuse theirs, a cell of one plain
  paragraph keeps its text as it is, an absent repetition attribute no
  longer makes an error value, and the column runs of a band are merged
  as they are read. ODT allocates 10% less. The JSON and text are
  byte-identical on 3,783 ODT, ODS and ODP files, with default options
  and with cells and spans asked for.
- **XML windows are reused across documents.** A stream's scanner gives
  its window (4 to 64 KiB) back when the stream is read, for the next
  stream of this document or another, instead of each stream allocating
  one. ODT allocates 22% less (1,260 to 981 MB on 2,457 files); 24
  workers on ODT take 0.33 s instead of 0.37 s. A scanner reset for a new
  stream no longer shows the last stream's token until it reads one.
  Output byte-identical on the 3,783 files.

## v0.2.0 (2026-11-23)

- **Shared warning codes** (go-fast-core v0.1.2), as every go-fast
  library raises them: `odf.unread_content` is `input.unread_content`,
  `odf.part_damaged` is `input.stream_damaged`, `odf.region_split` is
  `table.region_split`, `odf.formula_no_value` is
  `table.formula_no_value`, and `odf.control_characters_removed` is
  `text.control_characters_removed`. The JSON code strings change; the Go
  names are deprecated and have the new values. The control-character
  messages say what their number counts.
- **`input.decrypted`** (info) on a decrypted package, beside
  `Metadata.Encrypted`, naming the cipher and key derivation ("AES-256-CBC
  with a key by PBKDF2 at 100000 iterations").
- Requires go-fast-core v0.1.2.

## v0.1.3 (2026-11-22)

- The bound on names and labels that reach the output (slide names from
  titles, sheet and table names, embedded documents' names, authors,
  field names, anchors, axis titles, ...) is raised from 512 bytes to
  4 KiB: 512 bytes held only some 170 characters of a script of three
  bytes, and ordinary titles reached it. Past 4 KiB a name is cut where
  a character starts (it was cut mid-character, the pieces written as
  U+FFFD) and `limit.exceeded` is raised as before; addresses and cell
  values cut at their own bounds are cut the same way.
- Spaces past 65,536 asked for by one `text:s` are `limit.exceeded`,
  once per part with the count; they were left out silently.

## v0.1.2 (2026-11-22)

Every fixed bound that cuts what would appear in the output is now
`limit.exceeded`, severity error, once per bound per part with a count,
as the series' rule ("Bounded input") asks.

- Metadata values cut at 64 KiB, and keywords and user-defined
  properties past 256, are `limit.exceeded` on the document; they were
  `odf.property_truncated`, severity warning, which is no longer raised
  (`WarnPropertyTruncated` is kept, deprecated).
- Names and labels cut at 512 bytes that were cut silently are now
  reported, with the labels reported before, in one warning per part:
  the metadata's language, generator, author names and property names;
  the manifest's media types (on the document); the authors and dates of
  comments and deletions; paragraph anchors; list and heading labels
  from list styles; names of sheets, slides (and slide names taken from
  their titles), tables, charts and chart classes, user fields, form
  controls and their kinds, drop-down fields, named ranges and
  validations; the member names of embedded documents; the IDs of
  pictures missing from the package. A label is counted only where what
  holds it is given. The message now reads "names and labels longer than
  512 bytes were cut there"; "link addresses" now reads "addresses", and
  includes the metadata's template address.
- A picture held in a flat file in more than 64 MiB of base64 is
  `limit.exceeded` on its part; it was `odf.unread_content`, which still
  covers content of kinds this version does not read.

## v0.1.1 (2026-11-22)

- Built on go-fast-core v0.1.1: a part or document keeps at most 1,000
  warnings, and the rest are counted in one `warnings.omitted` warning.
- The OpenOffice.org 1 formats other than sxw (sxc, sxi, sxd, sxm, sxg
  and the templates stw, stc, sti, std) give `ErrUnsupported`; they were
  reported as an empty odt. A package whose media type is not
  OpenDocument's (or is missing) and whose `content.xml` is read and has
  no OpenDocument body gives `ErrUnsupported`; it was reported as an
  empty odt. One whose `content.xml` cannot be read as far as a body
  (damaged, cut short, not XML) is still read as a damaged text
  document, with its warning.
- Fixed bounds that left content out without saying so now raise
  `limit.exceeded` (severity error), once per bound on the part
  concerned, with how much was left out: table cells past column 16,384
  of a text document's table and repetitions of its rows past 2^20;
  cells past column 65,536 and rows past row 2^24 of a sheet; formula
  text and StarMath source past 64 KiB; embedded documents past 4,096
  (neither extracted nor listed); a chart's table past 16,384 rows or
  1,024 columns, or a chart cell past 64 KiB; form controls past 16,384;
  a list box's options and a drop-down field's values past 4,096;
  content validations past 16,384 (on the document); note citations,
  list and heading numbers and axis titles past 512 bytes; link
  addresses past 8 KiB; lists that continue one whose identifier or
  style name was not remembered (past 16,384 of each). What a bound
  leaves out of a master page's own content is said on each slide that
  shows it, merged with the slide's own warning for that bound; an
  embedded document or picture it leaves out is said once, on the
  document. Repeated cells are counted for every copy given.
- A sheet's rows are counted up to the sheet's bound (2^24), not 2^20:
  a row repeated more than 2^20 times no longer moves the rows after it
  to wrong addresses.
- A cell's stored value given as its text, and its formula under
  `Options.Cells`, are kept up to 64 KiB (with `limit.exceeded` past it);
  they were cut at 512 bytes.
- A StarMath source over 64 KiB is kept up to 64 KiB; it was dropped,
  and with it the formula block when the MathML gave no text. A StarMath
  source longer than the scanner's buffer was not recognised as one.
- A chart cell over 64 KiB is cut there; it was cut to 512 bytes.
- A picture held in a flat file, or the data of one in a package, that
  `MaxDecodedBytes` cannot hold raises `limit.exceeded`; the picture's
  block was given empty without a warning.
- More styles than are read (65,536) and more manifest entries than are
  read (131,072) are `limit.exceeded`, severity error, on the document;
  they were `odf.part_damaged`, severity warning.
- Of the slides left without their master page's text past the bound on
  repeated blocks, each still says so; the first now gives the number of
  slides.
- Argon2id key derivation looks at the context every 1,024 blocks, not
  once per segment, so that cancellation is prompt.

## v0.1.0 (2026-11-21)

The first release. Built on go-fast-core v0.1.0, schema 0.2.

- Reads OpenDocument text documents (odt, ott, odm, otm, oth),
  spreadsheets (ods, ots) and presentations (odp, otp), and the flat XML
  forms fodt, fods and fodp. The format is decided from the file, never
  from its name. Drawings, charts, formulas, images and databases as
  documents in their own right, and sxw, give `ErrUnsupported`.
- Decrypts encrypted packages with `Options.Password`: AES-CBC with
  PBKDF2 (ODF 1.2, 1.3), ODF 1.4's encrypted package (AES-GCM with
  Argon2id), and Blowfish CFB (ODF 1.0, 1.1). The key-derivation work a
  manifest may ask for is capped.
- Parts: a text document is one `body` part; a spreadsheet one `sheet`
  part per sheet, its used regions as tables; a presentation one `slide`
  part per slide, with master-page text and speaker notes. Values the
  file keeps and never shows go to a last `stored` part. Embedded
  formulas and charts become blocks, form controls paragraphs, and other
  embedded documents are handed to `Options.Child`.
- `Display` records only what the file declares: `hidden` and `no_ink`.
- The command `gofastodf` prints JSON, Markdown or text. Flags:
  `-format`, `-parts`, `-images`, `-password`, `-spans`, `-cells`,
  `-furniture`, `-stored[=kinds]`, `-part-markers`, `-children`,
  `-exclude-display[=reasons]`, `-max-cells`, `-max-decoded-bytes`,
  `-max-text-bytes`, `-o`, `-quiet`, `-version`.

## Before v0.1.0

Development history, newest first. Nothing was released before v0.1.0.

### Core v0.1.0

- go-fast-core pinned at its v0.1.0 tag. Nothing changes here: since
  `4499357` core changed documentation, and `TextBudget.Take` now takes a
  negative amount as 0, which this library never passes.

### Core 4499357: closed value sets, shared render flags

- go-fast-core pinned at `4499357`: stored kinds, note types and roles
  are closed sets that `Validate` checks; this library writes only core's
  values and passes.
- Command: the render flags are core's `AddRenderFlags`; their names,
  values and errors are unchanged, and `-stored`'s help text gives core's
  examples.

### Core d4cd8e2

- go-fast-core pinned at `d4cd8e2`: `Validate` now rejects an inferred
  `thematic_break`; this library emits only declared ones and passes.

### Changed: no inferred thematic break

- A `thematic_break` is emitted only where the file declares one: an
  empty paragraph of the body in LibreOffice's "Horizontal Line" style
  (or one inheriting from it), now with `Origin` `native` (was
  `inferred`).
- Removed: an empty paragraph with only a bottom border no longer
  becomes a break; it is a border and gives no block. The adjacency
  check that took a break back when the next paragraph shared its
  border, and the paragraph-border reading only it used, are gone.
- The "Horizontal Line" break is now read wherever paragraphs are read,
  not only in the body: list items, frames and text boxes, shapes,
  presentation and drawing text, headers and footers (the break goes
  with the header's or footer's blocks), footnotes and endnotes (the
  break follows the note block, whose text cannot hold it). Not in table
  cells, whose paragraphs become the cell's text, nor in comments, speaker
  notes or tracked deletions, which are not the document's text: there
  the empty paragraph is left out as before.
  Headings in that style are not breaks.

### Changed: stored kinds

- Pins go-fast-core `ebecf3c` (`RenderOptions.StoredKinds`,
  `StoredKindNames`, and the `Validate` rule that every `type=field` note
  carries `stored=field_code`).
- Conditional-text field notes (condition and both values) carry
  `stored=field_code`: Markdown and text show the field's current value
  and leave the condition out unless stored data is asked for.
- Command: `-stored[=kinds]`, as `COMMAND_FLAGS.md`: alone, `=true` or
  `=all` for every kind, `=false` or `=` for none, `=k1,k2` (or `+`) for
  those kinds; an unknown kind is an error listing the kinds, exit 2.

### Added: sheets and slides

- `odf.formula_no_value` (info): a sheet's cells that hold a formula and
  no stored result (no `office:*value` attribute, no text) are counted,
  one warning per sheet, worded as go-fast-ooxml's
  `ooxml.formula_no_value`. The formulas stay in `Table.Cells`.
- ods header rows: `table:table-header-rows` (print titles) give a
  region's `HeaderRows` when they are its first rows; a region exactly
  equal to a declared `table:database-range` with a header (the default)
  gets `HeaderRows: 1` and `Origin` `native` (was `inferred`).
- odp master-page text: shapes of a used `style:master-page` that are not
  placeholders are given on every slide that uses the master and shows
  its objects (`presentation:background-objects-visible`, followed
  through the drawing-page style's parents), before the notes, as
  `header` (upper half) or `footer` (lower half), as go-fast-ooxml does.
  A hidden slide's copy is hidden with it. The copies are bounded at
  2^20 blocks over a presentation, each charged to the text budget; a
  slide past the bound gets `limit.exceeded`.

### Changed: decryption limits

- Argon2id is capped at 256 MiB of memory per key (was 1 GiB), memory
  times passes at 1 GiB per key (was 4 GiB) and 2 GiB per package (was
  8 GiB). LibreOffice's 64 MiB, 3 passes, 4 lanes is well within.
- An encrypted member that the archive also compresses is inflated no
  further than the size of the package; past it, `ErrMalformed`, before
  any decryption. Stored encrypted members, which writers produce, are
  read as before.
- ODF 1.4's inner package is capped at `Options.Limits.MaxInputBytes`
  (core's default when unset), counted as it is inflated; past it,
  `ErrLimitExceeded`. Its members share the outer package's
  key-derivation caps instead of having their own.

### Added: decryption

- Packages encrypted with AES-CBC and PBKDF2 (SHA-1 or SHA-256 start
  key; `SHA1/1K` or `sha256-1k` checksum) are decrypted with
  `Options.Password`; a password that does not match gives
  `ErrWrongPassword`, none still `ErrPasswordRequired`.
- ODF 1.4's `encrypted-package` (AES-GCM, Argon2id) is decrypted and read
  as the package it holds. `internal/argon2` implements Argon2id and
  BLAKE2b from RFC 9106 and RFC 7693, tested on their vectors.
- Caps on the key-derivation work a manifest may ask for (PBKDF2
  iterations; Argon2 memory, passes, lanes): over one gives
  `ErrLimitExceeded`. Decrypted members are inflated within the decode
  budget.
- `Metadata.Encrypted` is set on every decrypted document.
- `testdata/encrypted`: LibreOffice 26.8 files, password `go-fast`.
- Blowfish CFB (ODF 1.0, 1.1) is decrypted: `internal/blowfish`, its
  tables computed from pi with `math/big`, tested on Schneier's vectors.

### Added: embedded documents in the command

- Pins go-fast-core `787b056` (`RenderOptions.Children`).
- `cmd/gofastodf` sets `Options.Child`: embedded objects and documents of
  the OpenDocument media types this library reads are extracted with it,
  bounded by core's depth limit; anything else is `ErrUnsupported` and
  listed unread.
- Flag `-children` (default true): in Markdown and text, embedded
  documents follow, each after a line naming it; `-children=false` leaves
  them out.

### Changed: declared, not judged

- Pins go-fast-core `05bbddb`, schema 0.2. Blocks, spans, table regions
  and parts carry `Display` with only what the file declares: `hidden`
  (`text:display="none"` in styles and fields, hidden sections,
  paragraphs and conditional text the file records as hidden, collapsed
  and filtered rows and columns, sheets with `table:display="false"`,
  hidden slides, frames, shapes and layers with `draw:display="none"`,
  headers and footers switched off) and `no_ink` (`loext:opacity` 0 on a
  definite colour).
- Everything is extracted; characters are kept as written, zero-width and
  bidirectional controls and tag characters included.
- A form control placed by a `draw:control` declared `draw:display="none"`
  (or on a layer so declared) gives `hidden` paragraphs; `form:hidden` and
  unplaced controls stay in the stored part as `form_field`, password
  fields keep their value, all with no reason.
- Filtered rows and LibreOffice's cached copies of linked sheets are now
  reported `hidden`.
- Command: `-exclude-hidden` became `-exclude-display[=reasons]`
  (`hidden`, `no_ink`, `all`; `unknown` is an error); `-stored` added;
  the render flags and their help text follow the series' shared table.
  `text.hidden` is no longer echoed to standard error.

### Removed

- The checks that judged visibility, kept only as history here: the
  low-contrast check with all background resolution, the tiny-text check
  with font-size and text-scale resolution, the `transparent` and
  `invisible_chars` flags, core's outlier rule as applied here, the
  `text.hidden` and `text.unshown_outlier` warnings, `HiddenChecked`, the
  link-cache-sheet exemption, and the reading of a "literally true"
  condition as hidden.
- `after_end` does not apply to OpenDocument and is not produced.

### Added: earlier phases

- Phase 1: package reading with zip limits, recovery, mimetype and
  manifest; encrypted packages detected (`ErrPasswordRequired`,
  `ErrUnsupported`); metadata; text documents (headings, lists, tables
  with merges, sections, frames, images, notes, comments, tracked
  deletions, fields, headers and footers); the stored part for user
  fields; limits, warnings, fuzz targets.
- Phase 2: spreadsheets (sheets as parts, used regions, merges, repeats
  bounded, cell formulas, types and values, validations, annotations,
  named and database ranges), presentations (slides, speaker notes,
  footers), flat XML files, and the command `gofastodf` printing JSON,
  Markdown or text.
- Run 3: thematic breaks; embedded formulas (MathML to plain text, the
  StarMath source kept), charts as tables, other objects and OLE handed
  to `ExtractChild`; form controls and their values.
- Runs 4 and 5: bounds on paragraphs inside paragraphs, overlapping
  merges and sheet cells; a corpus test and benchmarks. The visibility
  checks added then were removed by the change above.
