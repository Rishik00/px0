# Operational Guidelines for AI Agents

This document defines critical instructions, architectural principles, and documentation maintenance workflows for AI coding agents working on px0.

## 1. Core Architectural Tenets

1. Read-Only Code Viewer: px0 navigates, searches, and reviews code. It has no endpoint that accepts source file content for saving. File changes are made with external tools.
1. Zero Runtime and Single Binary Footprint: Any change must compile into a single static binary (`go:embed` for web assets). Do not introduce runtime dependencies (no Node.js/npm runtime requirement, no external database, no CGO dependencies).
1. Stateless in the Workspace: keep indexes and caches in memory, and user preferences under the user's configuration directory. The Git panel performs explicit Stage/Commit/Push/Pull actions; Pull is fast-forward-only. PR drafts stay in memory for the process lifetime.
1. Performance Budgets: Indexing must complete in milliseconds using bounded concurrency (`NumCPU * 4`). File open must remain $O(1)$ relative to file length using windowed chunking (`hlChunk = 1000`) and browser DOM virtualization. Maintain explicit memory reclamation (`debug.FreeOSMemory()` on idle).

## 2. Mandatory Documentation Maintenance Protocol

Whenever modifying, adding, or refactoring code in this repository, you must audit and update the documentation accordingly:

### Documentation Mapping Matrix

| Component Modified                   | Primary Source Files                                             | Docs to Update                                                                                                   |
| ------------------------------------ | ---------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------- |
| System Architecture / Optimizations  | All `.go` files, `web/src/*.js`                                  | [`docs/internals/architecture.md`](../internals/architecture.md)                                                 |
| Indexing / Tree Walk / Gitignore     | `index.go`, `ignore.go`                                          | [`docs/internals/indexing-and-ignore.md`](../internals/indexing-and-ignore.md), [`README.md`](../../README.md)    |
| Fuzzy File Finder                    | `fuzzy.go`                                                       | [`docs/internals/fuzzy-search.md`](../internals/fuzzy-search.md)                                                 |
| Search / Regex / Symbol Outlines     | `search.go`, `symbols.go`                                        | [`docs/internals/workspace-search.md`](../internals/workspace-search.md), [`BENCHMARKS.md`](../../BENCHMARKS.md) |
| Syntax Highlighting & Lexing         | `highlight.go`                                                   | [`docs/internals/syntax-highlighting.md`](../internals/syntax-highlighting.md), [`README.md`](../../README.md)   |
| Language Servers (LSP)               | `lsp.go`, `lspnav.go`, `lspservers.go`, `lspsetup.go`, `calls.go`| [`docs/internals/lsp-and-intelligence.md`](../internals/lsp-and-intelligence.md), [`README.md`](../../README.md)|
| Git Integration & Diffing            | `git.go`                                                         | [`docs/internals/git-integration.md`](../internals/git-integration.md)                                           |
| Git Panel (Stage/Commit/Push/Pull) | `git.go`, `server.go`, `index.go`, `git_watcher.go`, `web/src/gitpanel.js`, `web/src/tree.js` | [`docs/internals/git-integration.md`](../internals/git-integration.md), [`docs/features/git-integration.md`](../features/git-integration.md), [`README.md`](../../README.md) |
| GitHub PR Review                     | `pr.go`, `github.go`, `web/src/pr.js`                            | [`docs/internals/github-pr-review.md`](../internals/github-pr-review.md), [`docs/features/github-pr-review.md`](../features/github-pr-review.md), [`README.md`](../../README.md) |
| Frontend UI / Virtualization         | `web/src/*.js`, `web/index.html`, `web/style.css`                | [`docs/internals/editor-virtualization.md`](../internals/editor-virtualization.md), [`README.md`](../../README.md)|
| Markdown Preview                     | `markdown.go`, `web/src/markdown.js`                             | [`docs/internals/markdown.md`](../internals/markdown.md), [`docs/internals/styling-and-themes.md`](../internals/styling-and-themes.md) |
| Themes / Colour Tokens               | `web/themes/*.css`, `web/style.css`, `web/src/theme.js`          | [`docs/internals/styling-and-themes.md`](../internals/styling-and-themes.md)                                    |
| User-Facing Features / Workflows    | All features, UX, and controls                                   | [`docs/features/README.md`](../features/README.md)                                                               |
| CLI Flags / Configuration            | `main.go`, `settings.go`                                         | [`docs/features/settings-and-configuration.md`](../features/settings-and-configuration.md), [`README.md`](../../README.md)|
| Performance Metrics / Scripts        | `benchmark.sh`                                                   | [`BENCHMARKS.md`](../../BENCHMARKS.md)                                                                           |
| Release Workflow                     | `Makefile`, `build.sh`, `scripts/build-web.js`                   | [`PUBLISHING.md`](../../PUBLISHING.md)                                                                           |

## 3. Checklist for Agents Prior to Submitting Work

