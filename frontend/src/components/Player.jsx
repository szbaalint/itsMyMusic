import { tr } from "../i18n.js";
import React, { useEffect, useRef, useState } from "react";
import { Disc3, Play, Pause, LoaderCircle, X } from "lucide-react";
import { IconButton } from "./Brand.jsx";
import { useSpotifyPlayer } from "./useSpotifyPlayer.js";
import { SpotifyIcon } from "./SpotifyLink.jsx";
import "./player.css";

export function playable(entry) {
  return (entry?.locals ?? [entry]).find(
    (row) => row?.Audio && !row.Problem && /^(mp3|wav|flac)$/i.test(row.Ext),
  );
}

function clock(seconds) {
  const t = Math.floor(seconds);
  return Math.floor(t / 60) + ":" + String(t % 60).padStart(2, "0");
}

export function Player({ track, close }) {
  const audio = useRef(null);
  const [localPlaying, setPlaying] = useState(false);
  const [localDuration, setDuration] = useState(0);
  const [localPosition, setPosition] = useState(0);
  const [localError, setError] = useState("");
  const [noCover, setNoCover] = useState(false);
  const { entry, info, spotifyURL } = track;
  const sdk = useSpotifyPlayer(spotifyURL);
  const playing = spotifyURL ? sdk.playing : localPlaying;
  const position = spotifyURL ? sdk.position || 0 : localPosition;
  const duration = spotifyURL ? sdk.duration || 0 : localDuration;
  const error = track.error || (spotifyURL ? sdk.error : localError);
  const cover = spotifyURL ? sdk.cover : info?.Cover;
  const ready = spotifyURL
    ? sdk.blocked || sdk.playing !== undefined
    : !!info?.URL;
  const name = entry.Name.replace(/\.[^.]+$/, "")
    .replace(/^\[\d{1,2}[AB]\]\s*\[[\d.,]+BPM\]\s*/i, "")
    .replace(/^\d{1,3}[.)]\s*/, "");
  const parts = name.split(/\s+[-–—]\s+/);
  const artist =
    info?.Artist ||
    entry.Artist ||
    (parts.length > 1 ? parts[0] : tr("Ismeretlen előadó"));
  const title =
    info?.Title ||
    entry.Title ||
    (parts.length > 1 ? parts.slice(1).join(" - ") : name);
  function play() {
    const el = audio.current;
    setError("");
    el.play().catch((e) => {
      if (el !== audio.current || e.name === "AbortError") return;
      setError(
        e.name === "NotAllowedError"
          ? tr("Indításhoz kattints a lejátszásra.")
          : tr("Nem sikerült lejátszani a fájlt."),
      );
    });
  }
  useEffect(() => {
    const el = audio.current;
    if (!info?.URL) return;
    el.src = info.URL;
    play();
    return () => {
      el.pause();
      el.removeAttribute("src");
      el.load();
    };
  }, [info?.URL]);
  return (
    <div className="mini-player" role="region" aria-label={tr("Lejátszó")}>
      <audio
        ref={audio}
        onPlaying={() => setPlaying(true)}
        onPause={() => setPlaying(false)}
        onEnded={() => setPlaying(false)}
        onDurationChange={(e) => {
          const d = e.currentTarget.duration;
          setDuration(Number.isFinite(d) ? d : 0);
        }}
        onTimeUpdate={(e) => setPosition(e.currentTarget.currentTime)}
        onError={() => {
          setPlaying(false);
          setError(tr("A fájl nem játszható le."));
        }}
      />
      <div className="player-meta">
        {cover && !noCover ? (
          <img
            src={cover}
            alt={tr("Albumborító")}
            onError={() => setNoCover(true)}
          />
        ) : (
          <span className="player-disc">
            <Disc3 />
          </span>
        )}
        <div>
          <strong title={title}>{title}</strong>
          <span title={artist}>{artist}</span>
        </div>
        <IconButton icon={X} label={tr("Lejátszó bezárása")} onClick={close} />
      </div>
      <div className="player-controls">
        <IconButton
          icon={!ready && !error ? LoaderCircle : playing ? Pause : Play}
          label={playing ? tr("Szünet") : tr("Lejátszás")}
          disabled={!ready}
          onClick={() =>
            spotifyURL
              ? sdk.command("toggle")
              : playing
                ? audio.current.pause()
                : play()
          }
        />
        <div>
          <input
            type="range"
            min="0"
            max={duration}
            step="0.1"
            value={Math.min(duration, position)}
            disabled={!duration}
            aria-label={tr("Lejátszási pozíció")}
            aria-valuetext={clock(position)}
            onChange={(event) => {
              const seconds = Number(event.target.value);
              if (spotifyURL) return sdk.command("seek", seconds);
              audio.current.currentTime = seconds;
              setPosition(seconds);
            }}
          />
          <div className="player-time">
            <span>{clock(position)}</span>
            <span>{duration ? clock(duration) : "–:––"}</span>
          </div>
        </div>
      </div>
      {error ? (
        <p role="alert">{error}</p>
      ) : sdk.blocked ? (
        <p role="status">{tr("Indításhoz kattints a lejátszásra.")}</p>
      ) : (
        !ready && <p role="status">{tr("Betöltés…")}</p>
      )}
      {spotifyURL && (
        <button
          className="mt-1"
          title={tr("Megnyitás a Spotify Web Playerben")}
          onClick={() => {
            close();
            window.runtime.BrowserOpenURL(spotifyURL);
          }}
        >
          <SpotifyIcon /> {tr("Megnyitás böngészőben")}
        </button>
      )}
    </div>
  );
}
