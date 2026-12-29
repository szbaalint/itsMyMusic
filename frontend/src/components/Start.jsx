import { tr } from "../i18n.js";
import React from "react";
import { FolderOpen, HardDrive, Disc3, FolderInput } from "lucide-react";
import appIcon from "../../../icons/app-icon.png";
import { Brand } from "./Brand.jsx";

export function Start({ previous, open, settingsButton }) {
  return (
    <div className="start">
      <header>
        <Brand />
        {settingsButton}
      </header>
      <div className="welcome">
        <div className="intro">
          <small>
            <Disc3 /> {tr("ZENEKATALÓGUS")}
          </small>
          <h1>
            its<span>My</span>Music
          </h1>
          <p>
            {tr(
              "Válassz egy mappát a zenegyűjteményed böngészéséhez és a fájlnevek kereséséhez.",
            )}
          </p>
          {previous && (
            <button
              className="recent"
              onClick={() => open("previous")}
              title={previous}
            >
              <FolderOpen />
              <span>
                <small>{tr("Legutóbbi mappa")}</small>
                <strong>{previous}</strong>
              </span>
              <kbd>Enter</kbd>
            </button>
          )}
          <button className="primary" onClick={() => open("choose")}>
            <FolderInput />
            {previous
              ? tr("Másik mappa választása")
              : tr("Zenemappa kiválasztása")}
          </button>
        </div>
        <div className="art" aria-hidden="true">
          <div className="vinyl" />
          <div className="sleeve">
            <div className="sun" />
            <div className="peaks" />
            <div className="peaks front" />
            <img src={appIcon} alt="" />
          </div>
        </div>
      </div>
      <footer>
        <HardDrive />{" "}
        {tr("A helyi fájlok részletei automatikusan megjelennek.")}
      </footer>
    </div>
  );
}
