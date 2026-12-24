// Display only. Keep the original value for editing and writing tags.
const keys = new Map();
const wheel = [
  ["Ab G#", "B Cb"],
  ["Eb D#", "F# Gb"],
  ["Bb A#", "Db C#"],
  ["F", "Ab G#"],
  ["C", "Eb D#"],
  ["G", "Bb A#"],
  ["D", "F"],
  ["A", "C"],
  ["E", "G"],
  ["B", "D"],
  ["F# Gb", "A"],
  ["C# Db", "E"],
];

wheel.forEach(([minor, major], index) => {
  const number = index + 1;
  const openKey = ((index + 5) % 12) + 1;
  for (const [notes, letter, mode] of [
    [minor, "A", "m"],
    [major, "B", "d"],
  ]) {
    const code = number + letter;
    keys.set(code, code);
    keys.set(openKey + mode, code);
    for (const note of notes.split(" ")) {
      keys.set(note + (mode === "m" ? "m" : ""), code);
    }
  }
});

export function camelot(value) {
  const raw = value?.trim() ?? "";
  if (!raw) return "";
  const numeric = /^0?([1-9]|1[0-2])\s*([abmd])$/i.exec(raw);
  if (numeric) {
    const suffix = numeric[2];
    return keys.get(
      numeric[1] +
        (/[ab]/i.test(suffix) ? suffix.toUpperCase() : suffix.toLowerCase()),
    );
  }
  const note = /^([a-g])\s*([#♯b♭]?)\s*(m|min|minor|maj|major)?$/i.exec(raw);
  if (!note) return raw;
  const accidental = note[2].toLowerCase().replace("♯", "#").replace("♭", "b");
  const mode = note[3] ?? "";
  const minor = mode === "m" || /^min(or)?$/i.test(mode);
  return (
    keys.get(note[1].toUpperCase() + accidental + (minor ? "m" : "")) ?? raw
  );
}
