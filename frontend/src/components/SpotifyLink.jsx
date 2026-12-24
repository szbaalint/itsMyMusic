import { tr, message } from "../i18n.js";
import React, { useRef, useState } from "react";
import { X } from "lucide-react";
import { IconButton } from "./Brand.jsx";
import "./spotifyLink.css";

export function SpotifyIcon() {
  return (
    <svg viewBox="0 0 24 24" aria-hidden="true">
      <circle cx="12" cy="12" r="11.5" fill="currentColor" />
      <g fill="none" stroke="var(--bg)" strokeLinecap="round">
        <path d="M5 8.4c4.5-1.4 10.1-1 14 1.2" strokeWidth="2.1" />
        <path d="M5.9 12c4.1-1.2 8.2-.8 12 1.2" strokeWidth="1.8" />
        <path d="M6.8 15.5c3.4-.9 6.7-.7 10 1.1" strokeWidth="1.5" />
      </g>
    </svg>
  );
}

export function SpotifyLink({ list, change }) {
  const dialog = useRef(null);
  const input = useRef(null);
  const [error, setError] = useState("");
  const [pending, setPending] = useState(false);
  const linked = !!list.SpotifyURL;
  function show() {
    setError("");
    input.current.value = list.SpotifyURL || "";
    dialog.current.showModal();
    input.current.focus();
    input.current.select();
  }
  async function save(remove = false) {
    if (pending) return;
    setPending(true);
    setError("");
    try {
      await change(
        remove ? "unlinkSpotify" : "spotify",
        list.ID,
        remove ? "" : input.current.value,
      );
      dialog.current?.close();
    } catch (e) {
      setError(message(String(e)));
    } finally {
      setPending(false);
    }
  }
  return (
    <>
      <IconButton
        icon={SpotifyIcon}
        label={
          linked
            ? tr("Spotify-link szerkesztése")
            : tr("Spotify-lista összekapcsolása")
        }
        className={linked ? "spotify-button linked" : "spotify-button"}
        onClick={show}
      />
      <dialog
        ref={dialog}
        className="settings-page spotify-dialog"
        aria-labelledby="spotify-title"
        onCancel={(e) => {
          if (pending) e.preventDefault();
        }}
      >
        <div className="flex items-center justify-between">
          <h2 id="spotify-title">{tr("Spotify-lista összekapcsolása")}</h2>
          <IconButton
            icon={X}
            label={tr("Bezárás")}
            disabled={pending}
            onClick={() => dialog.current.close()}
          />
        </div>
        <p className="truncate" title={list.Name}>
          {list.Name}
        </p>
        <form
          onSubmit={(e) => {
            e.preventDefault();
            save();
          }}
        >
          <fieldset disabled={pending}>
            <label htmlFor="spotify-url">
              {tr("Publikus Spotify-lista megosztási linkje")}
            </label>
            <input
              ref={input}
              id="spotify-url"
              type="url"
              required
              autoComplete="off"
              spellCheck={false}
              placeholder="https://open.spotify.com/playlist/…"
              onChange={() => setError("")}
            />
            <p>
              {tr(
                "Bejelentkezés után a Spotify számai is megjelennek a listában. A rendezés csak a helyi sorrendet módosítja.",
              )}
            </p>
            {error && <p role="alert">{error}</p>}
          </fieldset>
          <div className="flex justify-end gap-3">
            {linked && (
              <button
                className="mr-auto unlink"
                type="button"
                disabled={pending}
                onClick={() => save(true)}
              >
                {tr("Link törlése")}
              </button>
            )}
            <button
              type="button"
              disabled={pending}
              onClick={() => dialog.current.close()}
            >
              {tr("Mégse")}
            </button>
            <button type="submit" className="primary" disabled={pending}>
              {tr("Mentés")}
            </button>
          </div>
        </form>
      </dialog>
    </>
  );
}
