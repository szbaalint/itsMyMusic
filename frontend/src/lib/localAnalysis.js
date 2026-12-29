import { sampleRate } from "./audioAnalysis.js";

export function canAnalyze(row) {
  return row?.Audio && !row.Problem && /^(mp3|wav|flac)$/i.test(row.Ext);
}

export function missingFields(row) {
  return ["BPM", "InitialKey"].filter(
    (key) => !row.Tags[key] && !row.Suggestions?.[key],
  );
}

export async function estimate(source, signal) {
  const response = await fetch(source.URL, { signal, cache: "no-store" });
  if (!response.ok) throw new Error("A hangfájl nem olvasható.");
  const decoder = new OfflineAudioContext(1, 1, sampleRate);
  const bytes = await response.arrayBuffer();
  signal.throwIfAborted();
  const audio = await decoder.decodeAudioData(bytes);
  signal.throwIfAborted();
  // Sample the body of long tracks rather than just the DJ intro or outro.
  const length = Math.min(audio.length, 90 * sampleRate);
  const samples = new Float32Array(length);
  const offset = Math.floor((audio.length - length) / 2);
  for (let ch = 0; ch < audio.numberOfChannels; ch++) {
    const channel = audio.getChannelData(ch);
    for (let i = 0; i < length; i++)
      samples[i] += channel[offset + i] / audio.numberOfChannels;
  }
  const worker = new Worker(new URL("./analysis.worker.js", import.meta.url), {
    type: "module",
  });
  try {
    return await new Promise((resolve, reject) => {
      signal.addEventListener("abort", () => reject(signal.reason), {
        once: true,
      });
      worker.onmessage = ({ data }) => resolve(data);
      worker.onerror = () => reject(new Error("A hangelemzés sikertelen."));
      worker.postMessage(samples, [samples.buffer]);
    });
  } finally {
    worker.terminate();
  }
}
