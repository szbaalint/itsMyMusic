import test from "node:test";
import assert from "node:assert/strict";
import { camelot } from "../src/lib/camelot.js";

const matrix = [
  ["1A", "6m", "A♭ minor", "G♯ minor"],
  ["1B", "6d", "B major", "C♭ major"],
  ["2A", "7m", "E♭ minor", "D♯ minor"],
  ["2B", "7d", "F♯ major", "G♭ major"],
  ["3A", "8m", "B♭ minor", "A♯ minor"],
  ["3B", "8d", "D♭ major", "C♯ major"],
  ["4A", "9m", "F minor"],
  ["4B", "9d", "A♭ major", "G♯ major"],
  ["5A", "10m", "C minor"],
  ["5B", "10d", "E♭ major", "D♯ major"],
  ["6A", "11m", "G minor"],
  ["6B", "11d", "B♭ major", "A♯ major"],
  ["7A", "12m", "D minor"],
  ["7B", "12d", "F major"],
  ["8A", "1m", "A minor"],
  ["8B", "1d", "C major"],
  ["9A", "2m", "E minor"],
  ["9B", "2d", "G major"],
  ["10A", "3m", "B minor"],
  ["10B", "3d", "D major"],
  ["11A", "4m", "F♯ minor", "G♭ minor"],
  ["11B", "4d", "A major"],
  ["12A", "5m", "C♯ minor", "D♭ minor"],
  ["12B", "5d", "E major"],
];
for (const row of matrix) {
  test(row[0], () => {
    for (const input of row) assert.equal(camelot(input), row[0], input);
  });
}
test("short names, unknown and absent values", () => {
  for (const [input, expected] of [
    ["Gm", "6A"],
    ["GM", "9B"],
    ["G", "9B"],
    ["C#m", "12A"],
    ["db MIN", "12A"],
    ["Bbmaj", "6B"],
    [" 08a ", "8A"],
    ["01d", "8B"],
    ["13A", "13A"],
    ["unknown", "unknown"],
    ["", ""],
    [undefined, ""],
    [null, ""],
  ])
    assert.equal(camelot(input), expected, input);
});
