import React from "react";
import { AudioLines } from "lucide-react";

export function Brand() {
  return (
    <div className="brand flex items-center gap-3">
      <span>
        <AudioLines size={22} />
      </span>
      itsMyMusic
    </div>
  );
}
export function IconButton({ icon: Icon, label, ...props }) {
  return (
    <button title={label} aria-label={label} {...props}>
      <Icon />
    </button>
  );
}
