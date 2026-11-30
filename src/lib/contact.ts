// Every lead reaches us as an email to this address. The mailto links carry a subject and a few
// prompts in the body, so the reader knows what to write.
export const EMAIL = 'hei@okane.no';

export function mailto(subject: string, prompts: string[] = []) {
  const params = [`subject=${encodeURIComponent(subject)}`];
  if (prompts.length) params.push(`body=${encodeURIComponent(prompts.join('\r\n') + '\r\n')}`);
  return `mailto:${EMAIL}?${params.join('&')}`;
}

// The prompts for each kind of request
export const prompts = {
  project: ['Hva vil dere bygge?', 'Når trenger dere det?', 'Omtrentlig budsjett (valgfritt):'],
  brageStart: ['Hvilke skjema sender dere inn i dag?', 'Hvor ligger dokumentene (SharePoint, filområde)?', 'Hvor mange selskaper?'],
  brageQa: ['Hvor ligger dokumentene (SharePoint, filområde)?', 'Hvor skal språkmodellen kjøre (egne servere, egen sky, OpenAI)?', 'Omtrent hvor mange skal bruke Brage?'],
  brageDemo:['Hvilke skjema sender dere inn i dag?', 'Når passer det med en demo?'],
  altinn: ['Hva vil dere hente fra eller sende til Altinn?', 'Hvilke systemer skal det kobles til?', 'Når trenger dere det?'],
  agent: ['Hvilket arbeid vil dere automatisere?', 'Hvor ligger dokumentene og dataene som trengs?', 'Hvor skal språkmodellen kjøre (NAIP, egne servere, annet)?'],
  agnesDemo: ['Hva slags virksomhet er dere (regnskap, revisjon, advokat, eiendom, finans)?', 'Omtrent hvor mange kunder følger dere opp?', 'Når passer det med en demo?'],
  henryDemo: ['Hvilket selskap selger dere for?', 'Hvor mange rådgivere er dere?', 'Når passer det med en demo?'],
  naip: ['Hva skal dere bygge på NAIP?', 'Hvilke modeller bruker dere i dag?', 'Omtrent hvor mye trafikk (forespørsler eller tokens per måned)?'],
};

// Microsoft 365 pages behind /your-agent. Empty until they are created; the page then falls back to email.
// FORMS_EMBED_URL is the src of the iframe from Microsoft Forms (Collect responses > Embed).
export const FORMS_EMBED_URL = 'https://forms.cloud.microsoft/Pages/ResponsePage.aspx?id=dU1S7uV58keDb9gGg12C9AqyyjzXfpdHtfUpFJQvC0BUNkIzM1BTWFRQNTFQRFYyQVpHRUJFQlNWOS4u&embed=true';
// BOOKING_URL is the public link to the Bookings page in Outlook (Bookings with me).
export const BOOKING_URL = 'https://bookings.cloud.microsoft/book/okane@okane.no/';
