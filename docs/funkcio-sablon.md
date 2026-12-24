# Új funkció megadása

Kisebb változtatáshoz elég a cél, egy konkrét példa és az, hogy mi maradjon érintetlen. Több lépésnél az alábbi vázlat másolható.

- **Cél** – Mit szeretnék elérni felhasználóként?
- **Hely és indítás** – Melyik nézetben, milyen műveletre induljon?
- **Hatókör** – Mely mappákra, almappákra és fájltípusokra vonatkozzon?
- **Szabály és példa** – Milyen bemenethez milyen eredményt várok?
- **Kivételek** – Mi történjen üres mappával, hiányzó címkével, felhős fájllal vagy névütközéssel?
- **Korlátok** – Mit változtathat meg a program? Mi maradjon későbbre?
- **Akkor kész, ha…** – Két-három megfigyelhető eredmény.

## Példa a harmadik lépés első szabályára

A második lépés Következő gombjára a program keresse meg a hiányzó előadókat a kijelölt mappák közvetlenül bennük lévő, helyben elérhető MP3-fájljainál. Az almappák csak külön kijelöléssel kerüljenek be.

Ha az előadó üres és a fájlnév „Ella Fitzgerald - Misty.mp3”, a javasolt előadó „Ella Fitzgerald”. Ha az előadó már ki van töltve, ne legyen javaslat. Ha a név nem értelmezhető egyértelműen, a sor kapjon „Kézi ellenőrzés” jelzést.

A harmadik lépésben látszódjon a fájl, a jelenlegi érték, a javaslat és az indok. Nulla találatnál legyen egyértelmű visszajelzés. A felhős fájlok kimaradnak, a kihagyott fájlok száma jelenjen meg. Ebben a körben fájlmódosítás és letöltés nem történhet.
