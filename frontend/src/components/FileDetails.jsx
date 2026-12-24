import { tr, message, locale } from "../i18n.js";
import { camelot } from "../lib/camelot.js";
import React from "react";
import { File, FileMusic, FolderOpen, X } from "lucide-react";
import { IconButton } from "./Brand.jsx";
import { count, size } from "../lib/format.js";
import "./fileDetails.css";

function Fields({ title, values, technical = false, raw = false }) {
  const rows = Object.entries(values || {}).filter(([, v]) => raw || v);
  if (!rows.length) return null;
  if (raw) rows.sort(([a], [b]) => a.localeCompare(b, locale));
  return (
    <div className="file-group">
      <h3>{title}</h3>
      <dl>
        {rows.map(([name, value]) => (
          <React.Fragment key={name}>
            <dt>{raw ? name : tr(name)}</dt>
            <dd>{value ? (technical ? message(value) : value) : "—"}</dd>
          </React.Fragment>
        ))}
      </dl>
    </div>
  );
}

export function FileDetails({ profile, close, retry, openFolder }) {
  const { entry, info, error } = profile;
  const [coverFailed, setCoverFailed] = React.useState(false);
  const report = info?.Report;
  const tags = report?.Tags;
  const Icon = entry.Audio ? FileMusic : File;
  const bytes = info?.Size ?? entry.Size;
  return (
    <article className="file-details">
      <div className="file-title">
        {report?.Cover && !coverFailed ? (
          <img
            className="file-cover"
            src={report.Cover}
            alt={tr("Albumborító")}
            onError={() => setCoverFailed(true)}
          />
        ) : (
          <Icon />
        )}
        <h2>{entry.Name}</h2>
        <button
          className="open-folder"
          onClick={openFolder}
          title={entry.Folder}
        >
          <FolderOpen /> {tr("Mappa megnyitása")}
        </button>
        <IconButton icon={X} label={tr("Részletek bezárása")} onClick={close} />
      </div>
      {!info && !error && (
        <p role="status">
          {entry.Availability === "Csak a felhőben"
            ? tr("Letöltés a felhőből…")
            : tr("Adatok beolvasása…")}
        </p>
      )}
      {error && (
        <div role="alert">
          {error}
          <button onClick={retry}>{tr("Újrapróbálás")}</button>
        </div>
      )}
      <Fields
        title={tr("Fájladatok")}
        values={{
          "Teljes útvonal":
            info?.Path ??
            [entry.Folder.replace(/[\\/]$/, ""), entry.Name].join("\\"),
          Kiterjesztés: entry.Ext,
          Méret: size(bytes) + " (" + count(bytes) + " " + tr("bájt") + ")",
          Módosítva: info?.Modified ?? entry.Modified,
          Elérhetőség: tr(info?.Availability ?? entry.Availability),
        }}
      />
      {report?.Warning && <p role="alert">{message(report.Warning)}</p>}
      {tags && (
        <Fields
          title={tr("Zenei adatok")}
          values={{
            Kulcs: camelot(tags.InitialKey),
            BPM: tags.BPM,
            Cím: tags.Title,
            Előadó: tags.Artist,
            Album: tags.Album,
            Év: tags.Year,
            Hossz: tags.Length,
            ...report.Fields,
          }}
        />
      )}
      <Fields
        title={tr("Technikai adatok")}
        technical
        values={report?.Headers}
      />
      <Fields title={tr("Eredeti címkék")} values={report?.Raw} raw />
      {report &&
        !report.Cover &&
        !report.Warning &&
        !Object.keys(report.Raw).length && (
          <p>{tr("Nem található olvasható zenei címke.")}</p>
        )}
    </article>
  );
}
