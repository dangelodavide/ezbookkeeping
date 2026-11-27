#!/bin/bash
set -euo pipefail
umask 077
export PATH="/opt/homebrew/bin:/usr/local/bin:/usr/bin:/bin:/usr/sbin:/sbin"
PROJECT_DIR="$(cd "$(dirname "$0")/../.." && pwd)"
LOCAL_DIR="$HOME/Library/Application Support/ezBookkeeping"
LOG_DIR="$LOCAL_DIR/log"
mkdir -p "$LOG_DIR"

fail() { printf '%s\n' "$*" >&2; exit 1; }

# shlock checks stale PIDs and serializes simultaneous clicks.
for attempt in {1..60}; do
    if /usr/bin/shlock -f "$LOCAL_DIR/launcher.lock" -p "$$"; then break; fi
    if [ "$attempt" -eq 60 ]; then fail "Avvio già in corso. Riprova tra qualche secondo."; fi
    sleep 1
done
trap 'rm -f "$LOCAL_DIR/launcher.lock"' EXIT

cd "$PROJECT_DIR"
[ -x ./ezbookkeeping ] || fail "Binario ezbookkeeping non trovato in $PROJECT_DIR."
NODE="$(command -v node)" || fail "Node.js non trovato."
[ -f node_modules/vite/bin/vite.js ] || fail "Dipendenze Vite non trovate nella cartella del progetto."

port_is_busy() {
    /usr/sbin/lsof -nP -iTCP:"$1" -sTCP:LISTEN -t >/dev/null 2>&1
}

verify_local_listener() {
    local listeners
    listeners="$(/usr/sbin/lsof -nP -iTCP:"$1" -sTCP:LISTEN -Fn 2>/dev/null | /usr/bin/sed -n 's/^n//p')"
    [ -n "$listeners" ] || return 1
    while IFS= read -r address; do
        [ "$address" = "127.0.0.1:$1" ] || return 1
    done <<< "$listeners"
}

healthy() {
    local port="$1" resource="$2" marker="$3" response
    verify_local_listener "$port" || return 1
    response="$(/usr/bin/curl --noproxy '*' -fsS -i --max-time 3 "http://127.0.0.1:$port/$resource" 2>/dev/null)" || return 1
    [[ "$response" == *"$marker"* ]]
}

wait_ready() {
    local pid="$1" port="$2" resource="$3" marker="$4"
    for attempt in {1..60}; do
        if healthy "$port" "$resource" "$marker"; then return 0; fi
        kill -0 "$pid" 2>/dev/null || fail "Avvio fallito. Controlla i log in $LOG_DIR."
        sleep 1
    done
    fail "L'app non è pronta dopo 60 secondi. Controlla i log in $LOG_DIR."
}

# Keep the listener and data paths local even when the environment contains overrides.
export EBK_WORK_DIR="$PROJECT_DIR"
export EBK_SERVER_HTTP_ADDR=127.0.0.1
export EBK_SERVER_HTTP_PORT=8080
export EBK_SERVER_PROTOCOL=http
export EBK_SERVER_ROOT_URL=http://127.0.0.1:8080/
export EBK_DATABASE_TYPE=sqlite3
export EBK_DATABASE_DB_PATH="$LOCAL_DIR/data/ezbookkeeping.db"
export EBK_STORAGE_TYPE=local_filesystem
export EBK_STORAGE_LOCAL_FILESYSTEM_PATH="$LOCAL_DIR/storage"
export EBK_LOG_LOG_PATH="$LOG_DIR/ezbookkeeping.log"

# Secret key for login sessions and two-factor secrets, kept outside the repository.
SECRET_KEY_FILE="$LOCAL_DIR/secret_key"
if [ ! -s "$SECRET_KEY_FILE" ]; then
    /usr/bin/openssl rand -hex 32 | /usr/bin/tr -d '\n' > "$SECRET_KEY_FILE"
fi
/bin/chmod 600 "$SECRET_KEY_FILE"
export EBKCFP_SECURITY_SECRET_KEY="$SECRET_KEY_FILE"

# Single-user local install: no self sign-up, and no email password reset (SMTP is not configured;
# use scripts/macos/recupera-accesso.command instead).
export EBK_USER_ENABLE_REGISTER=false
export EBK_AUTH_ENABLE_FORGET_PASSWORD=false

if [ -f "$EBK_DATABASE_DB_PATH" ]; then
    python3 "$PROJECT_DIR/scripts/macos/patrimony-backup.py" backup --weekly
fi

if ! healthy 8080 server_settings.js EZBOOKKEEPING_SERVER_SETTINGS; then
    port_is_busy 8080 && fail "La porta 8080 è occupata da un servizio diverso o non limitato a questo Mac. Nessun processo è stato arrestato."
    /usr/bin/nohup ./ezbookkeeping --conf-path "$PROJECT_DIR/conf/ezbookkeeping.ini" --no-boot-log server run </dev/null >>"$LOG_DIR/backend-launcher.log" 2>&1 &
    backend_pid=$!
    wait_ready "$backend_pid" 8080 server_settings.js EZBOOKKEEPING_SERVER_SETTINGS
fi

if ! healthy 8081 desktop ezBookkeeping; then
    port_is_busy 8081 && fail "La porta 8081 è occupata da un servizio diverso o non limitato a questo Mac. Nessun processo è stato arrestato."
    NODE_ENV=development /usr/bin/nohup "$NODE" "$PROJECT_DIR/node_modules/vite/bin/vite.js" --host 127.0.0.1 </dev/null >>"$LOG_DIR/frontend-launcher.log" 2>&1 &
    frontend_pid=$!
    wait_ready "$frontend_pid" 8081 desktop ezBookkeeping
fi
printf 'ezBookkeeping pronto su http://127.0.0.1:8081/desktop\n'
