import { tr } from "../i18n.js";
import React, { useEffect, useRef, useState } from "react";
import { Disc3, Play, Pause, LoaderCircle, X } from "lucide-react";
import { IconButton } from "./Brand.jsx";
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
  const [playing, setPlaying] = useState(false);
  const [duration, setDuration] = useState(0);
  const [position, setPosition] = useState(0);
  const [error, setError] = useState("");
  const [noCover, setNoCover] = useState(false);
  const { entry, info } = track;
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
        {info?.Cover && !noCover ? (
          <img
            src={info.Cover}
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
          icon={!info && !track.error ? LoaderCircle : playing ? Pause : Play}
          label={playing ? tr("Szünet") : tr("Lejátszás")}
          disabled={!info?.URL}
          onClick={() => (playing ? audio.current.pause() : play())}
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
      {track.error || error ? (
        <p role="alert">{track.error || error}</p>
      ) : (
        !info && <p role="status">{tr("Betöltés…")}</p>
      )}
    </div>
  );
}
