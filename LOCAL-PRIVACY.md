# Installazione locale sul Mac di Davide

Questa copia è configurata per l'uso locale. Il frontend è disponibile su
http://127.0.0.1:8081/desktop; le API ascoltano su 127.0.0.1:8080.
Entrambi i processi devono essere avviati per usare l'app.

## Dove sono salvati i dati

La cartella è `/Users/davidedangelo/Library/Application Support/ezBookkeeping/`:

- `data/ezbookkeeping.db`: utenti, conti, transazioni e impostazioni salvate sul server.
- `storage/`: immagini delle transazioni, avatar e icone.
- `log/`: log applicativi locali; log delle richieste e delle query disabilitati.

I dati sono stati spostati da `Documenti/ezbookkeeping` il 28 ottobre 2026,
verificando gli hash di tutti i file e l'integrità SQLite. Le directory hanno
permessi 700 e i file migrati 600. Non ci sono copie residue nelle vecchie
cartelle `data`, `storage` e `log` del repository.

La cartella Application Support è fuori dalla sincronizzazione standard di
Scrivania e Documenti di iCloud. Alcune preferenze e i token di sessione rimangono
anche nell'archiviazione locale del browser. La funzione denominata «cloud sync»
nell'app salva le impostazioni sul backend configurato: in questa installazione
si tratta del database locale sul Mac, non di un servizio cloud esterno.

## Protezioni applicate

- `global.local_only = true`, attivo anche come valore predefinito nel codice.
- Controllo della configurazione dopo gli override di ambiente e prima di
  inizializzare database e integrazioni. La modalità locale richiede SQLite,
  filesystem locale, indirizzi loopback e cambi valutari manuali.
- SMTP, OAuth, MCP, API token, AI, avatar remoti e mappe non sono consentiti
  in questa modalità. Gli allegati e gli avatar interni restano disponibili.
- I client HTTP del backend ereditano un trasporto che rifiuta le connessioni
  prima della risoluzione DNS, anche in presenza di proxy.
- Content Security Policy nel backend, in Vite e nell'anteprima: richieste e
  risorse limitate all'origine locale; dati e blob locali ammessi per le immagini.
  WebSocket locali consentiti per il server di sviluppo.
- Referrer disabilitato; geolocalizzazione, microfono, fotocamera e DNS prefetch
  disabilitati. Host remoti e Origin esterni sono rifiutati dalle API.

Le mappe erano geografiche (OpenStreetMap), per i luoghi delle transazioni;
non sono i grafici finanziari. I cambi tra valute vanno ora inseriti manualmente.

## Avvio

Sulla Scrivania è disponibile **ezBookkeeping.app**: con un doppio clic avvia
backend e frontend in background, attende che siano pronti e apre il browser.
Se sono già attivi, li riutilizza. Non serve aprire il Terminale e non viene
abilitato l'avvio automatico al login. Chiudere il browser non arresta i servizi.

Il collegamento usa `scripts/macos/start-local.sh` in questa cartella: non spostare
o rinominare il progetto senza aggiornare `scripts/macos/launcher.applescript`
e ricompilare l'app. I log di avvio sono `log/backend-launcher.log` e
`log/frontend-launcher.log` nella cartella Application Support/ezBookkeeping.
Lo script rifiuta porte occupate da servizi diversi o esposti oltre 127.0.0.1.

In alternativa è possibile avviare i servizi manualmente.

Nel primo terminale, dalla cartella del progetto:

```sh
umask 077
./ezbookkeeping --no-boot-log server run
```

Nel secondo terminale, dalla stessa cartella:

```sh
npm run serve
```

Dopo modifiche al codice Go, ricompilare con `go build -o ezbookkeeping .`.
Il binario locale è escluso da Git. Non disabilitare `local_only` e non avviare
Vite con `--host 0.0.0.0` se vuoi mantenere questo isolamento.

## Verifiche eseguite

- Test Go di blocco HTTP/HTTPS, proxy, Host/Origin esterni e override delle
  integrazioni remote: `go test ./pkg/privacy ./pkg/settings`.
- Compilazione Go e controllo TypeScript: `vue-tsc --noEmit`.
- Verifica delle porte in ascolto su 127.0.0.1, degli header reali e del percorso
  del database aperto dal processo; nessuna connessione esterna attiva del backend
  al momento del controllo.
- Caricamento della pagina di accesso nel browser senza errori di console.

## Limiti del perimetro

Le protezioni riguardano questa app e questi processi, non sono un firewall
dell'intero Mac. Software di backup/sincronizzazione, estensioni del browser,
esportazioni salvate dall'utente in cartelle cloud o invii manuali possono copiare
i file altrove. Eventuali copie cloud preesistenti non sono state ispezionate né
rimosse. I collegamenti di aiuto esterni, se aperti esplicitamente, visitano siti
esterni senza referrer; le risorse automatiche della pagina sono limitate dalla CSP.

Per un backup locale, arrestare il backend e copiare l'intera cartella
Application Support/ezBookkeeping su un disco locale non sincronizzato.
