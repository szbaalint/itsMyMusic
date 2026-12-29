import React from "react";
import appIcon from "../../../icons/app-icon.png";

export function Brand() {
  return (
    <div className="brand flex items-center gap-3">
      <img src={appIcon} alt="" width="34" height="34" />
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
