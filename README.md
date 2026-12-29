# itsMyMusic

[Fejlesztői útmutató](docs/fejlesztes.md) · [Funkcióleírási sablon és példa](docs/funkcio-sablon.md)

## Telepítés Windows x64 rendszeren

A [kiadások közül](https://github.com/szbaalint/itsMyMusic/releases) kétféle csomagot tölthetsz le.

- **Telepítő** – Indítsd el az `itsMyMusic-<verzió>-Setup.exe` fájlt, és engedélyezd a rendszergazdai hozzáférést. A Start menü parancsikonja alapból be van jelölve, és minden felhasználónál a grafikus programot indítja. Ha nincs rá szükséged, vedd ki a pipát. A következő oldalon módosíthatod a célmappát (alapból `C:\Program Files\itsMyMusic`). A telepítő létrehozza a mappát. Az alkalmazást a Windows Gépházban a telepített alkalmazások közül távolíthatod el.
- **Hordozható változat** – Töltsd le az `itsMyMusic-portable.exe` fájlt, és indítsd el telepítés nélkül.

**Ha a 0.2.1 frissítésgombja a GitHubot nyitja meg**, a korábbi 0.2.1-es kiadást használod. A javított kiadás is 0.2.1-es verziószámot kapott, ezért a program nem ajánlja fel frissítésként. Zárd be a programot, majd egyszer kézzel telepítsd a 0.2.2-es vagy újabb verziót. Ha a hordozható változatot használod, cseréld le a korábbi EXE-t. A következő frissítésnél a gomb már közvetlenül letölti a telepítőt.

## Grafikus kiadás

Az **itsMyMusic.exe** a Windows x64 grafikus változat. Az EXE tartalmazza a React felületet, és a Microsoft Edge WebView2 Runtime környezetet használja. Ha ez hiányzik, a [Microsoft oldaláról](https://developer.microsoft.com/microsoft-edge/webview2/) telepíthető. A futtatáshoz Go, Node.js és külön szerver nem szükséges.

A kezdőképernyőn válassz zenemappát, vagy nyisd meg a legutóbb megnyitott mappát. A bal oldali fa és a felső útvonal segít navigálni. A táblázat fejlécére kattintva rendezhetsz, az oszlophatárokat húzással méretezheted. Az oszlopok ikonjával beállíthatod a látható mezőket. A nézetbeállítások a program bezárásáig élnek.

### Fájlok és mappák átnevezése

A **Mappák** nézet táblázatában kattints jobb gombbal egy fájlra vagy mappára, majd válaszd az **Átnevezés** menüpontot. Írd át a nevet a sorban. Fájlnál a kiterjesztés előtti rész van kijelölve. Az **Enter** menti a módosítást, az **Esc** vagy a mezőn kívüli kattintás elveti.

A mező kiszűri a tiltott karaktereket beillesztéskor is. Ha a név már foglalt, a program hibaüzenetet ad, és mindkét elem változatlan marad.

### Beépített lejátszó

A Mappák, Találatok és a lejátszási listák nézetében dupla kattintással vagy jobb gombbal a **Lejátszás** menüponttal indíthatsz MP3-, WAV- és FLAC-fájlokat. A csak felhőben tárolt számok lejátszása adatforgalommal járhat. Ha a szám csak a Spotify-on érhető el, a zöld Spotify-ikonra kattintva, dupla kattintással, Enterrel vagy a jobb gombos **Lejátszás a Spotifyon** menüponttal indíthatod el a minilejátszóban. A kísérleti funkcióhoz Spotify Premium és a lejátszás engedélyezése szükséges. Ha a WebView2 nem támogatja a lejátszást, válaszd a **Megnyitás böngészőben** gombot. Összekapcsolt sorban a program az első lejátszható helyi változatot választja.

#### Offline BPM- és hangnemelemzés

Helyi MP3-, WAV- és FLAC-fájlokon válaszd a jobb gombos **BPM és hangnem elemzése** menüpontot. A program legfeljebb 90 másodpercet elemez a szám közepéből. Az eredmény mellett a meglévő címkék is látszanak. A hangnem Camelot-kódként és hangnévvel jelenik meg, a fájlba a hangnév kerül. A **Mentés** csak a bejelölt értékeket írja be. Párosított soron az első támogatott helyi fájl kerül elemzésre.

A címkeszerkesztő **Hiányzó BPM és hangnem elemzése** gombja az aktív szűrőnek megfelelő fájlok üres, javaslat nélküli mezőit tölti ki az előnézetben. Megszakításkor a már elkészült javaslatok megmaradnak. Mentés előtt ellenőrizd az eredményt. A becslés állandó tempójú zenéknél működik a legjobban, 65–190 BPM között keres, és bizonytalan eredménynél üresen hagyhat egy mezőt. Az elemzés nem küld hanganyagot külső szolgáltatónak.

A bal oldali panel alján látható az előadó, a cím és az elérhető beágyazott borító. A gombbal szüneteltetheted vagy folytathatod a lejátszást, a csúszkával tekerhetsz. Mappa- és listaváltás közben a zene tovább szól. Az × leállítja a zenét és bezárja a lejátszót. A lejátszó az adott fájlt ideiglenes, csak ezen a gépen elérhető címen olvassa. A lejátszó a tömörítetlen RIFF/WAV fájlokat (8, 16, 24 vagy 32 bites PCM, illetve 32 vagy 64 bites IEEE lebegőpontos hang) lejátszás közben 16 bites PCM formátumban továbbítja. Az eredeti fájl nem változik. A WAV-fájlok címkéi is elemezhetők és javíthatók.

### Lejátszási listák

Gyűjtemény megnyitása után a bal oldali panelen válthatsz a **Könyvtár** és a **Lejátszási listák** között. A **+** gombbal hozz létre listát, a nevet Enterrel vagy a pipával mentheted. A listákat név vagy legutóbbi módosítás szerint rendezheted. Kattintással a főnézetben nyithatod meg a listát. Jobb kattintásra a **Megnyitás**, **Átnevezés** és **Törlés** menüpontok jelennek meg.

Zenefájlra jobb gombbal kattintva a **Részletek** menüponttal nyithatod meg az adatlapot. A **Hozzáadás listához** menüponttal vagy az eszköztár ikonjával meglévő vagy új listát választhatsz. Több kijelölt fájlnál mindegyik szám a listára kerül. Mappa jobb gombos menüjéből a mappa és az almappái összes zenéjét hozzáadhatod, a bal oldali fában is. A listán már szereplő számok kimaradnak. Az adott listából a mínuszjellel veheted ki. A szám eltávolítása és a lista törlése érintetlenül hagyja a zenefájlokat.

A listában a Kulcs, BPM, Előadó, Cím, Album, Kiterjesztés, Hossz, Méret és Mappa oszlopok jelennek meg. Hiányzó cím esetén a fájlnév látható. A sorokat húzással rendezheted, a vonal mutatja a beillesztés helyét. Az Esc megszakítja a húzást. A sorrend listánként automatikusan mentődik.

A lista szűrője gépelés közben az előadó, a cím és az album mezőiben keres. A szavak sorrendje és a kis- és nagybetűk nem számítanak. A szűrés nem módosítja a mentett listát.

Ha kijelölsz egy számot, a többi sorban az azonos Camelot-kulcs zöld, a kompatibilis kék. Például a **8A** mellett a **7A**, **9A** és **8B** kompatibilis. A BPM a kijelölt szám tempójához képest legfeljebb 2% eltérésnél zöld, 2% fölött 5%-ig sárga, 5% fölött piros. A hiányzó és nem értelmezhető értékek színe változatlan marad.

A Home mappában található `playlists.json` fájl az elérési utakat tárolja. Az optimalizáláskor áthelyezett fájlok hivatkozásai automatikusan frissülnek. A gyűjteményen kívüli vagy külső programmal áthelyezett számokat a lista külön jelzi.

#### Számok párosítása

A kapcsolt listában a program az előadó és a cím alapján egy sorba rendezi a Spotify-számot és a hozzá illő helyi fájlokat. Hiányzó címkéknél az `Előadó - Cím` formájú fájlnevet is figyelembe veszi. A kiterjesztések mellett megjelenik a Spotify-ikon. A sor húzásakor a csoport együtt mozog, a fájlműveletek az első helyi változatra vonatkoznak.

A Spotify-számok és a párosított sorok jobb gombos menüjében a **Keresés a katalógusban** az előadó és a cím alapján a teljes beolvasott gyűjteményben keres. Az **Összekapcsolás** lehetőséggel választhatsz a lista szabad helyi fájljaiból. A közös soron a **Párosítás szerkesztése** vagy az **Összekapcsolás feloldása** érhető el. A feloldás után az adott Spotify-szám külön marad, amíg újra kézzel össze nem kapcsolod. A döntéseket a program listánként menti. A Spotify-lista cseréje vagy leválasztása törli a hozzá tartozó párosításokat.

#### Spotify-link

A megnyitott lista neve melletti szürke Spotify-ikonra kattintva elmentheted a publikus lista megosztási linkjét. A zöld ikonra kattintva a címet módosíthatod vagy a **Link törlése** gombbal eltávolíthatod. A **Beállítások → Spotify** részen kapcsolhatod össze a fiókodat böngészős engedélyezéssel. Ezután a megnyitott lista helyi és Spotify-számait együtt rendezheted. A sorrend csak az itsMyMusic alkalmazásban változik. [Beállítás, jogosultságok és hibaelhárítás](docs/spotify.md).

### Beállítások

A kezdőképernyő és a gyűjtemény fejlécében a fogaskerék nyitja meg a beállításokat. A **Mentés** után a következő letöltés már az új beállításokkal indul.

- **Language / Nyelv** – Az alapértelmezett nyelv az angol. Magyar felülethez válaszd a **Settings → Language → Magyar** lehetőséget, majd kattints a **Save** gombra. A felület azonnal átvált, és a következő indításkor is a mentett nyelvet használja.
- **Párhuzamos letöltés** – alapból négy fájl tölthető le egyszerre. A szálak száma 1 és 32 között állítható. Kikapcsolva a letöltések egymás után futnak. A beállítás az optimalizáló varázslóra és a teljes mappa letöltésére is érvényes.
- **Frissítések ellenőrzése** és **Update cím** – alapból kikapcsolva. Bekapcsolva induláskor és a beállítások mentése után a program a GitHub API-n keresztül keresi a legnagyobb stabil verziószámot. Az alapértelmezett cím https://github.com/szbaalint/itsMyMusic/releases. Csak megbízható tárolót adj meg. A Beállítások melletti felfelé mutató nyíl letölti a legújabb stabil verzió telepítőjét, ellenőrzi a méretét és a GitHub által közölt SHA-256 ellenőrzőösszeget, majd rendszergazdai jóváhagyást kér. A program csak a telepítő sikeres indítása után zárul be. A telepítés végén az **Indítás** (Enter) megnyitja a telepített programot, a **Befejezés** csak a telepítőt zárja be. A hordozható változatból indított frissítés is a telepítőt futtatja, a hordozható fájlt külön kell lecserélni.
- **Home mappa** – alapból `%APPDATA%\itsMyMusic`. A program a kiválasztott mappába menti a `settings.json` fájlt és átmásolja a legutóbbi gyűjtemény útvonalát, a mappajelöléseket és a lejátszási listákat. A régi példányok megmaradnak. Az alapértelmezett helyen lévő `home.txt` alapján mindkét kiadás megtalálja az aktív mappát.

### Naplózás

A program induláskor az EXE mellett létrehozza a `logs` mappát, ha a könyvtár írható. Az `info.log` a műveleteket, a címkementés fájlonkénti lépéseit és a futásidőket, az `error.log` a hibákat tartalmazza. A naplók újraindításkor folytatódnak, és tartalmazhatnak teljes elérési utakat. Megosztás előtt ellenőrizd a tartalmukat.

### Optimalizáció

A mappalistában és a bal oldali fában az üres kör jelzi a még nem optimalizált mappát. A körre kattintva zöld pipát tehetsz a mappához, a pipára kattintva törölheted a jelölést. A jelölés önmagában nem indít rendezést. Áthelyezéskor a célmappa és a gyűjteményen belüli hozzá tartozó legfelső mappa (általában az előadó) is pipát kap. A jelölések az adott számítógépen, felhasználónként, útvonal alapján maradnak meg a Home mappa `optimized-folders.json` fájljában.

A **Mappák** nézetben a gombok feletti szűrő gépelés közben szűkíti az aktuális mappa táblázatát. Minden szónak szerepelnie kell a névben vagy a már beolvasott zenei címkékben. A sorrend és a kis- és nagybetűk nem számítanak, szórészlet is elég. Például a `moon blu` szűrés megtalálja a `Blue Moon` mappát is. Mappaváltáskor a szöveg törlődik.

Az **Állapot** szűrőben kiválaszthatod a **Csak a felhőben** vagy a **Letöltve** állapotú sorokat. Az **Összes** a részben letöltött és az ismeretlen állapotú elemeket is megjeleníti.

Az **Optimalizált mappák szűrése** jelölőnégyzettel elrejtheted a pipás mappákat a táblázatban és a bal oldali fában. A kiemelt szűrő az aktív feltételekkel összesen elrejtett táblázatsorok számát mutatja. Ha az éppen megnyitott mappa is rejtetté válik, a legközelebbi látható szülőmappa jelenik meg. A keresés és a lejátszási listák továbbra is az egész gyűjteményt használják.

A jobb szélen lévő **Optimalizáció** gombbal indíthatod a varázslót. A jobb felső × bármelyik lépésben bezárja és elveti az előnézetet.

1. **Mappák kiválasztása** – a kijelölt mappák közvetlen fájljai szerepelnek az elemzésben. Az almappákat külön jelöld ki. A **Fájlok áttekintése** gombbal ellenőrizheted a listát. A **Következő** indítja a címkék elemzését.
2. **Címkék javítása** – a **Módosítás és tovább** menti a javasolt értékeket, majd megnyitja az újrarendezést. Az **Átugrás** mentés nélkül lép tovább. Ha nincs menthető javaslat, a **Tovább** gomb nyitja meg a következő lépést.
3. **Mappák újrarendezése** – a program újraolvassa a kiválasztott fájlok tényleges címkéit. Az **Átugrás** bezárja a varázslót áthelyezés nélkül. A **Vissza** gomb újraolvassa a címkéket és visszavisz a második lépésre. A már elmentett címkék megmaradnak.

Ha van csak felhőben lévő fájl, az elemzés előtt választhatsz a letöltés és a kihagyás között. A párhuzamos letöltések száma a Beállításokban módosítható. A jóváhagyott letöltés adatforgalommal jár, a helyi példány a későbbi lépések átugrásakor is megmaradhat. A **Leállítás** gomb vagy az **Esc** megszakítja a letöltést. Ezután a hátralévő fájlokról újra dönthetsz.

#### Címkék javítása

Az oszlopfejléc visszavonó gombja a teljes kijelölésben visszaállítja az adott mezőt a fájlokból beolvasott értékre. Ez a kézi módosításokat és az automatikus javaslatokat is elveti. A többi oszlop változatlan marad.

A **Mappák újrarendezése** lépésben a **Gyűjtőmappa** és a főmappa nevének módosításakor automatikusan frissül az előnézet. A beállítás a korábban mentett címkéket nem módosítja. Gyűjtőmódban alapértelmezés szerint a szám előadója alapján rendez, akkor is, ha már van albumcímke. Üres főmappával például `Előadó\Előadó - Cím.mp3`, a **Kislemezek** főmappával `Kislemezek\Előadó\Előadó - Cím.mp3` lesz a cél a katalógus gyökeréhez képest. A főmappa egyetlen mappanév lehet. A mező felajánlja a sikeres áthelyezések során használt főmappákat, gépeléskor pedig a gyűjtemény gyökerében már létező mappákat is. A keresés nem különbözteti meg a kis- és nagybetűket. A Home mappában lévő `main-folders.json` tárolja az előzményeket. Az új mappákat a program csak az áthelyezés elfogadásakor hozza létre.

A **Csoportosítás előadó szerint** és a **Csoportosítás album szerint** egymástól függetlenül kapcsolható. Normál rendezésnél mindkettő aktív, gyűjtőmódban az album szerinti rendezés alapból ki van kapcsolva. A kézi albumbeállítás módváltáskor megmarad. Ha mindkét csoportosítás aktív és van albumcím, gyűjtőmappával és anélkül is az album előadója határozza meg az előadómappát. Ha ez a címke hiányzik, a program a szám előadóját használja. A fájlnévben a szám teljes előadóneve marad. Ha az album szerinti csoportosítás aktív, az albumcím nélküli számok az `Unknown Album` mappába kerülnek. A mappanév nem kerül be az albumcímkébe. Mindkét csoportosítást kikapcsolva a fájlok a választott főmappába vagy a katalógus gyökerébe kerülnek.

Ha a hangnem Camelot-kódra váltható és van érvényes BPM, a fájlnév mindkettővel kiegészül, például `[10A] [135BPM] 02. Előadó - Cím.flac`. Ha valamelyik hiányzik, a fájlnév előtag nélkül készül.

A mappák és a lejátszási listák első oszlopa a **Kulcs**. Mellette a **BPM** a fájlban tárolt tempót mutatja. Hiányzó értéknél üres marad. A felismert hangnem Camelot-formátumban jelenik meg (például `Gm`, `G minor` vagy `11m` esetén `6A`). Az ismeretlen érték változatlanul látszik, a hiányzó adat üres marad. Az átváltás csak a megjelenítést érinti, a címkeszerkesztőben és az eredeti címkék között a fájlban tárolt érték érhető el. MP3-, WAV- és FLAC-fájloknál az elemző a hiányzó kulcshoz a fájlnévben önállóan szereplő Camelot-kódot javasolja (`1A`–`12A`, `1B`–`12B`). Az `Artist - Track [10A].flac` esetén a javasolt cím `Track`, a kulcs `10A`. A **Módosítás és tovább** menti az elfogadott értéket.

Az elemzés után a táblázat a fájlból olvasott értékeket és a javasolt javításokat mutatja. Ha a cím az előadó nevével és kötőjellel kezdődik, a program javasolja az ismétlődő előadó eltávolítását. Az új fájlnévben a címkejavítás átugrásakor is csak egyszer szerepel az előadó. Minden javaslat alatt szerepel a forrása. A gondolatjel azt jelenti, hogy az adott mezőhöz nincs adat. A nem támogatott és kihagyott fájloknál a fájlnév alatt látható az ok.

Például a `Pythius - Abandon [BLCKTNL012] (2014)\01. Pythius - Air Raid.flac` útvonalból a program felismerheti a sorszámot, az előadót, a címet, az albumelőadót, az albumot, a katalógusszámot és az évet. A `(2009) Super8 & Tab - Irufushi (Anjunabeats [ANJ139D])` mappából az album címe `Irufushi`, a katalógusszám `ANJ139D`.

A táblázat feletti számlálókra kattintva válthatsz az **Összes**, **Módosítandó**, **Változatlan** és **Kihagyott** fájlok között. A módosítandók között a név alapján javasolt frissítések is megjelennek. A változatlan fájloknál a program megtartaná a jelenlegi értékeket. A kihagyott sorokban a fájlnév alatt látható az ok, például a nem támogatott formátum. A szűrés nem változtatja meg a mentés körét.

Ha a címkék nem olvashatók, a program minden támogatott hangformátumnál megpróbálja a fájl- és mappanévből pótolni a hiányzó mezőket. Az így kapott javaslatok szerkeszthetők. Ha a meglévő címkék mentéskor sem ellenőrizhetők, a program hibát jelez, és nem ír a fájlba. Az `Előadó - Előadó - Album - 04 Cím.wav` névből az album és a sorszám is felismerhető.

A `0` sorszámot és a `0000` évet a program hiányzónak tekinti, és javaslatot adhat helyettük. Az olyan sorszámot, mint a bakelitlemezeknél használt `A1`, megtartja. Ezt kézzel írhatod át.

A becslés tévedhet, ezért mentés előtt ellenőrizd a kiemelt értékeket. A **Módosítás és tovább** az összes menthető javaslatot beírja a zenefájlok címkéibe. A fájlnevek és az útvonalak változatlanok maradnak. A **Vissza** és az × mentés nélkül hagyja el az előnézetet.

A táblázat mappánként váltakozó színnel csoportosítja a fájlokat. A mappanév alatt látszik a fájlnév, a mappanév fölé húzva az egeret a teljes útvonal is olvasható. Az Egyebek oszlop a formátumot és a fájlméretet mutatja.

A táblázatban dupla kattintással szerkesztheted a sorszámot, előadót, címet, albumelőadót, albumot, évet, katalógusszámot és zenei kulcsot. Az **Enter** vagy a cellából való kikattintás frissíti az előnézetet, az **Esc** elveti az aktuális bevitelt. A cella visszavonás gombja a fájl eredeti értékét állítja vissza kézi módosítás és automatikus javaslat esetén is. A korábban üres mezőből a javaslat törölhető, de meglévő címkét nem lehet üresre írni.

A program közvetlenül a fájlokban módosítja a címkéket, egyszerre legfeljebb két fájlban. Ellenőrzi a fájlokat írás előtt, majd visszaolvassa az eredményt. **Nem készül biztonsági másolat**, így megszakítás vagy íráshiba esetén a fájl sérülhet, az eredeti állapot nem áll automatikusan vissza. Hibánál a többi fájl feldolgozása folytatódik, és a végén látható, mely fájlokat nem sikerült menteni. A már mentett módosítások nem vonhatók vissza az alkalmazásban.

A grafikus kiadás a [go-taglib](https://github.com/sentriz/go-taglib) v0.10.4 könyvtárat használja a beágyazott TagLib 2.1.1 és a [wazero](https://github.com/tetratelabs/wazero) futtatókörnyezet segítségével. A licencek a [licenses](licenses/) mappában találhatók.

#### Mappák újrarendezése

A harmadik lépésben ellenőrizd a tervezett mappafát és az eredeti útvonalakat. A **Változatlanul marad** listán látható a kihagyás oka. Az **Átugrás** elveti a rendezési tervet. Csak az **Elfogadás és áthelyezés** hoz létre mappákat és mozgatja át az előnézetben felsorolt fájlokat.

A cél a megnyitott gyűjtemény gyökeréhez viszonyított `Albumelőadó\[Katalógusszám] Album (Év)\01. Előadó - Cím.kiterjesztés`. Ha nincs külön felismerhető albumelőadó, a címkejavítás a szám előadóját javasolja albumelőadónak. Hiányzó album esetén az alapértelmezett cél például `Zyce\Unknown Album\Zyce - Spirits.mp3`. Év nélkül az albummappa nevéből elmarad az év és a zárójel, például `Pythius\[BLCKTNL012] Abandon\01. Pythius - Air Raid.flac`. Sorszám nélkül a fájlnév `Előadó - Cím.kiterjesztés`. A katalógusszám körül egy pár szögletes zárójel szerepel akkor is, ha a címke már tartalmazza. Katalógusszám nélkül a szögletes zárójel is elmarad. A tiltott karakterek helyére teljes szélességű megfelelőjük kerül, például `Re：Transmissions`. A mappanevek végéről elmarad a pont és a szóköz, mert a Windows nem engedi meg őket. A `Fred again..` számai így a `Fred again` mappába kerülnek, a címke és a fájlnév nem változik.

A nem támogatott fájlokat (például borítót, PDF-et vagy szövegfájlt) a program az eredeti nevükön helyezi át a forrásmappából az azonosított célmappába. Ha több cél is szóba jön, az előnézetben forrásmappánként kiválaszthatod a kísérőfájlok célmappáját. Egyértelmű vagy kiválasztott cél hiányában a kísérőfájlok a helyükön maradnak.

Ha több kijelölt fájlnak ugyanaz lenne a célmappája és a fájlneve, a program összehasonlítja a méretüket és a teljes fájl SHA-256 ellenőrzőösszegét. Az azonos példányokból csak egy kerül a célfába. Eltérő tartalom esetén külön ablakban dönthetsz. A **Belehallgatás** gombbal összehasonlíthatod a lejátszó által támogatott változatokat.

- Ha csak egy változatot tartasz meg, a többi forrásfájl a Lomtárba kerül az összes sikeres áthelyezés után. Ugyanez történik a felesleges azonos példányokkal.
- Ha mindegyiket megtartod, külön fájlneveket adhatsz meg az eredeti kiterjesztéssel.
- A **Művelet megszakítása** bezárja a varázslót mozgatás és törlés nélkül. Az előző lépésben már mentett címkék megmaradnak.

A **Tovább az előnézethez** gomb után ellenőrizheted az új neveket és a törlendő forrásokat. A célmappa vagy a csoportosítás módosításakor a program megőrzi a korábbi választásokat és fájlneveket. Csak az új vagy megváltozott ütközésekről kell újra döntened, például ha az új mappában már foglalt a megadott név.

Az előadó vagy számcím nélküli zenék, a már foglalt célútvonalú, továbbra is csak felhőben lévő és ismeretlen elérhetőségű fájlok a helyükön maradnak. A címkék és a fájlok tartalma nem változik. A program nem ír felül meglévő fájlt. Az áthelyezések után törli a kiürült forrásmappákat, ha azokból ténylegesen mozgatott fájlt. A gyűjtemény gyökere, valamint a rejtett fájlt vagy almappát tartalmazó könyvtárak megmaradnak. Elfogadáskor a teljes tervet újra ellenőrzi. Ha mozgatás közben hiba történik, a művelet leáll, a már áthelyezett fájlok az új helyükön maradnak. A program jelzi a darabszámot és a hibát, majd újraolvassa a gyűjteményt. Ha a program áthelyezés közben váratlanul leáll, a következő gyűjtemény megnyitásakor frissíti a már áthelyezett számok hivatkozásait a lejátszási listákban és pótolja a mappajelöléseket. A többi fájl a helyén marad, ezekhez új előnézetet indíthatsz. Sikeres áthelyezés után az első új albummappa nyílik meg. Ha minden célmappa létezett már, az első áthelyezett fájl mappája nyílik meg.

### Böngészés és részletek

- A fájllistában és a találatok között **Ctrl + kattintással** egyenként adhatsz elemeket a kijelöléshez vagy vehetsz ki belőle, **Shift + kattintással** tartományt jelölhetsz ki. Fájlok és mappák együtt nem jelölhetők ki. Jobb kattintással a kijelölt mappák egyikén a teljes csoportra érvényes menü nyílik meg. Ilyenkor a két megnyitási lehetőség inaktív, az **Optimalizálás** az összes kijelölt mappát bejelöli a varázslóban. Egy másik mappán jobb kattintva csak arra a mappára érvényes a menü.
- Jobb kattintásra a mappafában, a fájllistában és a felső útvonalon megjelenik a mappa helyi menüje. A **Megnyitás** az alkalmazásban, a **Megnyitás Böngészőben** a Windows Fájlkezelőben nyitja meg a mappát. Az **Optimalizálás** újraindítja a varázslót a választott mappával.
- A **Törlés** a teljes kijelölésre vonatkozik. Ha minden mappa üres, azonnal a Lomtárba kerülnek. Ha van köztük nem üres, egyetlen megerősítés szükséges a teljes csoport Lomtárba helyezéséhez. Elutasításkor minden mappa megmarad. A gyűjtemény gyökérmappája védett.

- Az **S** a keresőbe lép. A kereső minden beírt szót megkeres ugyanannak az elemnek a nevében vagy már beolvasott címkéiben, tetszőleges sorrendben. A `hedflux loud` keresés például megtalálja a `01. Hedflux - Music Is My Weapon (Far Too Loud Remix).mp3` fájlt. A találatok gépelés közben frissülnek. A **Tab** vált a megnyitott fülek között. Az Enter mappatalálatnál megnyitja a mappát, fájltalálatnál a fájl mappájába ugrik.
- A **Részletek** fül a fájl jobb gombos menüjéből vagy a varázsló áttekintő listájában dupla kattintással nyitható meg. Új fájl megnyitása lecseréli az adatlapot. Az Esc vagy az × bezárja. A csak felhőben lévő fájl teljes tartalmát beolvassa, ami adatforgalommal jár. A szolgáltató kezeli a helyi példány tárolását.
- Az adatlapon a fájladatok mellett a támogatott formátumok olvasható címkéi, az eredeti mezőnevek, az MP3 első MPEG-hangkeretének, a WAV fejlécének és a FLAC STREAMINFO blokkjának adatai jelennek meg. A beágyazott borító a fejlécben látható. A **Mappa megnyitása** gomb a fájl mappáját nyitja meg a Windows Fájlkezelőben. A Részletek fülön a fájlnév másik nézetre váltás után is látható.
- A Találatok fül Mappa oszlopa a teljes befoglaló mappát mutatja, például `D:\Zene\Jazz\Album`. Hosszú útvonalnál vidd az egeret a cellára, vagy szélesítsd ki az oszlopot.
- Az Állapot oszlop a Windows által jelzett elérhetőséget mutatja. A mappák állapota az almappák fájljait is összesíti. A **Részben letöltve** helyi és felhős fájlok vegyes jelenlétét jelzi. Az üres mappáknál a Windows mappaattribútumai számítanak. A Letöltve állapotú zenefájlok részleteit a program az aktuális mappában vagy a keresés találatai között automatikusan beolvassa. A Csak a felhőben állapot a hiányosan letöltött fájlokat is magában foglalja. Az Ismeretlen állapotú és a felhőben lévő fájloknál csak kézzel kérhető a beolvasás. Külső változtatások után a könyvtár frissítésével újra lekérheted az állapotot. A szolgáltató által helyi fájlként feltüntetett távoli fájloknál a Windows jelzései félrevezetők lehetnek.
- A **Letöltés** (**I**) a kijelölt zenefájl, az **Összes letöltése** (**Shift+I**) az aktuális mappa támogatott zenefájljainak letöltését és címkeolvasását indítja el. A **Leállítás** a folyamatban lévő letöltést is megszakítja. A frissítés újraolvassa a katalógust, és törli a memóriában tárolt címkéket.
- A **Címkék** gomb (**M**) kapcsolja a zenei oszlopokat. A billentyűzet ikon megmutatja a többi gyorsbillentyűt.

### A grafikus változat fordítása Windows x64 gépen

Go 1.24 és Node.js 20.19 vagy újabb verzióval a projekt gyökeréből futtasd az alábbi parancsokat.

```powershell
npm --prefix frontend ci
npm --prefix frontend run build
go build -buildvcs=false -tags "desktop,production" -trimpath -ldflags="-s -w -H windowsgui" -o itsMyMusic.exe .
```

## Automatikus Windows-kiadások

A verziót a gyökérben lévő [manifest.MF](manifest.MF) adja meg `version=0.1.1` formában. A verzió emeléséhez ezt a fájlt módosítsd. A fordító az EXE-be beágyazza a verziót, amelyet az ablak címsorában ellenőrizhetsz.

A GitHub Actions a `main` ágra küldött commitokhoz külön kiadásokat készít. Az első feltöltéskor az ág aktuális állapotát fordítja le. Később több commit együttes feltöltésekor a főág első szülő szerinti történetét követi, így egy merge egy kiadást eredményez. A címke a verziót és a commit rövid azonosítóját tartalmazza. Az azonos verziószámú kiadások közös változáslistáját a [változásnapló](changelog.md) megfelelő szakasza adja. A hordozható változat neve minden kiadásban `itsMyMusic-portable.exe`. A telepítő neve például `itsMyMusic-0.1.1-Setup.exe`.
