// Every text of the site. Drafts to rewrite together (doc/PIANO_AZIONE.md, Fasi 1-3).

export type AreaId = 'racconto' | 'strumenti' | 'insieme'
export type CoverKind = 'portal' | 'photo' | 'video'

export type Voice = 'serif' | 'mono'

// The two voices of the agency: words in serif tell the story, words in mono build the tools.
export const hero = {
  label: 'Comunicazione e innovazione digitale',
  title: 'Raccontiamo chi sei. Costruiamo quello che ti serve.',
  voices: { Raccontiamo: 'serif', Costruiamo: 'mono' } as Record<string, Voice>,
  lead: 'Contenuti, foto e video che fanno conoscere la tua attività, e siti, app e automazioni che portano clienti e fanno risparmiare tempo. Un solo gruppo di lavoro, dall’idea alla consegna.',
  primary: 'Parliamo del tuo progetto',
  secondary: 'Guarda cosa facciamo',
  scroll: 'Scorri',
}

// The lens of the hero shows what sits under the story: the project behind it.
export const lens = {
  ring: 'dietro le quinte',
  hintPointer: 'Muovi il cursore sul titolo: sotto il racconto c’è il progetto.',
  hintTouch: 'La lente mostra cosa c’è sotto il racconto: il progetto.',
  tags: [
    '<h1> Bricolage 700',
    'voce: racconto',
    'voce: codice',
    'contrasto 13:1 ✓',
    '#045C66 ottanio',
    'caricamento 0,6 s',
  ],
}

export const marquee = [
  'Strategia social',
  'Siti ed e-commerce',
  'Fotografia',
  'Web app',
  'Video di marca',
  'Automazioni e AI',
  'Storytelling',
  'Cloud',
  'Ufficio stampa',
  'Prenotazioni online',
]

export const home = {
  areas: { label: 'Cosa facciamo', title: 'Tre modi per far crescere la tua attività' },
  why: { label: 'Il nostro tratto', story: 'Racconto', code: 'Codice' },
  packages: {
    label: 'Pacchetti',
    title: 'Il racconto e lo strumento, nello stesso pacchetto',
    lead: 'Ogni pacchetto si adatta alla tua attività: il preventivo lo facciamo insieme, dopo averti ascoltato.',
  },
  steps: { label: 'Come lavoriamo', title: 'Dal primo caffè alla consegna' },
  works: { label: 'Lavori', title: 'Dall’idea al progetto online', all: 'Tutti i lavori' },
  team: {
    label: 'Chi siamo',
    title: 'Due mestieri, una squadra',
    lead: 'Caterina racconta, Vincenzo costruisce. Insieme seguiamo il tuo progetto dall’inizio alla fine.',
    button: 'Conosciamoci',
  },
}

export const footer = { story: 'Comunicazione', code: 'innovazione digitale' }

export const servicesPage = {
  label: 'Servizi',
  title: 'Tutto quello che serve per farsi conoscere e lavorare meglio',
  lead: 'Puoi sceglierci per un solo servizio o per un progetto completo: in entrambi i casi hai un unico gruppo di lavoro che parla la lingua della comunicazione e quella della tecnologia.',
  packagesTitle: 'Per cominciare',
  packagesLead:
    'Tre combinazioni pronte, da adattare alla tua attività. Prezzi e tempi li definiamo insieme dopo il primo incontro.',
}

export const worksPage = {
  label: 'Lavori',
  title: 'Progetti veri, raccontati per bene',
  lead: 'Per ogni lavoro trovi per chi l’abbiamo fatto, di cosa aveva bisogno e cosa abbiamo costruito. Il portfolio di foto e video è in preparazione.',
  live: 'Online',
  client: 'Per chi',
  need: 'Il bisogno',
  did: 'Cosa abbiamo fatto',
  services: 'Cosa include',
  soonLabel: 'In preparazione',
  soonTitle: 'Quello che arriva',
  soonLead:
    'Stiamo preparando il portfolio di foto e video: qui troverai i primi lavori appena pronti.',
  soon: 'In preparazione',
  nextTitle: 'Il prossimo potrebbe essere il tuo',
  nextText: 'Raccontaci la tua attività: ti diciamo come la racconteremmo e cosa costruiremmo.',
  nextButton: 'Parliamone',
}

