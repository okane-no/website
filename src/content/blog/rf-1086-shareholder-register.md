---
cover: ../../assets/blog/rf-1086-shareholder-register.webp
coverAlt: 'En åpen aksjeeierbok med oversikt over eierandeler og et kontrollert skjema.'
title: 'Aksjonærregisteroppgaven for 2026: slik fyller dere den ut fra dokumentene dere har'
seoTitle: 'Aksjonærregisteroppgaven 2026 (RF-1086) – slik gjør dere'
description: 'Fristen er 31. januar 2027. Hva RF-1086 spør om, hvilke dokumenter tallene kommer fra, feilene som går igjen, og hvordan et system kan sende den inn for dere.'
date: 2026-11-27
tag: 'Altinn-skjema'
cta:
  text: 'Se hvordan Brage fyller ut aksjonærregisteroppgaven'
  href: '/agents/brage'
---

Alle aksjeselskaper skal sende inn aksjonærregisteroppgaven (RF-1086) til Skatteetaten hvert år, også når ingenting har endret seg. Oppgaven for 2026 har frist 31. januar 2027. Den tar tid, fordi tallene ligger spredt i protokoller, avtaler og vedtak fra hele året.

## Hva oppgaven spør om

| Del | Hva som skal oppgis |
|---|---|
| Selskapet | Organisasjonsnummer, aksjekapital og antall aksjer ved inngangen og utgangen av året. |
| Aksjonærene | Hvem som eide aksjene, med fødselsnummer eller organisasjonsnummer, og hvor mange de eide 1. januar og 31. desember. |
| Endringer | Kjøp, salg, arv, gave, emisjon, splitt og spleis i løpet av året, med dato og pris. |
| Utbytte | Vedtatt utbytte, dato for vedtaket og beløp per aksje. |

Hver aksjonær får et eget underskjema. Har selskapet mange aksjonærer, er det her timene går.

## Hvor tallene kommer fra

De fleste svarene står allerede i dokumenter selskapet har:

- **Fjorårets oppgave** gir aksjonærene og antall aksjer ved inngangen av året.
- **Avtaler om aksjeoverdragelse** gir kjøper, selger, antall aksjer, dato og pris.
- **Protokoller fra generalforsamlingen** gir vedtak om utbytte, emisjon og endringer i aksjekapitalen.
- **Aksjeeierboken** skal stemme med alt dette, og er ofte det første som avslører en feil.

## Feilene som går igjen

1. **Aksjene går ikke opp.** Antall aksjer ved inngangen av året, pluss og minus endringene, skal gi antallet ved utgangen. Når en overdragelse mangler, stemmer ikke regnestykket.
2. **Feil dato på overdragelser.** Datoen som skal oppgis, er når aksjene skiftet eier. En avtale som er signert i desember og gjennomført i januar, hører til året den ble gjennomført.
3. **Utbytte til feil aksjonærer.** Utbyttet skal fordeles på dem som eide aksjene da det ble vedtatt. Har aksjer skiftet eier etter vedtaket, må det komme tydelig fram.
4. **Glemte selskaper.** Holdingselskaper og selskaper uten aktivitet skal også levere. De er lette å glemme for den som fører mange selskaper.

## Innsending med systembruker

Oppgaven kan fylles ut i Altinn, eller sendes inn fra et system gjennom Skatteetatens API. Da gir selskapet systemet en systembruker i Altinn: en person som forvalter selskapets tilganger, godkjenner én gang, og systemet kan deretter sende inn akkurat denne tjenesten på selskapets vegne. Godkjenningen kan trekkes tilbake når som helst.

For den som fører mange selskaper, betyr det at oppgavene kan fylles ut og sendes inn uten at noen logger inn i Altinn for hvert selskap.

## Slik gjør Brage det

[Brage](/agents/brage) leser protokollene, avtalene og fjorårets oppgave, fyller ut feltene og viser hvilket dokument hvert tall kommer fra. Den sjekker at aksjene går opp før noen godkjenner, og lar feltene stå tomme der den ikke finner belegg. En saksbehandler går gjennom utkastet og godkjenner, og Brage sender inn med systembruker og viser kvitteringen fra Skatteetaten.

Har dere mange selskaper og mange aksjonærer, er det nå i desember det lønner seg å komme i gang.
