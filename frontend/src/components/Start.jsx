import React from "react";
import {
  AudioLines,
  FolderOpen,
  HardDrive,
  Disc3,
  FolderInput,
} from "lucide-react";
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
            <Disc3 /> ZENEKATALÓGUS
          </small>
          <h1>
            its<span>My</span>Music
          </h1>
          <p>
            Válassz egy mappát a zenegyűjteményed böngészéséhez és a fájlnevek
            kereséséhez.
          </p>
          {previous && (
            <button
              className="recent"
              onClick={() => open("previous")}
              title={previous}
            >
              <FolderOpen />
              <span>
                <small>Legutóbbi mappa</small>
                <strong>{previous}</strong>
              </span>
              <kbd>Enter</kbd>
            </button>
          )}
          <button className="primary" onClick={() => open("choose")}>
            <FolderInput />
            {previous ? "Másik mappa választása" : "Zenemappa kiválasztása"}
          </button>
        </div>
        <div className="art" aria-hidden="true">
          <div className="vinyl" />
          <div className="sleeve">
            <div className="sun" />
            <div className="peaks" />
            <div className="peaks front" />
            <AudioLines size={44} />
          </div>
        </div>
      </div>
      <footer>
        <HardDrive /> A helyi fájlok részletei automatikusan megjelennek.
      </footer>
    </div>
  );
}