export const areas: { id: AreaId; title: string; lead: string; items: string[] }[] = [
  {
    id: 'racconto',
    title: 'Comunicazione e contenuti',
    lead: 'Come la tua attività si racconta e si fa vedere.',
    items: [
      'Strategia social e piano editoriale',
      'Testi per siti, campagne e newsletter',
      'Ufficio stampa e relazioni con i media',
      'Servizi fotografici',
      'Video aziendali e promozionali',
      'Storytelling di marca',
    ],
  },
  {
    id: 'strumenti',
    title: 'Digitale e tecnologia',
    lead: 'Gli strumenti che fanno funzionare la tua attività.',
    items: [
      'Siti ed e-commerce',
      'Web app e gestionali su misura',
      'Prenotazioni online',
      'Automazioni e assistenti AI',
      'Infrastruttura cloud',
      'Consulenza tecnica',
    ],
  },
  {
    id: 'insieme',
    title: 'Pacchetti integrati',
    lead: 'Il racconto e lo strumento insieme: il nostro tratto distintivo.',
    items: [
      'Lancio di una nuova attività',
      'Presenza continua sui social e sul web',
      'Digitalizzazione dei processi',
      'Eventi e progetti per enti',
    ],
  },
]

export const why = {
  title: 'Perché insieme funziona meglio',
  lead: 'Le agenzie di comunicazione comprano lo sviluppo da fuori. Le software house non sanno raccontare. Noi facciamo entrambe le cose, nello stesso gruppo di lavoro.',
  points: [
    {
      title: 'Un solo interlocutore',
      text: 'Una persona che segue il progetto dall’inizio alla fine: niente rimbalzi tra fornitori.',
    },
    {
      title: 'Contenuti pensati per lo strumento',
      text: 'Foto, video e testi nascono già per il sito, l’app o la campagna in cui finiranno.',
    },
    {
      title: 'Strumenti che si fanno usare',
      text: 'Software costruito con cura e spiegato bene, a chi lo usa e a chi lo deve scoprire.',
    },
  ],
}

export const packages: { name: string; forWho: string; includes: string[] }[] = [
  {
    name: 'Lancio',
    forWho: 'Per chi apre o rinnova la propria attività.',
    includes: ['Identità visiva', 'Sito web', 'Servizio foto e video', 'Primo mese di social'],
  },
  {
    name: 'Presenza continua',
    forWho: 'Per chi vuole farsi vedere ogni mese, senza pensarci.',
    includes: [
      'Contenuti mensili',
      'Gestione dei social',
      'Manutenzione del sito',
      'Report dei risultati',
    ],
  },
  {
    name: 'Digitalizzazione',
    forWho: 'Per chi perde tempo in attività che si possono automatizzare.',
    includes: [
      'Analisi dei processi',
      'Strumento su misura',
      'Video di presentazione',
      'Formazione del personale',
    ],
  },
]

export const steps: { title: string; text: string }[] = [
  { title: 'Ascolto', text: 'Ci racconti la tua attività, i tuoi clienti e cosa non funziona.' },
  {
    title: 'Proposta',
    text: 'Ti mandiamo un preventivo chiaro: cosa facciamo, in quanto tempo, a che prezzo.',
  },
  {
    title: 'Produzione',
    text: 'Scriviamo, riprendiamo, sviluppiamo. Ti mostriamo il lavoro a ogni passo.',
  },
  { title: 'Consegna e assistenza', text: 'Ti consegniamo tutto e restiamo al tuo fianco dopo.' },
]

