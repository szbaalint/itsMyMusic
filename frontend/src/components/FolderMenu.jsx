import { tr } from "../i18n.js";
import React, { useLayoutEffect, useRef } from "react";
import {
  FolderOpen,
  ExternalLink,
  ListPlus,
  WandSparkles,
  Pencil,
  Trash2,
} from "lucide-react";
import "./folderMenu.css";

export function FolderMenu({
  actions: customActions,
  context,
  dismiss,
  open,
  explore,
  optimize,
  addToList,
  rename,
  remove,
}) {
  const ref = useRef(null);
  const { entry, ids, x, y } = context;
  useLayoutEffect(() => {
    const el = ref.current;
    el.style.left =
      Math.max(4, Math.min(x, window.innerWidth - el.offsetWidth - 6)) + "px";
    el.style.top =
      Math.max(4, Math.min(y, window.innerHeight - el.offsetHeight - 6)) + "px";
    el.querySelector("button:enabled")?.focus({ preventScroll: true });
    const close = () => dismiss(null);
    const outside = (e) => {
      if (!el.contains(e.target)) close();
    };
    document.addEventListener("pointerdown", outside, true);
    window.addEventListener("blur", close);
    window.addEventListener("resize", close);
    window.addEventListener("scroll", close, true);
    return () => {
      document.removeEventListener("pointerdown", outside, true);
      window.removeEventListener("blur", close);
      window.removeEventListener("resize", close);
      window.removeEventListener("scroll", close, true);
    };
  }, [context, dismiss, x, y]);
  const actions = [
    ...(customActions ??
      (entry.Dir
        ? [
            [tr("Megnyitás"), FolderOpen, open],
            [tr("Megnyitás Böngészőben"), ExternalLink, explore],
            [tr("Optimalizálás"), WandSparkles, optimize],
          ]
        : [])),
    ...(addToList
      ? [[tr("Hozzáadás listához"), ListPlus, addToList]]
      : []),
    ...(rename ? [[tr("Átnevezés"), Pencil, rename]] : []),
    ...(entry.Dir ? [[tr("Törlés"), Trash2, remove]] : []),
  ];
  function key(e) {
    if (e.key === "Tab") {
      dismiss(null);
      return;
    }
    if (!["ArrowUp", "ArrowDown"].includes(e.key)) return;
    e.preventDefault();
    const items = [...ref.current.querySelectorAll("button:enabled")];
    const index = items.indexOf(document.activeElement);
    items[
      (index + items.length + (e.key === "ArrowUp" ? -1 : 1)) % items.length
    ].focus();
  }
  return (
    <div
      ref={ref}
      className="folder-menu"
      role="menu"
      aria-label={entry.Name}
      onKeyDown={key}
      onContextMenu={(e) => e.preventDefault()}
    >
      {actions.map(([label, Icon, action]) => {
        const single =
          action === open || action === explore || action === rename;
        const locked =
          (single && ids.length > 1) || (action === remove && entry.ID === 0);
        return (
          <button
            role="menuitem"
            className={Icon === Trash2 ? "destructive" : undefined}
            key={label}
            disabled={locked}
            title={
              locked
                ? single
                  ? tr("Jelölj ki egyetlen elemet")
                  : tr("A gyűjtemény gyökérmappája nem törölhető")
                : entry.Name
            }
            onClick={() => {
              dismiss(null);
              action(single ? entry : ids);
            }}
          >
            <Icon />
            {label}
          </button>
        );
      })}
    </div>
  );
}
