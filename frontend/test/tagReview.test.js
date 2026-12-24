import test from "node:test";
import assert from "node:assert/strict";
import { reviewGroups } from "../src/lib/tagReview.js";

test("each file belongs to exactly one review group regardless of field count", () => {
  const update = { Suggestions: { Artist: {}, Album: {} } };
  const fallback = { NameFallback: true, Suggestions: { Title: {} } };
  const unchanged = { Suggestions: {} };
  const unsupported = { Warning: "Unsupported", Suggestions: null };
  const locked = { Warning: "Read-only", Suggestions: { Title: {} } };
  const rows = [update, unchanged, unsupported, fallback, locked];
  assert.deepEqual(reviewGroups(rows), {
    all: rows,
    update: [update, fallback],
    unchanged: [unchanged],
    skipped: [unsupported, locked],
  });
});

test("edits and resets move files between groups", () => {
  const row = { Suggestions: {} };
  assert.deepEqual(reviewGroups([row]).unchanged, [row]);
  row.Suggestions.Title = {};
  assert.deepEqual(reviewGroups([row]).update, [row]);
  delete row.Suggestions.Title;
  assert.deepEqual(reviewGroups([row]).unchanged, [row]);
  row.NameFallback = true;
  assert.deepEqual(reviewGroups([row]).skipped, [row]);
  assert.deepEqual(reviewGroups([]), { all: [], update: [], unchanged: [], skipped: [] });
});
