# CatVi — Piano d'azione per definire l'azienda

Bozza del 17 dicembre 2026, da discutere tra **Caterina Mezzapelle** e **Vincenzo Tumbiolo**.
"CatVi" è il nome di lavoro: il nome definitivo è una delle decisioni del piano.

Obiettivo del piano: arrivare in circa **10 settimane** a un'azienda che sa dire in una frase cosa fa,
per chi, a che prezzo, e che ha i primi clienti pilota. Ogni fase produce un documento in questa repo.

---

## 1. Da dove partiamo

| | Caterina | Vincenzo |
| --- | --- | --- |
| Formazione | Laurea in comunicazione | Programmatore senior, anni in multinazionali |
| Competenze forti | Giornalismo, scrittura, storytelling, fotografia, video (riprese, regia, montaggio), conoscenza dei media e dei linguaggi di oggi | Backend, cloud AWS, architetture, automazioni, sviluppo di prodotti software |
| Cosa porta al cliente | Come l'azienda si racconta e si fa vedere | Gli strumenti digitali che fanno funzionare l'azienda |

**Asset già esistenti** (da Vincenzo): VTech Hub (piattaforma di prenotazioni e gestionale per attività,
con siti per i clienti e assistente AI), il sito vtechstudio.com, il portale InfoGiovani Mazara come
lavoro fatto per un ente. Sono prodotti pronti da vendere e da mostrare in portfolio.

**Il punto di forza della coppia:** quasi nessuna agenzia locale ha insieme chi produce contenuti di
qualità e chi costruisce software vero. Le agenzie di comunicazione comprano lo sviluppo da fuori; le
software house non sanno raccontare. Noi possiamo vendere **il racconto e lo strumento insieme**.

## 2. Ipotesi di partenza (da confermare o smontare nella Fase 1)

> Aiutiamo le piccole e medie imprese, i professionisti e gli enti del territorio a farsi conoscere e a
> lavorare meglio con il digitale: contenuti, foto e video che raccontano chi sono, e siti, app e
> automazioni che portano clienti e fanno risparmiare tempo.

Tre aree di servizio possibili:

1. **Comunicazione e contenuti** — strategia social, piano editoriale, copywriting, ufficio stampa,
   servizi fotografici, video aziendali e promozionali, storytelling di marca.
2. **Digitale e tecnologia** — siti e e-commerce, web app e gestionali su misura, prenotazioni online
   (VTech Hub), automazioni e assistenti AI, infrastruttura cloud e consulenza tecnica.
3. **Pacchetti integrati** (il nostro tratto distintivo) — per esempio:
   - *Lancio*: identità visiva + sito + servizio foto/video + primo mese di social;
   - *Presenza continua*: abbonamento mensile di contenuti, gestione social, manutenzione del sito;
   - *Digitalizzazione*: analisi dei processi, strumento su misura, video di presentazione e formazione;
   - *Eventi e progetti per enti*: copertura foto/video, comunicazione, portale o pagina dedicata.

## 3. Le fasi

### Fase 0 — Patto tra soci (settimane 1–2)

Prima dell'azienda, l'accordo tra di noi. È la fase che più spesso si salta e quella che evita i problemi peggiori.

- Perché lo facciamo: reddito principale, progetto parallelo, crescita fino a un team?
- Tempo che ognuno mette, oggi e tra un anno (Vincenzo lavora anche su altro?).
- Ruoli e responsabilità: chi decide su cosa, chi segue il cliente, chi fa i preventivi.
- Soldi: quote, capitale iniziale, come si dividono gli utili, compensi per il lavoro operativo.
- Rapporto con VTech Studio e VTech Hub: confluiscono in CatVi, restano separati con un accordo di
  rivendita, oppure CatVi è il canale commerciale del Hub? *Proposta di Vincenzo (18 dicembre 2026):
  VTech confluisce in CatVi; fino ad allora Vincenzo continua a svilupparlo per conto suo. Tutta
  l'infrastruttura è descritta in codice (Pulumi), quindi spostarla su un account di CatVi è veloce.*
- Cosa succede se uno dei due esce.

**Prodotto:** `doc/01_PATTO_SOCI.md` (poi da trasformare in patti parasociali con un professionista).

### Fase 1 — Identità e mercato (settimane 2–4)

- **Missione e visione** in una frase ciascuna.
- **Clienti ideali**: 2–3 profili concreti (es. ristorante o centro estetico della zona, studio
  professionale, piccola azienda agroalimentare che vuole esportare, ente o associazione). Per ognuno:
  problema, quanto spende oggi, chi decide, dove lo troviamo.
- **Territorio**: locale (Mazara e provincia di Trapani), Sicilia, tutta Italia da remoto? Si può
  partire locali per il video e la foto e nazionali per il digitale.
- **Concorrenti**: 5–10 agenzie e freelance della zona e online, con servizi, prezzi e punti deboli.
- **10 interviste** a potenziali clienti (conoscenti, attività del territorio): cosa li fa soffrire, cosa
  hanno già provato, quanto pagherebbero. Si fanno prima di decidere l'offerta, non dopo.
- **Posizionamento**: cosa ci rende diversi in una frase, e cosa **non** facciamo.

**Prodotti:** `doc/02_IDENTITA.md`, `doc/03_MERCATO.md` (clienti ideali, concorrenti, appunti delle interviste).

### Fase 2 — Offerta e prezzi (settimane 4–6)

