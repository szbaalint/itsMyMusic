import { tr, message, locale } from "../i18n.js";
import React, { useState } from "react";
import {
  ListMusic,
  Plus,
  FolderOpen,
  Pencil,
  Trash2,
  Check,
  X,
} from "lucide-react";
import { IconButton } from "./Brand.jsx";
import { FolderMenu } from "./FolderMenu.jsx";
import { count } from "../lib/format.js";
import { sortedLists } from "../lib/playlists.js";
import "./playlists.css";

export function PlaylistPanel({
  lists,
  current,
  open,
  change,
  order,
  setOrder,
}) {
  const [edit, setEdit] = useState(null);
  const [context, setContext] = useState(null);
  const [deleting, setDeleting] = useState(null);
  const [pending, setPending] = useState(false);
  const [error, setError] = useState("");
  function begin(list) {
    setDeleting(null);
    setError("");
    setEdit({ id: list?.ID ?? "", name: list?.Name ?? "" });
  }
  async function submit(event) {
    event.preventDefault();
    if (pending) return;
    setPending(true);
    try {
      const next = await change(
        edit.id ? "rename" : "create",
        edit.id,
        edit.name,
      );
      setEdit(null);
      if (!edit.id) open(next.at(-1));
    } catch (e) {
      setError(message(String(e)));
    } finally {
      setPending(false);
    }
  }
  async function remove() {
    setPending(true);
    try {
      await change("delete", deleting.ID);
      setDeleting(null);
    } catch (e) {
      setError(message(String(e)));
    } finally {
      setPending(false);
    }
  }
  const editor = edit && (
    <form className="playlist-editor" onSubmit={submit}>
      <input
        key={edit.id}
        autoFocus
        required
        aria-label={tr("Lista neve")}
        placeholder={tr("Lista neve")}
        value={edit.name}
        onFocus={(e) => e.target.select()}
        onChange={(e) => setEdit({ ...edit, name: e.target.value })}
        onKeyDown={(e) => {
          if (e.key === "Escape" && !pending) setEdit(null);
        }}
      />
      <button
        type="submit"
        disabled={pending}
        title={tr("Mentés")}
        aria-label={tr("Mentés")}
      >
        <Check />
      </button>
      <button
        type="button"
        disabled={pending}
        title={tr("Mégse")}
        aria-label={tr("Mégse")}
        onClick={() => setEdit(null)}
      >
        <X />
      </button>
    </form>
  );
  return (
    <div
      className="playlist-panel"
      onKeyDown={(e) => {
        if (
          context ||
          edit ||
          deleting ||
          e.target.tagName === "SELECT" ||
          e.key === "Enter"
        )
          e.stopPropagation();
        if (e.key === "Escape") {
          setContext(null);
          setError("");
          if (!pending) setDeleting(null);
        }
      }}
    >
      <div className="playlist-controls">
        <select
          value={order}
          aria-label={tr("Listák sorrendje")}
          onChange={(e) => setOrder(e.target.value)}
        >
          <option value="modified">{tr("Legutóbb módosítva")}</option>
          <option value="abc">{tr("ABC sorrend")}</option>
        </select>
        <IconButton
          icon={Plus}
          label={tr("Új lejátszási lista")}
          disabled={pending}
          onClick={() => begin(null)}
        />
      </div>
      {edit?.id === "" && editor}
      {error && <p role="alert">{error}</p>}
      {deleting && (
        <div className="playlist-confirm">
          <p>
            {tr("Törlöd a(z) „")}
            {deleting.Name}
            {tr("” listát? A zenefájlok megmaradnak.")}
          </p>
          <div className="flex justify-end">
            <button disabled={pending} onClick={() => setDeleting(null)}>
              {tr("Mégse")}
            </button>
            <button disabled={pending} onClick={remove}>
              {tr("Törlés")}
            </button>
          </div>
        </div>
      )}
      <div className="playlist-rows">
        {!lists.length && !edit && (
          <p>{tr("A + gombbal hozhatod létre az első listádat.")}</p>
        )}
        {sortedLists(lists, order).map((list) =>
          edit?.id === list.ID ? (
            <React.Fragment key={list.ID}>{editor}</React.Fragment>
          ) : (
            <button
              key={list.ID}
              disabled={pending}
              className={list.ID === current ? "on" : ""}
              title={
                list.Name +
                " · " +
                new Date(list.Modified).toLocaleString(locale)
              }
              onClick={() => open(list)}
              onContextMenu={(e) => {
                e.preventDefault();
                setContext({
                  x: e.clientX,
                  y: e.clientY,
                  entry: list,
                  ids: [list.ID],
                });
              }}
            >
              <ListMusic />
              <span className="truncate">{list.Name}</span>
              <small>{list.Tracks.length}</small>
            </button>
          ),
        )}
      </div>
      {context && (
        <FolderMenu
          context={context}
          dismiss={setContext}
          actions={[
            [tr("Megnyitás"), FolderOpen, () => open(context.entry)],
            [tr("Átnevezés"), Pencil, () => begin(context.entry)],
            [
              tr("Törlés"),
              Trash2,
              () => {
                setEdit(null);
                setError("");
                setDeleting(context.entry);
              },
            ],
          ]}
        />
      )}
    </div>
  );
}

function trackSummary(tracks) {
  return tracks.length === 1
    ? tracks[0].Name
    : count(tracks.length) + " " + tr("szám", tracks.length);
}

export function PlaylistPicker({ tracks, lists, close, add, create, remove }) {
  const [pending, setPending] = useState(false);
  const [error, setError] = useState("");
  async function run(action) {
    setPending(true);
    try {
      await action();
      close();
    } catch (e) {
      setError(message(String(e)));
      setPending(false);
    }
  }
  return (
    <div
      className="overlay"
      onClick={() => {
        if (!pending) close();
      }}
    >
      <div
        className="dialog playlist-picker"
        role="dialog"
        aria-label={tr("Lejátszási listák")}
        onClick={(e) => e.stopPropagation()}
      >
        <div className="flex justify-between items-center">
          <h2>{tr("Hozzáadás lejátszási listához")}</h2>
          <IconButton icon={X} label={tr("Bezárás")} onClick={close} />
        </div>
        <p>{trackSummary(tracks)}</p>
        {sortedLists(lists, "abc").map((list) => (
          <button
            key={list.ID}
            disabled={pending}
            onClick={() => run(() => add(list))}
          >
            <ListMusic />
            <span className="truncate">{list.Name}</span>
          </button>
        ))}
        <form
          className="playlist-editor"
          onSubmit={(e) => {
            e.preventDefault();
            const name = e.currentTarget.elements.listName.value;
            run(() => create(name));
          }}
        >
          <input
            name="listName"
            placeholder={tr("Új lista neve")}
            aria-label={tr("Új lista neve")}
            required
          />
          <button
            type="submit"
            disabled={pending}
            title={tr("Új lista létrehozása a kiválasztott zenével")}
          >
            <Plus />
            {tr("Létrehozás")}
          </button>
        </form>
        {remove && (
          <button disabled={pending} onClick={() => run(remove)}>
            <Trash2 />
            {tr("Eltávolítás az aktuális listáról")}
          </button>
        )}
        {error && <p role="alert">{error}</p>}
      </div>
    </div>
  );
}
