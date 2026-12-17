// Every text of the site. Drafts to rewrite together (doc/PIANO_AZIONE.md, Fasi 1-3).

export type AreaId = 'racconto' | 'strumenti' | 'insieme'
export type CoverKind = 'hub' | 'web' | 'portal' | 'photo' | 'video'

export const hero = {
  eyebrow: 'Comunicazione e innovazione digitale',
  title: 'Raccontiamo chi sei. Costruiamo quello che ti serve.',
  lead: 'Contenuti, foto e video che fanno conoscere la tua attività, e siti, app e automazioni che portano clienti e fanno risparmiare tempo. Un solo gruppo di lavoro, dall’idea alla consegna.',
  primary: 'Parliamo del tuo progetto',
  secondary: 'Guarda cosa facciamo',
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

export const works: {
  title: string
  kind: string
  text: string
  cover: CoverKind
  url?: string
  soon?: boolean
}[] = [
  {
    title: 'VTech Hub',
    kind: 'Piattaforma web · Prenotazioni e gestionale',
    text: 'Prenotazioni online, gestionale, siti per i clienti e assistente AI per attività e professionisti.',
    cover: 'hub',
    url: 'https://hub.vtechstudio.com',
  },
  {
    title: 'VTech Studio',
    kind: 'Sito web',
    text: 'Il sito dello studio di sviluppo software: presentazione, servizi e contatti.',
    cover: 'web',
    url: 'https://vtechstudio.com',
  },
  {
    title: 'InfoGiovani Mazara',
    kind: 'Portale per un ente',
    text: 'Notizie, eventi, mobilità all’estero e opportunità di lavoro per i giovani di Mazara del Vallo, aggiornati dalla redazione.',
    cover: 'portal',
    url: 'https://infogiovanimazara.vtechstudio.com',
  },
  {
    title: 'Racconti fotografici',
    kind: 'Fotografia',
    text: 'Servizi fotografici per attività e persone del territorio.',
    cover: 'photo',
    soon: true,
  },
  {
    title: 'Video di marca',
    kind: 'Video · Riprese e montaggio',
    text: 'Video che raccontano un’attività in un minuto.',
    cover: 'video',
    soon: true,
  },
]

export const team: { name: string; role: string; text: string; skills: string[] }[] = [
  {
    name: 'Caterina Mezzapelle',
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
    role: 'Software, cloud e automazioni',
    text: 'Programmatore senior, ha lavorato per anni in multinazionali. Progetta e costruisce prodotti software, dall’architettura al cloud.',
    skills: ['Backend', 'Cloud AWS', 'Architetture', 'Automazioni e AI', 'Prodotti software'],
  },
]

export const about = {
  title: 'Chi racconta e chi costruisce, nella stessa squadra',
  lead: 'CatVi nasce dall’incontro di due mestieri che di solito non si parlano. Lavoriamo con piccole e medie imprese, professionisti ed enti del territorio, e con chi ci trova da tutta Italia.',
}

export const cta = {
  title: 'Hai un’idea, un’attività da far conoscere o un problema da risolvere?',
  text: 'Raccontacelo in poche righe: ti rispondiamo entro due giorni lavorativi con una prima proposta.',
  button: 'Scrivici',
}

export const contact = {
  title: 'Parliamo del tuo progetto',
  lead: 'Compila il modulo: si apre il tuo programma di posta con il messaggio pronto da inviare. Se preferisci, scrivici direttamente.',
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
