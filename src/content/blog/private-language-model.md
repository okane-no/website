---
title: 'Privat språkmodell: Microsoft Foundry eller NAIP?'
description: 'To måter å bruke språkmodeller på uten at dokumentene havner i en åpen KI-tjeneste: i deres egen Azure med Microsoft Foundry, eller hos en norsk leverandør med NAIP.'
date: 2026-11-30
tag: 'Språkmodeller'
cta:
  text: 'Fortell hva dere vil automatisere'
  href: '/agents/form'
---

Ansatte limer allerede inn avtaler, protokoller og kundebrev i ChatGPT for å få et svar raskt. Det IT-sjefen og personvernombudet spør om da, er hvor dokumentene havner, hvem som kan lese dem, og hvilke lover som gjelder. En privat språkmodell er svaret på de spørsmålene.

## Hva betyr privat?

At modellen kjører et sted dere kontrollerer, under en avtale dere har lest. I praksis betyr det fire ting:

| Krav | Hva det betyr |
|---|---|
| Dataene trener ikke modellen | Spørsmål, dokumenter og svar brukes ikke til å forbedre modellen for andre. |
| Dere vet hvor den kjører | Landet eller regionen står i avtalen dere har signert. |
| Tilgangen er deres | Det er dere som bestemmer hvem som kan bruke modellen, og den kobles til tilgangene dere allerede har. |
| Lovverket er kjent | Det er klart hvilke lover leverandøren er underlagt, og hva det betyr for dataene. |

To tjenester oppfyller dette på hver sin måte, og agentene våre kan kjøre på begge.

## Microsoft Foundry: i deres egen Azure

Microsoft Foundry er Microsofts plattform for språkmodeller i Azure. Dere setter opp modellene i deres eget Azure-abonnement, både GPT-modellene og åpne modeller, og bruker dem gjennom et API som bare deres systemer har tilgang til.

- **Under avtalen dere allerede har.** Foundry faktureres over Azure, så de fleste som har Microsoft 365 og Azure fra før, trenger ingen ny leverandøravtale.
- **Dere velger region.** Modellene kjører i regionen dere setter dem opp i, og med en utrulling i EU-datasonen blir behandlingen innenfor EU.
- **Dataene trener ikke modellene.** Spørsmål og svar brukes ikke til å trene modeller og deles ikke med OpenAI.
- **Tilgang med Entra ID.** Den samme påloggingen og de samme gruppene som resten av Microsoft-miljøet, og privat nettverk når dere vil det.

Foundry passer når dokumentene allerede ligger i Microsoft 365, når IT vil ha alt i samme leietaker, og når dere trenger de største modellene.

## NAIP: norsk fra ende til ende

[NAIP](/services/naip), Norwegian AI Platform, er vår egen plattform for språkmodeller. Den gir det samme OpenAI-kompatible API-et, men hvert ledd er norsk: selskapet dere signerer med, datasenteret, maskinvaren, modellene og folkene som drifter dem.

- **Bare norsk lov.** Leverandøren er et norsk aksjeselskap med norske eiere, og databehandleravtalen er skrevet på norsk.
- **Ingen kall ut av landet.** Modellene kjører på våre servere i Norge, og en forespørsel sendes aldri videre til en utenlandsk KI-tjeneste.
- **Laget for norsk.** En kort liste åpne modeller, valgt og testet på bokmål og nynorsk, blant annet Borealis fra Nasjonalbiblioteket.
- **Ingen lagring av innhold.** Loggen har bare nøkkel, modell, tid og antall tokens. Prisene er i kroner.

NAIP passer når dataene ikke skal være underlagt utenlandsk lov, som i offentlig sektor, helse, bank, forsikring og inkasso, og når dere vil ha én norsk leverandør å forholde dere til.

## Side om side

| | Microsoft Foundry | NAIP |
|---|---|---|
| Hvor modellen kjører | I deres Azure, i regionen dere velger | På servere i Norge |
| Leverandør | Microsoft | Okane, et norsk selskap |
| Lovverk | Microsoft-avtalen, med et amerikansk morselskap | Bare norsk lov |
| Modeller | GPT-modeller og åpne modeller | Åpne modeller testet på norsk |
| Tilgang | Entra ID i deres leietaker | API-nøkler med kvote per team |
| Fakturering | Over Azure-avtalen | I kroner fra Okane |

## Agentene våre kan kjøre på begge

For [Brage](/agents/brage), [Agnes](/agents/agnes) og [Henry](/agents/henry) er språkmodellen en innstilling. Dere kan starte på Foundry og flytte til NAIP, eller motsatt, uten at agenten må bygges på nytt. Vil dere ha alt i eget hus, kan agentene også kjøre på en åpen modell på deres egne servere.

## Slik velger dere

Tre spørsmål avgjør det meste:

1. **Hvor ligger dokumentene i dag?** Ligger de i Microsoft 365, er Foundry den korteste veien.
2. **Har dere krav om norsk jurisdiksjon?** Da er det NAIP.
3. **Trenger oppgaven de største modellene?** Lange og sammensatte dokumenter kan kreve det, og da peker det mot Foundry.

I arbeidsmøtet før vi bygger en agent, går vi gjennom dette sammen med IT og personvernombudet, og anbefaler det som passer oppgaven.
