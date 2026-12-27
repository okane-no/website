---
cover: ../../assets/blog/altinn-messages-many-companies.webp
coverAlt: 'Brev fra tre virksomheter samles i én innboks.'
title: 'Altinn-meldinger for mange selskaper: slik slipper dere å logge inn i hver innboks'
seoTitle: 'Hent Altinn-meldinger for flere selskaper automatisk'
description: 'Regnskapsbyråer, inkassoselskaper og konsern får brev fra etatene i én Altinn-innboks per selskap. Slik henter dere meldingene automatisk og leverer dem der dere jobber.'
date: 2026-11-04
tag: 'Altinn'
cta:
  text: 'Se hvordan Altinn Meldinger virker'
  href: '/integrations/altinn/correspondence'
---

Skatteetaten, Nav, Brønnøysundregistrene og kommunene sender vedtak, varsler og purringer til virksomheter gjennom Altinn. Hvert selskap har sin egen innboks. Med de riktige rollene kan dere se innboksen til selskapene dere representerer, men dere må velge ett selskap om gangen. Fører dere hundre selskaper, er det hundre innbokser å følge med på.

## Hvorfor brev blir liggende

- **Varslene går til feil person.** Altinn varsler på e-post eller SMS til kontaktopplysningene som er registrert for selskapet. Det er ofte daglig leder hos kunden, som ikke vet hva brevet betyr.
- **Ingen eier innboksen.** Når alle kan logge inn, er det ingen som har ansvaret for å gjøre det.
- **Fristene står i brevet.** Et varsel om tvangsmulkt eller et vedtak med klagefrist må leses i tide for at noen skal rekke å handle.

## Hva en integrasjon gjør

En integrasjon mot Altinn henter meldingene for alle selskapene automatisk, og leverer dem der dere allerede jobber:

| Leveres til | Hvordan |
|---|---|
| Arkiv eller saksbehandlingssystem | Gjennom systemets API, med selskap og avsender på hver melding. |
| SharePoint eller filområde | Sortert i mapper etter selskap og avsender. |
| E-post | Til rett saksbehandler eller en felles postkasse, etter regler dere setter. |
| Egne systemer | Gjennom et API laget for dere. |

## Systembruker: én godkjenning per selskap

Integrasjonen henter meldingene som en systembruker. En person som forvalter selskapets tilganger i Altinn, godkjenner forespørselen én gang. Deretter kan systemet hente meldingene for selskapet gjennom Maskinporten, med akkurat de tilgangene som er godkjent. Godkjenningen kan trekkes tilbake i Altinn når som helst.

For et regnskapsbyrå betyr det én godkjenning fra hver kunde, og etter det kommer meldingene av seg selv.

## Uleste til noen har lest dem

Et vanlig spørsmål er om meldingene blir markert som lest i Altinn når et system henter dem. Det bør de ikke bli. Står de som uleste til noen faktisk har åpnet dem, er det fortsatt lett å se i Altinn hva som er nytt. Vil dere at avsenderen skal se at meldingen er mottatt, kan det slås på for de avsenderne der det er nyttig.

## Slik gjør Altinn Meldinger det

[Altinn Meldinger](/integrations/altinn/correspondence) henter meldinger og vedlegg for alle selskapene dere har ansvar for, leverer dem i arkivet, saksbehandlingssystemet, SharePoint eller e-posten, og gir hver melding en historikk: når den kom, hvor den ble levert og hvem som har åpnet den. Skal dere også sende inn skjema til Altinn, gjør [Brage](/agents/brage) det med den samme systembrukeren.
