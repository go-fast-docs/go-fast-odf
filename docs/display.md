# What the file declares

Everything is extracted. `Display` (go-fast-core schema 0.2) on a block, span, table region or part records only what the file itself states about display; a block with no `Display` says nothing about whether a reader can see it. Following the file's own style inheritance to find a property counts as reading it.

`hidden` is set for:

- `text:display="none"` on a text, paragraph or table-cell style, directly or inherited through `style:parent-style-name`; a table cell's style is its own `table:style-name`, else its row's or its column's `table:default-cell-style-name`, in a sheet, a text document's table and a slide's table alike
- `text:display="none"` on a field
- a section with `text:display="none"`
- `text:hidden-paragraph`, `text:hidden-text` and sections with `text:display="condition"` that the file records as hidden (`text:is-hidden="true"`)
- table rows and columns with `table:visibility` `collapse` or `filter`
- a sheet's cell with a stored value that is not zero and whose displayed text the file states as nothing (an empty `text:p`: a value its format shows as nothing); see "How a spreadsheet maps"
- a sheet whose table style has `table:display="false"`, LibreOffice's cached copies of linked sheets included
- a slide whose drawing-page style has `presentation:visibility="hidden"`
- a frame or shape with `draw:display="none"`, or on a layer with `draw:display="none"`; this includes a form control placed by a `draw:control` with `draw:display="none"` or on such a layer, whose paragraph (and choices note) is `hidden`
- a header or footer switched off with `style:display="false"`
- what a slide's master page puts on it where the slide's drawing-page style switches it off: its own shapes (`presentation:background-objects-visible="false"`), its footer, date, page number or header (`presentation:display-footer="false"` and the others); the same for a notes page's and the handout master's header and footer

`no_ink` is set for:

- `loext:opacity` of 0 on a definite `fo:color` (LibreOffice writes `loext:opacity="0%"` beside the automatic font colour in its default styles; there it describes no colour and is not read as no ink)

Not reported: a condition that would have to be evaluated (`text:display="condition"` without `text:is-hidden`; conditions are never evaluated), and `draw:display="printer"`.

**Where a passage is hidden,** its span covers the white space the document loses with it, so that taking the span out of the text gives the text shown: in "Visible <hidden>secret</hidden> end." the span is "secret ", as the two spaces around it are one once it is not shown (go-fast-core v0.1.26). In a note, comment or cell, whose paragraphs are joined one a line (by go-fast-core's `blocktext.Lines`), a paragraph hidden whole goes with the line break that sets it apart; a table there is lines of tab-separated cells (go-fast-core's `Lines.AddTable`; a line feed or tab inside a cell is a space), and a collapsed row goes with its line break, a collapsed column with its tab.

Colour, size, position and overlap are not judged: text colour is not compared with any background, font sizes and text scale are not read for display, and shapes over text are not looked at. Characters are kept as written, zero-width and bidirectional controls and tag characters included. Data OpenDocument files keep and never show (metadata, user field declarations, named ranges and expressions, database ranges, conditional-text conditions and their other value, formula strings, comments, tracked deletions, form values) is extracted as data with no reason; the `stored` part, and blocks marked `stored` elsewhere (conditional-text field codes), are left out by renderers unless `RenderOptions.Stored`, or `RenderOptions.StoredKinds` names their kind.
