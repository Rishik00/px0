# Selection Toolbar & Context Actions

Select code to show Copy Ref and Copy with Context in the footer. Right-click a selection to access those actions and Find Usages. In a PR review, Add Review Comment is also available.

## Actions

| Action | Shortcut | Result |
| --- | --- | --- |
| Copy Ref | `Alt+C` | Copies `path/to/file.go:42` or `path/to/file.go:42-68` |
| Copy with Context | `Alt+A` | Copies the file path, selected line range, and selected code in a language-tagged Markdown fence |
| Find Usages | `Alt+U` | Opens references to the selected symbol |
| Add Review Comment | `Alt+R` | Opens a draft comment in a PR review session |

## Diff Selections

Selections work in source, split diffs, and unified diffs. Diff selections collect code without line-number or change-marker gutters, and avoid duplicating context shown on both sides of a split. Comments on deleted lines retain the original-side line number.

`Ctrl+A` selects the full file, including lines outside the virtualized viewport. `Ctrl+C` copies that whole-file selection.
