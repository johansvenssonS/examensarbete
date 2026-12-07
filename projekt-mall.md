# [Projektnamn]

**Namn:** Johan Svensson
**Repo/demo:** https://github.com/johansvenssonS/examensarbete

> Den här mallen är din projektplan, din dokumentation och det du lämnar in. Fyll i Om projektet, Avgränsning och Planering först och stäm av med handledaren innan du börjar bygga. Fyll i resten under arbetets gång. Lägg filen i repot som README. Ta bort frågorna innan inlämning.

## Om projektet

- Vad är det du bygger? Beskriv det i två eller tre meningar.
  - En plattform för att ta emot, bearbeta och visa kameraströmmar: en Go-backend med GStreamer-pipelines och en webbaserad kontrollpanel i React. Förhoppningsvis även röra vidd objektidentifering utav video-strömmen.

- Vilket problem löser det, och för vem?
  - Främst vill jag bekanta mig med hur arbetar med kameraströmmar och hanterar det, samt även att lära sig ett nytt språk (Golang), dels för jag har eget intresse men också för att komma in i de metoder som används där jag ska praktisera.

## Avgränsning

- Vad måste lösningen kunna göra för att räknas som klar?
  - Ett fullstack flöde där man kan komma åt och se en live kameraström som har bearbetats i systemet.
- Vad vore bra att ha om tiden räcker?
  - Objektidentifiering i någon form.
  - Skaffa fram riktig hårdvara(kamera) som det kan köras på, tänkte under utveckling att man använder mobilen som kamera.
- Vad ingår inte i projektet?
  - Säkerhet och optimering aspekter är inte i fokus i förstahand.
  - Användarhantering?

- Hur testar du att lösningen fungerar?
  - tester, tänker att jag komma försöka få upp en ci flöde tidigt för att hålla koll på kvalite på kod, speciellt GO koden då den är rätt ny för mig.

## Planering och arbetssätt

- Vilka delmål har du, och när ska de vara klara?
  1. Vecka 1: Miljön uppsatt (Go, GStreamer, go-gst).
  2. Vecka 2–3: Samma pipeline i Go som tar emot strömmen och lägger på en enkel bearbetning.
  3. Vecka 3–4: Strömmen skickas till webbläsaren (MJPEG) och visas i en React-app, plus ett enkelt API för t.ex. snapshot. **Här är projektet "klart" enligt avgränsningen.**
  4. Vecka 5 och framåt (bra att ha): rörelsedetektering, därefter objektidentifiering och byte till riktig kamera.

- Hur arbetade du (t.ex. Kanban, iterationer)? Varför passar det projektet?
  - Jag arbetade med Kanban på en enkel tavla (Att göra / Pågår / Klart). Det passar eftersom jag arbetar ensam och mycket är nytt för mig: det är svårt att i förväg veta hur lång tid en uppgift tar, och med Kanban kan jag ta nästa viktigaste uppgift utan att låsa mig vid sprintar. Delmålen ovan fungerar som kontrollpunkter där jag stämmer av att jag ligger i fas.

- Vilka AI-verktyg använde du, och till vad?
  - Claude: för att förstå nya koncept (GStreamer-pipelines, bindningar via cgo, strömningsprotokoll), resonera kring arkitektur och val av teknik, och som hjälp vid felsökning.

## Teknik och arkitektur

- Vilka tekniker använde du, och varför valde du just dem?
- Hur hänger delarna ihop? En enkel figur hjälper.
- Vilka delar var svårast, och hur löste du dem?

## Kom igång

- Vad behövs för att köra projektet?
- Hur installerar och startar man det, steg för steg?

## Resultat

- Vad blev klart, jämfört med avgränsningen?
- Vad blev inte klart, och varför?

## Reflektion

- Vad gick bra och vad gick mindre bra?
- Vad skulle du göra annorlunda nästa gång?
- Ge konkreta exempel: vad hände, varför, och vad tar du med dig?

## Källor

- Dokumentation, guider och annat du har använt.

## Logg

| Datum | Vad jag gjorde | Problem eller beslut |
| ----- | -------------- | -------------------- |
|       |                |                      |