// Case studies: who it was for, what they needed, what we did. Only real, finished work.
export const works: {
  title: string
  kind: string
  client: string
  need: string
  did: string
  services: string[]
  cover: CoverKind
}[] = [
  {
    title: 'InfoGiovani Mazara',
    kind: 'Portale web per un ente',
    client: 'Un servizio per i giovani di Mazara del Vallo',
    need: 'Serviva un unico posto dove i giovani trovassero notizie, eventi e opportunità, aggiornato ogni giorno dalla redazione senza bisogno di tecnici.',
    did: 'Abbiamo progettato e costruito il portale: notizie, eventi, mobilità all’estero e lavoro, con un’area riservata in cui la redazione pubblica in autonomia.',
    services: ['Progettazione', 'Sito web', 'Area redazione', 'Hosting cloud'],
    cover: 'portal',
  },
]

export const upcoming: { title: string; kind: string; text: string; cover: CoverKind }[] = [
  {
    title: 'Racconti fotografici',
    kind: 'Fotografia',
    text: 'Servizi fotografici per attività e persone del territorio.',
    cover: 'photo',
  },
  {
    title: 'Video di marca',
    kind: 'Video · Riprese e montaggio',
    text: 'Video che raccontano un’attività in un minuto.',
    cover: 'video',
  },
]

export const team: {
  name: string
  verb: string
  voice: Voice
  role: string
  text: string
  skills: string[]
}[] = [
  {
    name: 'Caterina Mezzapelle',
    verb: 'racconta',
    voice: 'serif',
    role: 'Comunicazione, contenuti, foto e video',
    text: 'Laureata in comunicazione, scrive, fotografa e gira video. Conosce i media e i linguaggi di oggi e trasforma un’attività in una storia che si ricorda.',
    skills: [
      'Giornalismo',
      'Scrittura',
      'Storytelling',
      'Fotografia',
      'Riprese, regia e montaggio',
    ],
  },
  {
    name: 'Vincenzo Tumbiolo',
    verb: 'costruisce',
    voice: 'mono',
    role: 'Software, cloud e automazioni',
    text: 'Programmatore senior, ha lavorato per anni in multinazionali. Progetta e costruisce prodotti software, dall’architettura al cloud.',
    skills: ['Backend', 'Cloud AWS', 'Architetture', 'Automazioni e AI', 'Prodotti software'],
  },
]

export const about = {
  label: 'Chi siamo',
  title: 'Chi racconta e chi costruisce, nella stessa squadra',
  lead: 'CatVi nasce dall’incontro di due mestieri che di solito non si parlano. Lavoriamo con piccole e medie imprese, professionisti ed enti del territorio, e con chi ci trova da tutta Italia.',
}

export const cta = {
  title: 'Hai un’idea, un’attività da far conoscere o un problema da risolvere?',
  text: 'Raccontacelo in poche righe: ti rispondiamo entro due giorni lavorativi con una prima proposta.',
  big: 'Parliamone',
  button: 'Scrivici',
}

// The contact form reads as a letter: the fields sit inside the sentence.
export const contact = {
  label: 'Contatti',
  title: 'Parliamo del tuo progetto',
  lead: 'Completa la lettera: si apre il tuo programma di posta con il messaggio pronto da inviare. Se preferisci, scrivici direttamente.',
  letter: {
    hello: 'Ciao CatVi, sono',
    from: 'di',
    need: 'Mi serve una mano con',
    write: 'Scrivetemi a',
    project: 'Ecco il progetto:',
    name: 'nome e cognome',
    business: 'attività o ente (facoltativo)',
    email: 'la tua email',
    message: 'Raccontaci cosa vorresti fare, per chi e per quando.',
  },
  submit: 'Prepara l’email',
  direct: 'Scrivici direttamente',
  where: 'Dove lavoriamo',
  needs: [
    'Contenuti e social',
    'Foto e video',
    'Sito o e-commerce',
    'App o gestionale',
    'Automazioni e AI',
    'Non lo so ancora',
  ],
  sent: 'Abbiamo aperto il tuo programma di posta: controlla il messaggio e invialo.',
}
