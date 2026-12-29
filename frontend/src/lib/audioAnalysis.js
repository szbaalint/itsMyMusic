// The decoder resamples before transferring mono samples to the worker.
export const sampleRate = 11025;
const fftSize = 4096;
const hann = (fftSize) =>
  Float64Array.from(
    { length: fftSize },
    (_, i) => 0.5 - 0.5 * Math.cos((2 * Math.PI * i) / fftSize),
  );

const pitchWindow = hann(fftSize),
  beatWindow = hann(1024);

// Radix-2 FFT. Return power rather than complex amplitudes.
function spectrum(samples, offset, re, im, windowWeights = pitchWindow) {
  const fftSize = windowWeights.length;
  im.fill(0);
  for (let i = 0, j = 0; i < fftSize; i++) {
    re[j] = samples[offset + i] * windowWeights[i];
    let bit = fftSize >> 1;
    while (j & bit) {
      j ^= bit;
      bit >>= 1;
    }
    j ^= bit;
  }
  for (let width = 2; width <= fftSize; width *= 2) {
    const angle = (-2 * Math.PI) / width;
    const c = Math.cos(angle),
      s = Math.sin(angle);
    for (let start = 0; start < fftSize; start += width) {
      let x = 1,
        y = 0;
      for (let a = start; a < start + width / 2; a++) {
        const b = a + width / 2;
        const u = re[b] * x - im[b] * y,
          v = re[b] * y + im[b] * x;
        re[b] = re[a] - u;
        im[b] = im[a] - v;
        re[a] += u;
        im[a] += v;
        [x, y] = [x * c - y * s, x * s + y * c];
      }
    }
  }
  for (let i = 0; i < fftSize / 2; i++) re[i] = re[i] ** 2 + im[i] ** 2;
}

// Krumhansl–Kessler pitch-class profiles, starting at the tonic.
const profiles = [
  [6.35, 2.23, 3.48, 2.33, 4.38, 4.09, 2.52, 5.19, 2.39, 3.66, 2.29, 2.88],
  [6.33, 2.68, 3.52, 5.38, 2.6, 3.53, 2.54, 4.75, 3.98, 2.69, 3.34, 3.17],
];
const notes = "C C# D Eb E F F# G Ab A Bb B".split(" ");
function detectKey(samples) {
  const re = new Float64Array(fftSize),
    im = new Float64Array(fftSize);
  const chroma = new Float64Array(12);
  for (let t = 0; t + fftSize <= samples.length; t += fftSize / 2) {
    spectrum(samples, t, re, im);
    // Interpolate spectral peaks so bass notes between FFT bins count too.
    for (let i = 25; i < (1500 * fftSize) / sampleRate; i++) {
      const left = re[i - 1],
        power = re[i],
        right = re[i + 1];
      if (power < 0.01 || power <= left || power <= right) continue;
      const peak = i + (0.5 * (left - right)) / (left - 2 * power + right);
      const note = 69 + 12 * Math.log2((peak * sampleRate) / fftSize / 440);
      const midi = Math.round(note);
      chroma[midi % 12] += Math.sqrt(power) * (1 - Math.abs(note - midi));
    }
  }
  const mean = chroma.reduce((a, b) => a + b) / 12;
  if (!mean || chroma.filter((v) => v > mean * 0.5).length < 3) return "";
  let best = 0,
    second = 0,
    key = "";
  profiles.forEach((profile, mode) => {
    const avg = profile.reduce((a, b) => a + b) / 12;
    for (let root = 0; root < 12; root++) {
      let dot = 0,
        a = 0,
        b = 0;
      for (let i = 0; i < 12; i++) {
        const x = chroma[(root + i) % 12] - mean,
          y = profile[i] - avg;
        dot += x * y;
        a += x * x;
        b += y * y;
      }
      const score = dot / Math.sqrt(a * b);
      if (score > best) {
        second = best;
        best = score;
        key = notes[root] + (mode ? "m" : "");
      } else second = Math.max(second, score);
    }
  });
  return best > 0.45 && best - second > 0.025 ? key : "";
}

function detectTempo(samples) {
  // Positive spectral flux: a steady chord should not generate beats
  // just because its component waves periodically reinforce one another.
  const rate = 200;
  const n = beatWindow.length;
  const re = new Float64Array(n),
    im = new Float64Array(n);
  const previous = new Float64Array(n / 2);
  const onset = new Float64Array(
    Math.floor(((samples.length - n) * rate) / sampleRate),
  );
  for (let frame = 0; frame < onset.length; frame++) {
    spectrum(
      samples,
      Math.floor((frame * sampleRate) / rate),
      re,
      im,
      beatWindow,
    );
    let rise = 0,
      power = 0;
    for (let i = 2; i < n / 2; i++) {
      const amplitude = Math.sqrt(re[i]);
      const delta = Math.max(0, amplitude - previous[i]);
      rise += delta * delta * (i < 16 ? 3 : 1);
      power += re[i];
      previous[i] = amplitude;
    }
    if (frame && rise > 0.001 * power) onset[frame] = Math.sqrt(rise);
  }
  const average = onset.reduce((a, b) => a + b) / onset.length;
  if (average < 1e-6) return "";
  for (let i = 0; i < onset.length; i++)
    onset[i] = Math.min(onset[i], average * 25) - average;
  const correlation = new Float64Array(760);
  for (let lag = 60; lag < correlation.length; lag++) {
    let dot = 0,
      power = 0;
    for (let i = lag; i < onset.length; i++) {
      const x = onset[i],
        y = onset[i - lag];
      dot += x * y;
      power += x * x + y * y;
    }
    correlation[lag] = power ? (2 * dot) / power : 0;
  }
  function at(lag) {
    // Interpolate around the nearest peak to avoid bias toward exact
    // integer frame lags (e.g. 90 BPM instead of 180).
    const i = Math.round(lag),
      fraction = lag - i;
    const left = correlation[i - 1],
      center = correlation[i],
      right = correlation[i + 1];
    return (
      center +
      0.5 * fraction * (right - left + fraction * (left + right - 2 * center))
    );
  }
  let best = 0,
    tempo = 0;
  for (let tenth = 650; tenth <= 1900; tenth++) {
    const bpm = tenth / 10,
      lag = (60 * rate) / bpm;
    const score =
      (at(lag) + 0.65 * at(2 * lag) + 0.45 * at(3 * lag) + 0.3 * at(4 * lag)) *
      (1 - 0.18 * Math.abs(Math.log2(bpm / 125)));
    // When every half-period is equally strong, prefer the faster pulse.
    if (
      score > best ||
      (Math.abs(bpm - 2 * tempo) < 0.1 &&
        score > 0.95 * best &&
        at(lag) > 0.8 * at(2 * lag))
    ) {
      best = score;
      tempo = bpm;
    }
  }
  return best > 0.32 ? String(Math.round(tempo)) : "";
}

export function analyzeAudio(samples) {
  if (samples.length < sampleRate * 8) return { BPM: "", InitialKey: "" };
  return { BPM: detectTempo(samples), InitialKey: detectKey(samples) };
}
