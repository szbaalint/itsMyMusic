import { tr, message, locale } from "../i18n.js";
import React from "react";
import { FolderOpen, FileMusic, File } from "lucide-react";
import { count } from "../lib/format.js";

export function ProposalTree({ plan, root, choose }) {
  const artists = new Map(),
    skipped = [];
  for (const item of plan.Items) {
    if (item.Reason) {
      skipped.push(item);
      continue;
    }
    const parts = item.Target.split(/[\\/]/);
    const name = parts.pop();
    if (plan.MainFolder) parts.shift();
    const [artist = "", album = ""] = parts;
    if (!artists.has(artist)) artists.set(artist, new Map());
    const albums = artists.get(artist);
    if (!albums.has(album)) albums.set(album, []);
    albums
      .get(album)
      .push({ name, source: item.Source, companion: item.Companion });
  }
  return (
    <>
      <p>
        {tr("Áthelyezhető:")} {count(plan.Count)} {tr("· Változatlan:")}{" "}
        {count(skipped.length)}
        <br />
        {tr("A fájlok csak elfogadáskor kerülnek az új helyükre.")}
      </p>
      {!!plan.Removed?.length && (
        <details className="removals">
          <summary>
            {tr("Áthelyezés után Lomtárba kerülő források (")}
            {count(plan.Removed.length)})
          </summary>
          {plan.Removed.map((path) => (
            <div key={path}>{path}</div>
          ))}
        </details>
      )}
      <div className="tree overview proposal">
        <div className="plan-root">{root}</div>
        {plan.Choices?.map(
          (choice, index) =>
            choice.Albums?.length > 1 && (
              <label key={choice.Folder} className="album-choice">
                {tr("Kísérőfájlok célmappája ·")}{" "}
                {choice.Folder === "." ? root : choice.Folder}
                <select
                  value={choice.Albums.indexOf(choice.Selected)}
                  onChange={(e) => choose(index, Number(e.target.value))}
                >
                  <option value={-1}>
                    {tr("Maradjanak a jelenlegi helyükön")}
                  </option>
                  {choice.Albums.map((album, i) => (
                    <option key={album} value={i}>
                      {album === "." ? root : album}
                    </option>
                  ))}
                </select>
              </label>
            ),
        )}
        {artists.size > 0 && (
          <PreviewFolder name={plan.MainFolder}>
            {Array.from(artists, ([artist, albums]) => (
              <PreviewFolder name={artist} key={artist}>
                {Array.from(albums, ([album, files]) => {
                  const list = (
                    <ul key={album}>
                      {files
                        .sort((a, b) =>
                          a.name.localeCompare(b.name, locale, {
                            numeric: true,
                          }),
                        )
                        .map((file) => (
                          <li key={file.source}>
                            {file.companion ? <File /> : <FileMusic />}
                            <div>
                              {file.name}
                              <small>
                                {tr("Jelenleg:")} {file.source}
                              </small>
                            </div>
                          </li>
                        ))}
                    </ul>
                  );
                  return album ? (
                    <details open key={album}>
                      <summary>{album}</summary>
                      {list}
                    </details>
                  ) : (
                    list
                  );
                })}
              </PreviewFolder>
            ))}
          </PreviewFolder>
        )}
        {!plan.Items.length && <p>{tr("A kijelölt mappákban nincs fájl.")}</p>}
        {skipped.length > 0 && (
          <details open={!plan.Count}>
            <summary>
              {tr("Változatlanul marad (")}
              {count(skipped.length)})
            </summary>
            <ul>
              {skipped.map((item) => (
                <li key={item.Source}>
                  <div>
                    {item.Source}
                    <small>{message(item.Reason)}</small>
                    {item.Target && (
                      <small>
                        {tr("Cél:")} {item.Target}
                      </small>
                    )}
                  </div>
                </li>
              ))}
            </ul>
          </details>
        )}
      </div>
    </>
  );
}

function PreviewFolder({ name, children }) {
  if (!name) return children;
  return (
    <details open>
      <summary className="included">
        <FolderOpen />
        {name}
      </summary>
      {children}
    </details>
  );
}