- Catalogo servizi con, per ognuno: cosa comprende, chi lo fa, tempi, cosa serve dal cliente.
- 3 pacchetti al massimo per cominciare (meglio pochi e chiari) + servizi singoli.
- Listino con costo orario interno, margine e prezzi di mercato a confronto.
- Ricavi ricorrenti: quali servizi diventano abbonamento mensile (social, manutenzione, hosting, Hub).
- Processo di lavoro tipo: primo contatto → brief → preventivo → contratto e acconto → produzione →
  revisioni (quante) → consegna → assistenza.

**Prodotti:** `doc/04_OFFERTA.md`, `doc/05_LISTINO.md`, `doc/06_PROCESSO.md`.

### Fase 3 — Marca (settimane 5–8)

- **Nome definitivo**: lista di proposte, verifica di dominio `.it`/`.com`, social, marchi registrati.
- **Logo** e sue varianti (orizzontale, icona, monocromatico).
- **Palette** (già scelta, vedi sotto) con regole d'uso e contrasti accessibili.
- **Tipografia**: un carattere per titoli e uno per testi.
- **Tono di voce**: come scriviamo (tu/lei, formale/informale, parole sì e parole no).
- **Portfolio iniziale**: lavori già fatti da entrambi + 2–3 progetti dimostrativi realizzati apposta.

**Prodotti:** cartella `brand/` (logo, palette, font) e `doc/07_MANUALE_MARCA.md`.

### Fase 4 — Forma giuridica e amministrazione (settimane 6–10, con un commercialista)

Da valutare insieme al commercialista, non decidere da soli:

- **Forma**: SRL semplificata, SRL ordinaria, SNC, oppure due partite IVA in regime forfettario che
  collaborano all'inizio. Conta su tasse, responsabilità personale e costi fissi.
- **Startup innovativa**: verificare se l'attività (software e AI) dà diritto all'iscrizione e ai vantaggi.
- **Agevolazioni**: Invitalia (Resto al Sud 2.0, Smart&Start Italia), bandi della Regione Sicilia,
  incentivi per l'imprenditoria femminile e giovanile. Requisiti e scadenze da verificare.
- **Codici ATECO**: comunicazione/pubblicità, produzione video, fotografia, sviluppo software.
- Conto aziendale, fatturazione elettronica, PEC, assicurazione professionale.
- Contratti tipo: preventivo, condizioni generali, cessione dei diritti su foto e video, liberatorie
  per le persone riprese, nomina a responsabile del trattamento dati (GDPR).

*Proposta di Vincenzo (18 dicembre 2026): si parte dopo l'estate 2027 con prestazione occasionale e
si costituisce la società appena possibile. Solo il dominio si compra subito, intestato a una persona e
poi trasferito alla società.*

**Prodotti:** `doc/08_FORMA_GIURIDICA.md`, cartella `modelli/` (contratti e liberatorie).

### Fase 5 — Presenza e primi clienti (settimane 8–10 e oltre)

- Sito dell'azienda (Vincenzo) con contenuti, foto e video (Caterina): è il primo caso studio.
- Profili social e Google Business Profile.
- **3–5 clienti pilota** a prezzo agevolato in cambio di testimonianza e caso studio.
- Canali: rete di conoscenze, attività del territorio, enti e associazioni, collaborazioni con altri
  professionisti (commercialisti, consulenti) che portano clienti.
- Obiettivi misurabili per i primi 6 mesi (clienti, fatturato mensile, quota di ricavi ricorrenti).

**Prodotti:** `doc/09_GO_TO_MARKET.md`, `sito/` (codice del sito).

### Fase 6 — Strumenti di lavoro (in parallelo)

- Questa repo come archivio unico dei documenti aziendali.
- Elenco clienti e trattative (all'inizio anche un foglio condiviso; più avanti un CRM).
- Archivio dei file pesanti (foto e video grezzi) fuori da git: cloud storage con backup.
- Calendario editoriale e gestione dei progetti.

## 4. Palette scelta

Ricavata dall'immagine `WhatsApp Image 2026-12-17 at 08.41.20.jpeg` (valori approssimati dalla foto,
da rifinire nella Fase 3).

| Colore | HEX | Uso proposto |
| --- | --- | --- |
| Blu ciano | `#009CBB` | Colore principale, link, pulsanti |
| Petrolio scuro | `#045C66` | Titoli, sfondi scuri, intestazioni |
| Magenta | `#9E1F70` | Accento: richiami all'azione, dettagli creativi |
| Verde acqua | `#008C95` | Colore secondario, grafici, icone |
| Quasi nero | `#161E20` | Testi, sfondo del tema scuro |

Il magenta accanto ai tre toni di blu e verde racconta bene la coppia: tecnologia e creatività.

## 5. Decisioni da prendere

| # | Decisione | Fase | Chi |
| --- | --- | --- | --- |
| 1 | Tempo e impegno di ciascuno | 0 | Entrambi |
| 2 | Quote, capitale, divisione utili | 0 | Entrambi + commercialista |
| 3 | Rapporto con VTech Studio / VTech Hub (proposta: VTech confluisce in CatVi) | 0 | Entrambi |
| 4 | Clienti ideali e territorio | 1 | Entrambi, dopo le interviste |
| 5 | I 3 pacchetti di partenza e i prezzi | 2 | Entrambi |
| 6 | Nome definitivo | 3 | Entrambi |
| 7 | Forma giuridica | 4 | Entrambi + commercialista |

## 6. Prossimi passi (questa settimana)

1. Leggere questo piano e segnare cosa manca o non convince.
2. Ognuno risponde per conto suo alle domande della Fase 0, poi si confrontano le risposte.
3. Fare una lista di 15 persone o attività da intervistare per la Fase 1.
4. Fissare un appuntamento con un commercialista per un primo orientamento sulla forma giuridica.
