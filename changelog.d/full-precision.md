- **A spreadsheet's numbers have every digit the file stores.** A cell
  was written with the text the file states for it, which is rounded: 841
  for a value of 840.582, with nothing in the output to say so unless
  `Options.Cells` was set. It is now `840.582`, and `29.536178%` in a cell
  that shows 29.54%, in the form of the text the file states, decimal
  comma included. A chart's data follows the same rule. Dates are
  unchanged. `Options.Rounded`, and `-rounded` in the command, give the
  numbers as before, as the cells show them.
