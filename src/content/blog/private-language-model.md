---
cover: ../../assets/blog/private-language-model.webp
coverAlt: 'En hengelås mellom en skytjeneste og lokale servere.'
title: 'Privat språkmodell i Azure eller på egne servere?'
description: 'Hva bør dere avklare før dere kobler en språkmodell til interne dokumenter? Vi ser på drift, tilgang og hvordan dere kan teste med egne eksempler.'
date: 2026-11-20
tag: 'Språkmodeller'
cta:
  text: 'Fortell hva dere vil automatisere'
  href: '/agents/form'
---

En ansatt vil finne oppsigelsesfristen i en kundeavtale. For å svare trenger agenten tilgang til avtalen og eventuelle tillegg. Hvilke deler av dokumentene får språkmodellen se, og hvor blir teksten behandlet?

Når vi setter opp [Brage på egne dokumenter](/agents/brage/private-ai), går vi gjennom hele veien fra spørsmålet til svaret sammen med fagfolkene og IT-avdelingen.

## I deres eget Azure-miljø

Bruker dere allerede Azure, kan dere koble Brage til et endepunkt dere har avtale om, for eksempel gjennom Microsoft Foundry. Da kan IT-avdelingen ta utgangspunkt i oppsettet dere allerede har for drift og tilgang.

Be IT-avdelingen vise hvilken modell og utrulling dere skal bruke. Sjekk hvor forespørslene behandles, hva som logges, og hvilke vilkår som gjelder for bruk av innholdet.

## På egne servere

Dere kan også kjøre en åpen språkmodell på egen maskinvare. Da må noen ha ansvar for kapasitet, oppdateringer og overvåking. Ta med både søket i dokumentene og selve språkmodellen når dere planlegger driften.

Test med en typisk arbeidsdag i tankene. Hvor mange stiller spørsmål samtidig? Hvor lange er dokumentene, og hvor lenge kan en saksbehandler vente på svar?

## Prøv med en avtale dere kjenner

Bruk en anonymisert avtale og et tillegg som endrer oppsigelsesfristen. Still det samme spørsmålet i tre situasjoner.

1. **Den ansatte har tilgang til begge dokumentene.** Sjekk at svaret viser til den nye fristen og riktig avsnitt i tillegget.
2. **Den ansatte mangler tilgang til avtalen.** Kontroller at verken svaret eller kildevisningen røper innholdet.
3. **Fristen mangler i dokumentene.** Se om agenten sier fra om at den mangler grunnlag for å svare.

I [Brage](/agents/brage) kan vi bytte språkmodell. Når dere vurderer en ny modell, kan dere bruke de samme eksemplene til å sammenligne svar, kildehenvisninger og ventetid.
