#!/bin/bash
# A per-user launch agent runs even if the browser and ezBookkeeping are closed.
set -euo pipefail
umask 077
project_dir="$(cd "$(dirname "$0")/../.." && pwd)"
local_dir="$HOME/Library/Application Support/ezBookkeeping"
agent_dir="$HOME/Library/LaunchAgents"
label="local.ezbookkeeping.patrimony-backup"
plist="$agent_dir/$label.plist"
mkdir -p "$agent_dir" "$local_dir/bin" "$local_dir/log"
install -m 700 "$project_dir/scripts/macos/patrimony-backup.py" "$local_dir/bin/patrimony-backup.py"
/usr/bin/python3 - "$plist" "$label" "$local_dir" <<'PY'
from pathlib import Path
import os, plistlib, sys, tempfile
plist, label, directory = sys.argv[1:]
directory = Path(directory)
config = {
    "Label": label,
    "ProgramArguments": ["/usr/bin/python3", str(directory / "bin/patrimony-backup.py"), "backup", "--weekly"],
    "StartCalendarInterval": {"Hour": 18, "Minute": 0},
    "StandardOutPath": str(directory / "log/patrimony-backup.log"),
    "StandardErrorPath": str(directory / "log/patrimony-backup-errors.log"),
}
with tempfile.NamedTemporaryFile(dir=Path(plist).parent, delete=False) as f:
    plistlib.dump(config, f)
    temp = f.name
os.replace(temp, plist)
PY
domain="gui/$(id -u)"
if launchctl print "$domain/$label" >/dev/null 2>&1; then
    launchctl bootout "$domain/$label"
fi
launchctl bootstrap "$domain" "$plist"
launchctl print "$domain/$label" >/dev/null
