import english from "./english.json" with { type: "json" };

export let locale = "en-US";
export function setLanguage(language) {
  locale = language === "hu" ? "hu-HU" : "en-US";
  if (typeof document !== "undefined")
    document.documentElement.lang = locale.slice(0, 2);
}

// Only translate application labels, never filenames or user-supplied tags.
const singular = {
  fájl: "file",
  mappa: "folder",
  találat: "result",
  szám: "track",
  "szám nem érhető el ebben a gyűjteményben":
    "track unavailable in this library",
  "csak felhőben elérhető fájl van (": "cloud-only file (",
  "fájlba menti a kiemelt változtatásokat (": "file (",
  "mező). Az írás helyben történik, biztonsági másolat nélkül.":
    "field). Changes are written directly without a backup.",
};
export function tr(label, quantity) {
  if (locale === "en-US" && quantity === 1 && Object.hasOwn(singular, label))
    return singular[label];
  return locale === "en-US" && Object.hasOwn(english, label)
    ? english[label]
    : label;
}

// Go messages use fmt placeholders. Preserve their arguments verbatim.
const templates = Object.entries(english)
  .filter(([key]) => /%[sdwv]/.test(key))
  .map(([key, value]) => {
    const pattern = key
      .replace(/[.*+?^${}()|[\]\\]/g, "\\$&")
      .replace(/%[swv]/g, "(.+?)")
      .replace(/%d/g, "(\\d+)");
    return [new RegExp("^" + pattern + "$"), value];
  });

export function message(text) {
  if (!text || locale === "hu-HU") return text;
  if (Object.hasOwn(english, text)) return tr(text);
  for (const [pattern, translation] of templates) {
    const match = pattern.exec(text);
    if (match) {
      let i = 1;
      return translation.replace(/%[sdwv]/g, () => match[i++]);
    }
  }
  // Errors can include a source path or a nested operating-system message.
  return text
    .split(/( · |: )/)
    .map((part, i, parts) => {
      if (parts[i + 1] === ": " && Object.hasOwn(english, part + ":"))
        return tr(part + ":").slice(0, -1);
      return tr(part);
    })
    .join("");
}
