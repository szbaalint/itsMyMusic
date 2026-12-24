import { locale } from "../i18n.js";
export const cx = (...args) => args.filter(Boolean).join(" ");
export const count = (n) => n.toLocaleString(locale);
export const size = (n) =>
  n >= 2 ** 30
    ? (n / 2 ** 30).toFixed(2) + " GB"
    : n >= 2 ** 20
      ? (n / 2 ** 20).toFixed(2) + " MB"
      : (n / 1024).toFixed(2) + " KB";
export function toggled(ids, id) {
  const next = new Set(ids);
  if (next.has(id)) next.delete(id);
  else next.add(id);
  return next;
}
