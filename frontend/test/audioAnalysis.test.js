import test from "node:test";
import assert from "node:assert/strict";
import { analyzeAudio, sampleRate } from "../src/lib/audioAnalysis.js";

test("silence and very short samples have no estimate", () => {
  for (const seconds of [2, 12])
    assert.deepEqual(analyzeAudio(new Float32Array(sampleRate * seconds)), {
      BPM: "",
      InitialKey: "",
    });
});

for (const [tempo, key, notes] of [
  [128, "Am", [220, 261.63, 329.63]],
  [95, "C", [261.63, 329.63, 392]],
  [174, "Dm", [293.66, 349.23, 440]],
]) {
  test("synthetic pulses and sustained triad: " + tempo + " " + key, () => {
    const samples = Float32Array.from({ length: sampleRate * 18 }, (_, i) => {
      const t = i / sampleRate,
        beat = t % (60 / tempo);
      let value =
        0.6 * Math.sin(2 * Math.PI * 55 * beat) * Math.exp(-45 * beat);
      for (const hz of notes) value += 0.1 * Math.sin(2 * Math.PI * hz * t);
      return value;
    });
    assert.deepEqual(analyzeAudio(samples), {
      BPM: String(tempo),
      InitialKey: key,
    });
  });
}

import { canAnalyze, missingFields } from "../src/lib/localAnalysis.js";

test("batch estimates preserve existing tags and pending suggestions", () => {
  assert.deepEqual(
    missingFields({
      Tags: { BPM: "125" },
      Suggestions: { InitialKey: { Value: "7B" } },
    }),
    [],
  );
  assert.deepEqual(missingFields({ Tags: { InitialKey: "C" } }), ["BPM"]);
  assert.equal(canAnalyze({ Audio: true, Ext: "FLAC" }), true);
  assert.ok(!canAnalyze({ Spotify: true }));
});

test("steady chord alone gives no tempo and does not mask a bass pulse", () => {
  for (const bpm of [0, 120, 180]) {
    const samples = Float32Array.from({ length: sampleRate * 14 }, (_, i) => {
      const t = i / sampleRate;
      const beat = t % (60 / bpm);
      return (
        (bpm
          ? 0.52 * Math.sin(2 * Math.PI * 62 * beat) * Math.exp(-22 * beat)
          : 0) +
        0.16 * Math.sin(2 * Math.PI * 220 * t) +
        0.18 * Math.sin(2 * Math.PI * 261.63 * t) +
        0.14 * Math.sin(2 * Math.PI * 329.63 * t)
      );
    });
    assert.equal(analyzeAudio(samples).BPM, bpm ? String(bpm) : "");
  }
});
