#!/bin/bash
set -euo pipefail
set +x
umask 077
project_dir="$(cd "$(dirname "$0")/../.." && pwd)"
local_dir="$HOME/Library/Application Support/ezBookkeeping"
export EBK_DATABASE_TYPE=sqlite3
export EBK_DATABASE_DB_PATH="$local_dir/data/ezbookkeeping.db"
export EBK_WORK_DIR="$project_dir"
export EBK_LOG_MODE=console
[[ -s "$local_dir/secret_key" ]] && export EBKCFP_SECURITY_SECRET_KEY="$local_dir/secret_key"
cd "$project_dir"
[[ -f "$EBK_DATABASE_DB_PATH" ]] || { echo "Database locale non trovato."; exit 1; }
accounts="$(/usr/bin/sqlite3 -readonly "$EBK_DATABASE_DB_PATH" 'SELECT username FROM user WHERE deleted=0 AND disabled=0 ORDER BY username')"
[[ -n "$accounts" ]] || { echo "Nessun account attivo trovato."; exit 1; }
if [[ "$accounts" == *$'\n'* ]]; then
    printf 'Account attivi:\n%s\nNome utente: ' "$accounts"
    IFS= read -r username
else
    username="$accounts"
fi
printf '\nRecupero accesso a ezBookkeeping per %s\n' "$username"
printf 'Confermando una nuova password verranno aggiornate le credenziali e revocate le sessioni precedenti.\n'
printf 'La digitazione è nascosta. Premi Ctrl+C per annullare.\n\n'
IFS= read -r -s -p 'Nuova password (6–128 caratteri): ' first
printf '\n'
IFS= read -r -s -p 'Ripeti la nuova password per confermare: ' second
printf '\n'
[[ "$first" == "$second" && -n "$first" ]] || { echo 'Le due password devono coincidere.'; exit 1; }
unset second
if printf '%s\n' "$first" | ./ezbookkeeping --conf-path "$project_dir/conf/ezbookkeeping.ini" --no-boot-log userdata user-modify-password --username "$username" --password-stdin; then
    unset first
    printf '\nPassword aggiornata. Accedi come %s nella pagina che si sta aprendo.\n' "$username"
    /usr/bin/open 'http://127.0.0.1:8081/desktop#/login'
else
    unset first
    printf '\nSe compare “nothing will be updated”, la password scelta è già quella registrata.\n'
    exit 1
fi
