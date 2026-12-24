# Fejlesztői útmutató

## Hol érdemes kezdeni?

| Feladat | Forrás |
| --- | --- |
| Windows GUI indítása | `gui_windows.go` |
| Könyvtárfa beolvasása és a GUI-nak átadott katalógus | `internal/organizer/scan.go`, `catalog.go` |
| Windows fájlelérhetőség, felhőből letöltés elkerülése | `internal/organizer/availability_windows.go` |
| Windows-telepítő | `installer/windows.nsi` |
| Zenei címkék, támogatott formátumok, időtartam | `internal/metadata/` |
| React indítása, nézetek és gyorsbillentyűk | `frontend/src/main.jsx`, `App.jsx` |
| Táblázat, mappafa, kezdőnézet és közös gombok | `frontend/src/components/` |
| Adatfeldolgozás és formázás | `frontend/src/lib/` |
| Rendszerezési folyamat és saját stílusai | `frontend/src/wizard/` |

A GUI a React felületről a Wails által elérhetővé tett `window.go.main.Desktop` metódusait hívja. A Go kód a katalógusban tárolja az útvonalakat. Az azonosító az aktuális beolvasás során kapott index. Újraolvasás után ugyanaz az index más fájlhoz tartozhat. A gyökér azonosítója 0, a szülőjéé −1.

A Vite állítja elő a `frontend/dist/` tartalmát, amelyet a Go beágyaz az EXE-be. Felületmódosítás után először a webes csomagot kell újraépíteni, majd a grafikus EXE-t. A [README](../README.md) tartalmazza a fordítási parancsokat.

## Ellenőrzések

A projekt gyökeréből futtathatók. A Go-tesztek a csomagok mellett találhatók, a Node-tesztek kizárólag adatkezelést ellenőriznek. A felületet a felhasználó teszteli.

```powershell
go test -count=1 ./...
go vet ./...
node --test frontend/test/*.test.js
```

A `.github/workflows/release.yml` pull requestnél és a `main` ágra küldött változásoknál is futtatja a teszteket. Kiadás csak sikeres ellenőrzés után készül. Az `internal/spotify` tesztjei ebből kimaradnak, azokat helyben kell futtatni.

## Újrarendezés

Az `internal/organizer/plan.go` a kijelölt mappák azonosítóiból állítja össze az előnézetet. A GUI a Go oldalon eltárolt terv sorszámát küldi vissza elfogadáskor vagy elutasításkor. A tervet a katalógus cseréje is érvényteleníti. Az `apply.go` ellenőrzi a forrást, a célmappákat és az ütközéseket. Windows alatt a `move_windows.go` felülírás nélkül hívja a MoveFileEx függvényt. A `journal.go` az első mozgatás előtt az alapértelmezett Home mappába menti a tervet (`pending-moves-*.json`). A fájl a lejátszási listák frissítése után törlődik, megszakadás esetén a következő megnyitás dolgozza fel.

## Következő fejlesztések fontossági sorrendben

1. **Visszavonás.** A `journal.go` naplója csak a művelet végéig él. Megőrzésével visszavonás is építhető rá, ha az eredeti helyre való visszaállítás előtt is ellenőrizhetők az ütközések.
2. **Elavult kijelölés kizárása.** Hosszabb elemzéshez kapjon minden beolvasás saját verzióazonosítót. A háttérfeladat induláskor és az eredmény átadásakor is ellenőrizze. A jelenlegi gyökérútvonal-ellenőrzés azonos mappa újraolvasását nem különbözteti meg.
3. **Nagy gyűjtemények kezelése.** A második lépés minden kijelölt fájlt egyszerre megjelenít. Nagy listáknál érdemes a Grid mintájára csak a látható sorokat kirajzolni. A hibás és kihagyott bejegyzéseket külön jelzés azonosítsa, mert jelenleg a fájlszámba is beleszámíthatnak.
4. **További egyszerűsítés.** Ha új háttérművelet érkezik, a címkeolvasást és a megszakítás kezelését érdemes kiemelni az App komponensből. A kiadásokhoz egy közös fordítószkript csökkentené az elavult webes csomag beágyazásának esélyét.
