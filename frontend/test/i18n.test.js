import test from "node:test";
import assert from "node:assert/strict";
import { locale, message, setLanguage, tr } from "../src/i18n.js";
import { catalog, columns } from "../src/lib/catalog.js";

test("English is the default, Hungarian labels switch back without restarting", () => {
  for (const value of [undefined, "", "other", "en"]) {
    setLanguage(value);
    assert.equal(locale, "en-US");
    assert.equal(tr("Beállítások"), "Settings");
    assert.equal(tr(columns.Name[0]), "Name");
    assert.equal(tr("Letöltve"), "Downloaded");
  }
  setLanguage("hu");
  assert.equal(locale, "hu-HU");
  assert.equal(tr("Beállítások"), "Beállítások");
  assert.equal(tr(columns.Name[0]), "Név");
  assert.equal(
    message("Érvénytelen mappakijelölés"),
    "Érvénytelen mappakijelölés",
  );
  setLanguage("en");
  assert.equal(tr("Nyelv"), "Language");
  assert.equal(tr("mappa", 1), "folder");
  assert.equal(tr("mappa", 2), "folders");
});

test("translate application messages while preserving metadata and arguments", () => {
  setLanguage("en");
  assert.equal(
    message("A célmappában már van abc.json fájl. Válassz külön mappát"),
    "The destination already contains abc.json. Choose a separate folder",
  );
  assert.equal(
    message("Hiányos letöltés (23 / 50 bájt)"),
    "Incomplete download (23 / 50 bytes)",
  );
  assert.equal(
    message("Foglalt célnév: Előadó - Cím.wav"),
    "Destination name already in use: Előadó - Cím.wav",
  );
  const lib = catalog({
    Entries: [
      { ID: 0, Dir: true, Name: "Mappa" },
      {
        ID: 1,
        Parent: 0,
        Name: "Cím",
        Artist: "Előadó",
        Availability: "Letöltve",
      },
    ],
  });
  assert.equal(lib.rows[1].Artist, "Előadó");
  assert.equal(lib.rows[1].Name, "Cím");
  assert.equal(lib.rows[0].Availability, "Letöltve");
});
