// web/src/linecomment.js
// Handles hovering on line numbers to show a pencil icon (✎), and tapping
// it to draft a PR review comment on that line.
import { S, doc_ } from './state.js';
import { getReviewHandler } from './selbar.js';

export function initLineComment() {
  document.addEventListener('click', e => {
    const btn = e.target.closest('.line-btn');
    if (!btn) return;
    e.preventDefault();
    e.stopPropagation();
    handleLineBtnClick(btn);
  });
}

function handleLineBtnClick(btn) {
  const d = doc_();
  if (!d) return;

  const diffRow = btn.closest('.diff-row, .diff-side');

  const reviewHandler = S.meta?.pr && getReviewHandler();
  if (!reviewHandler) return;
  if (diffRow) {
    reviewHandler(diffLineInfo(diffRow, d.path));
    return;
  }
  const row = btn.closest('.row');
  if (!row) return;
  const line = +row.dataset.l || 1;
  const text = (d.lines && d.lines[line - 1]) || '';
  reviewHandler({ path: d.path, l1: line, l2: line, text });
}

// Mirrors selbar.js's diffSelection() for a single row instead of a range: a
// pure deletion has no line on disk, so it's anchored on the old side with
// both delL/l set (pr.js picks whichever its side needs); everything else --
// context or an addition -- lives on the new side.
function diffLineInfo(diffRow, path) {
  const text = diffRow.querySelector('.diff-code')?.textContent || '';
  const isOldOnly = diffRow.dataset.oldL !== undefined && diffRow.dataset.l === undefined;
  if (isOldOnly) {
    const old = +diffRow.dataset.oldL || 1;
    return { text, l1: old, l2: old, delL1: old, delL2: old, path, fromDiff: true, side: 'LEFT' };
  }
  const line = +(diffRow.dataset.l || diffRow.dataset.at || 1);
  return { text, l1: line, l2: line, path, fromDiff: true, side: 'RIGHT' };
}
