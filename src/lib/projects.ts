import brage from '~/assets/produkter/brage/skjema.webp';
import borderly from '~/assets/prosjekter/borderly.webp';
import ems from '~/assets/prosjekter/peakpower/ems.webp';
import foreningskassa from '~/assets/prosjekter/foreningskassa.webp';

export const products = [
  {
    name: 'Brage',
    area: 'Rapportering til Altinn',
    id: 'brage',
    image: brage,
    alt: 'Aksjekapital og aksjer i Brage, med agentens oppsummering ved siden av skjemaet.',
    text: 'Brage fyller ut Altinn-skjemaer fra virksomhetens egne dokumenter. Saksbehandleren kan se hvor hvert tall kommer fra og godkjenne skjemaet før innsending.',
    href: '/agents/brage',
  },
  {
    name: 'Borderly',
    area: 'Transport og toll',
    id: 'borderly',
    image: borderly,
    alt: 'Borderly viser en planlagt grensepassering på Svinesund og de fire sendingene i manifestet.',
    text: 'Transportører og speditører samler opplysninger om kjøretøy og sendinger i ett manifest. De kan sende inn opplysningene til Tolletaten via Digitoll og følge status frem til grensepassering.',
  },
  {
    name: 'Peakpower EMS',
    area: 'Energi og lading',
    id: 'peakpower-ems',
    image: ems,
    alt: 'Simulert lading på Depot Øst i Peakpower EMS. Grafen viser planlagt lading og effektuttak mot nettgrensen.',
    text: 'Kan alle kjøretøyene på depotet lades i løpet av natten? Peakpower EMS beregner ladebehovet og nødvendig batterikapasitet. I simuleringen kan dere følge strømforbruket time for time og se når batteriet avlaster nettet.',
  },
  {
    name: 'Foreningskassa',
    area: 'Medlemskontingent',
    id: 'foreningskassa',
    image: foreningskassa,
    alt: 'Foreningskassa viser hvor mye av medlemskontingenten som er betalt, og hvor mye som gjenstår.',
    text: 'Kassereren kan sende kontingentkrav til hele foreningen i én omgang. Foreningskassa kobler innbetalinger med KID til riktig faktura og sender påminnelser til dem som ikke har betalt.',
  },
];