- Verification: Ran `go test ./...` and confirmed all unit/regression tests pass (`ok px0`).
- Build Integrity: Verified successful build with `go build -o px0 .`.
- Architecture Sync: Any new optimization, algorithmic adjustment, or structural change is documented in the corresponding [`docs/internals/`](../internals/README.md) write-up.
- Flag & Shortcut Sync: Any new keyboard shortcut, UI behavior, or CLI flag is reflected in [`README.md`](../../README.md).
- Benchmark Alignment: If search, highlight, or index performance characteristics change, verify whether [`BENCHMARKS.md`](../../BENCHMARKS.md) requires updated notes or numbers.

## 4. Version Bump & Release Verification Protocol

When committing a version bump (triggered after the user updates the `VERSION` file):
1. **Verify Release Pipeline First**: Before creating the version bump commit, verify that all GitHub release scripts and build workflows are working cleanly without errors:
   - Frontend bundling: Verify `node ./scripts/build-web.js` passes with zero identifier collisions under both Bun and Node fallback.
   - Build & Cross-Compilation: Verify `go test ./...` passes and target builds in `build.sh` / `.github/workflows/release.yml` compile cleanly.
   - Release Configuration: Verify checksums, release workflow definitions, and installer compatibility.
2. **Commit Release Fixes First**: If any release scripts, bundlers, or workflow configurations need updates or fixes, make those changes and commit them in a separate commit first.
3. **Commit Version Bump**: Finally, create the version bump commit staging `VERSION` with the updated version number that the user started with (following the `ape-commit` format).

## 5. Frontend Architecture & Code Map for Agents

To quickly locate and modify UI features, refer to this structured section index of [`web/index.html`](../../web/index.html) and [`web/src/`](../../web/src/):

### HTML Structure

| Section / Element ID         | Description                                                                                                                                                                                                                                                                          |
| ---------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `<nav id="rail">`            | Left activity rail (switch between Explorer, Search, Outline, Theme, Shortcuts).                                                                                                                                                                                                     |
| `<aside id="side">`          | Collapsible sidebar containing panels: `#panel-files` (tree), `#panel-search`, `#panel-outline`. Its `.panel-head` shows the workspace name (`#root-name`), the changed files filter button (`#btn-changed`), and the re-index button (`#btn-reindex`). Its `.side-foot` holds the px0 logo, the version (`#st-ver`), links to GitHub, and the theme button (`#btn-theme`). |
| `<div id="git-panel">` | Resizable Git panel with branch, staged count, commit message, Stage All, Commit, Pull, Push, and recent commits. |
| `<div id="resizer">`         | Draggable splitter between sidebar and main editor viewport.                                                                                                                                                                                                                         |
| `<div id="tabs">` & `#crumbs`| Open file tabs bar and current file path breadcrumb navigation.                                                                                                                                                                                                                      |
| `<div id="editor">`          | Core editor container with `#viewport`, `#sizer`, and virtual rows container `#rows`.                                                                                                                                                                                                |
| `<div id="mdview">`          | Markdown preview over `#viewport` for Markdown tabs, holding `<article id="md" class="md">`. Every ID inside it is prefixed `md-`. The Preview / Source switch (`#md-switch`) and status bar Preview button (`data-action="md-preview"`) show only on Markdown tabs; `body.md-tab` marks that state. |
| `<div id="empty">`           | Welcome / splash screen shown when no files are open.                                                                                                                                                                                                                                |
| `<div id="hovercard">`       | Floating LSP type signature, doc preview, and quick reference buttons.                                                                                                                                                                                                              |
| `<div id="findbar">`         | In-file search overlay (Ctrl+F).                                                                                                                                                                                                                                                     |
| `<div id="sel-menu">`        | Right-click menu on a selection, offering Copy Ref, Copy with Context, and Find Usages.                                                                                                                                                                                |
| `<div id="toast">`           | Floating bottom notification toast confirming actions.                                                                                                                                                                                                                               |
| `<div id="metrics-menu">`    | Process metrics modal opened from CPU/RAM in the status bar.                                                                                                                                                                                                                          |
| `<footer id="status">`       | Bottom status bar: language, lines, size, cursor pos, and LSP status. While code is selected, `#footer-sel` (Copy Ref, Copy with Context) replaces the left-side buttons and selection stats appear on the right. Never wraps: `fitStatus()` in `status.js` adds cumulative `fit-1`..`fit-6` classes to hide detail as width runs out. |
| `<div id="overlay">`         | Modal overlay hosting Quick Open and Command Palette (`#palette`).                                                                                                                                                                                                                   |
| `<div id="helpsheet">`       | Keyboard shortcuts cheat-sheet modal overlay.                                                                                                                                                                                                                                        |

### Frontend Modules (`web/src/`)

The frontend is modularized into clean ES modules under `web/src/` (bundled into `web/app.js` during build and release pipelines via `scripts/build-web.js`):

