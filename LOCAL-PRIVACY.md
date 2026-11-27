# Installazione locale sul Mac di Davide

Il codice applicativo è allineato alla repository ufficiale
https://github.com/mayswind/ezbookkeeping (commit `0b8ec26f`, verificato il
30 ottobre 2026). Le personalizzazioni rimaste riguardano i percorsi dei dati,
l'ascolto su loopback e l'avvio tramite il collegamento macOS.

## Dati e backup

Database, allegati e log rimangono in
`/Users/davidedangelo/Library/Application Support/ezBookkeeping/`:

- `data/ezbookkeeping.db`: database esistente, con utenti, conti, transazioni e impostazioni.
- `storage/`: allegati, avatar e icone.
- `log/`: log applicativi e di avvio.
- `backups/`: copie di sicurezza locali.

Prima del ripristino delle funzionalità originali è stato creato il backup
`backups/before-upstream-restore-20261030-225618/`, contenente una copia SQLite
verificata con `PRAGMA integrity_check`, gli allegati con manifest SHA-256,
la configurazione e il precedente eseguibile.

I dati restano fuori dalla cartella Documenti del progetto. Questa posizione è
fuori dalla sincronizzazione standard di Scrivania e Documenti di iCloud;
eventuali altri strumenti di backup o sincronizzazione dipendono dal Mac.

## Funzionamento originale ripristinato

Sono stati rimossi la modalità personalizzata `local_only`, il blocco del
trasporto HTTP, il middleware e gli header restrittivi aggiunti a backend e Vite.
Mappe OpenStreetMap, cambi valutari BCE e opzione di recupero password tornano
ai valori della configurazione ufficiale. L'invio delle email richiede comunque
la configurazione SMTP; SMTP, OAuth, AI, MCP e token API mantengono i valori
predefiniti ufficiali, senza essere attivati automaticamente.

Il database e gli allegati rimangono locali. Le funzioni che usano servizi
esterni possono nuovamente effettuare richieste di rete. La loro precedente
disabilitazione era preventiva e non documentava un furto di dati.

## Avvio locale

Il modulo aggiuntivo **Patrimonio** è stato rimosso il 27 novembre 2026:
pagine desktop/mobile, menu, API e migrazioni dedicate non sono più attivi.
I conti, le transazioni e il riepilogo nativo dei saldi restano disponibili.
Le tabelle storiche `patrimony_*` sono conservate nel database, senza essere
utilizzate dall'app. Gli script di backup con nome `patrimony-backup` restano
attivi perché salvano l'intero database e gli allegati di ezBookkeeping.

Usare il collegamento esistente **ezBookkeeping.app** sulla Scrivania oppure:

```sh
./scripts/macos/start-local.sh
```

L'app è disponibile su http://127.0.0.1:8081/desktop; il backend usa
http://127.0.0.1:8080. Entrambi ascoltano solo su questo Mac. Il launcher
riutilizza processi già pronti e controlla che le porte siano limitate a loopback.
Chiudere il browser non arresta i servizi.

Dopo aggiornamenti Go, ricompilare con `go build -o ezbookkeeping .` e riavviare
il backend. Non modificare i percorsi di database e storage durante gli
aggiornamenti: altrimenti l'app potrebbe aprire un database vuoto diverso.

## Verifiche del ripristino

- Pull di `upstream/main` integrato; `cmd`, `pkg` e `src` coincidono con il codice ufficiale.
- Compilazione Go e `vue-tsc --noEmit` completati.
- Test dei modelli superati; nei test dei cambi il provider BCE passa, mentre
  il test del provider Uzbekistan fallisce per timeout del servizio remoto.
- Backend e frontend rispondono HTTP 200 e ascoltano soltanto su `127.0.0.1`.
- Pagina di accesso verificata nel browser.
- Dopo il riavvio, integrità SQLite verificata e contenuto di tutte le 17 tabelle
  e degli allegati identico al backup precedente al ripristino.
