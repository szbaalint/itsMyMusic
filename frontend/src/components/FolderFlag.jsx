import { tr } from "../i18n.js";
import React, { useState } from "react";
import { Circle, CircleCheck } from "lucide-react";

export function FolderFlag({ entry, toggleOptimized }) {
  const [saving, setSaving] = useState(false);
  const Icon = entry.Optimized ? CircleCheck : Circle;
  const label = entry.Optimized
    ? tr("Optimalizált – jelölés törlése")
    : tr("Megjelölés optimalizáltként");
  return (
    <button
      type="button"
      className="folder-flag"
      title={label}
      aria-label={label + " – " + entry.Name}
      aria-pressed={entry.Optimized}
      disabled={saving}
      onKeyDown={(event) => event.stopPropagation()}
      onDoubleClick={(event) => event.stopPropagation()}
      onClick={async (event) => {
        event.stopPropagation();
        setSaving(true);
        try {
          await toggleOptimized(entry);
        } finally {
          setSaving(false);
        }
      }}
    >
      <Icon aria-hidden="true" />
    </button>
  );
}