| Module                 | Primary Responsibilities & Key Exports                                                                                                                                                       |
| ---------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `web/src/state.js`     | Core state object `S`, `doc_()`, `api()`, `apiPost()`, `esc()`, `$`, `$$`, constants (`LH`, `CHUNK`, `OVERSCAN`, `MOD`, `isMac`). Per-OS shortcut labels: `keyLabel()`, `keyCaps()`, `withKeys()`, `applyKeyLabels()`. |
| `web/src/ui.js`        | DOM references (`vp`, `sizer`, `rowsEl`, `editor`, `toastEl`), `showToast()`, `copyToClipboard()`.                                                                                         |
| `web/src/renderer.js`  | `measure()`, `layout()`, `render()`, `paint()`, `toggleWordWrap()`, `toggleLineNumbers()`, on-demand chunk fetching.                                                                        |
| `web/src/tabs.js`      | `openFile()`, `closeTab()`, `switchTab()`, `drawTabs()`, `drawCrumbs()`, `showImage()`, `reloadOpenTabs()` (in-place tab refresh on reindex), `reopenClosedTab()` (Alt+Shift+T).          |
| `web/src/history.js`   | `pushHistory()`, `go()`: jump history back/forward (Alt+Left, Alt+Right).                                                                                                                   |
| `web/src/status.js`    | `updateStatus()`, `initMetrics()`, `updateMetricsDisplay()`, `setStatusNote()`, `fmtBytes()`, `setLspState()`, `drawLspStatus()`.                                                          |
| `web/src/cursor.js`    | `wordAtPoint()`, `moveCursor()`, click / double-click selection, occurrence highlight.                                                                                                       |
| `web/src/hover.js`     | `onMove()`, `hoverAt()`, `showHover()`, `hideHover()`, token link modifier handling.                                                                                                        |
| `web/src/selbar.js`    | Status bar selection mode: `updateSelectionBar()`, `hideSelectionBar()`, `runSelectionAction()`. Whole-file selection: `selectAll()`, `clearSelectAll()`, `copySelectAll()`. Diff-view selections, on either side of a split and including deleted lines, resolve to working-tree line numbers via `diffSelection()`. Right-click menu: `closeSelMenu()`. `setReviewHandler()` and the exported `SEL_MENU_ITEMS` are `pr.js`'s one-way hooks for the review-comment action (`Alt+R`), without importing PR implementation details. |
| `web/src/lsp.js`       | `gotoDefinition()`, `findReferences()`, `warmLSP()`, `lspCall()`, hit formatting.                                                                                                            |
| `web/src/tree.js`      | `drawTree()`, `fileKind()`, `revealDir()`, `revealFile()`, explorer tree click handlers, and the per-file stage tick (`.stage-tick`, optimistic toggle reconciled by the next git-status SSE tick).                                                                                                    |
| `web/src/search.js`    | `runSearch()`, `renderResults()`, `displayPath()`, workspace search panel.                                                                                                                   |
| `web/src/outline.js`   | `loadOutline()`, `upgradeOutline()`, `drawOutline()`, symbol kind badges.                                                                                                                    |
| `web/src/panels.js`    | `showPanel()`, sidebar switching, reindex trigger, draggable sidebar resizer.                                                                                                               |
| `web/src/inspector.js` | `showRightInspector()`, `setRightInspectorTab()`, `inspectReferences()`, right resizer.                                                                                                       |
| `web/src/calls.js`     | `showCalls()`, `initCalls()`, `openLspSetup()`: call trail tree in the right inspector (callers / callees via `/api/lsp/calls`).                                                            |
| `web/src/lspsetup.js`  | `renderLspSetup()`, `cancelLspSetup()`: install / detect-and-start panel shown when no language server is running.                                                                          |
| `web/src/find.js`      | `openFind()`, `clearFind()`, `runFind()`, `jumpToHit()`, minimap hit dots (Ctrl+F).                                                                                                         |
| `web/src/markdown.js`  | `syncPreview()`, `togglePreview()` (Alt+M), `previewing()`, `previewLine()`, `previewTopLine()`: Markdown preview, allowlist sanitizer, link and image resolution.                             |
| `web/src/palette.js`   | `openPalette()`, `refreshPalette()`, `COMMANDS`, fuzzy file/symbol/command finder.                                                                                                           |
| `web/src/shortcuts.js` | `showHelp()`, Alt+Z word wrap toggle, keyboard shortcuts listener.                                                                                                                          |
| `web/src/theme.js`     | `listThemes()`, `setTheme()`, `cycleTheme()`, `initTheme()`: theme discovery from loaded CSS and persistence.                                                                                |
| `web/src/gitpanel.js`  | Sidebar git panel: `initGitPanel()` wires Stage All / Commit / Pull / Push and the resizer/collapse; `updateGitPanel()` (called from `gitstream.js` on every SSE tick) keeps the branch name and `staged / changed` count live; `stagePath()`/`unstagePath()` back the tree's stage tick. |
| `web/src/pr.js`        | GitHub PR review, active only when `S.meta.pr` is set: the PR bar (Approve / Request Changes / Comment, draft count), the inline draft comment composer (registers into `selbar.js` via `setReviewHandler`), gutter comment markers (registers into `diff.js` via `setPRSyncHandler`), `launchPR()` for the Command Palette's "Open Pull Request…" (used by `palette.js`), and `refreshPRMeta()` — re-fetches PR meta/comments and re-renders the bar, called by `gitpanel.js` after a successful Pull fast-forwards the checkout onto a new head. |
| `web/src/main.js`      | Module initializations and application `boot()` sequence.                                                                                                                                    |
