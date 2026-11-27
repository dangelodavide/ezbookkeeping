#!/usr/bin/env python3
"""Snapshot and restore the complete local SQLite database and local storage."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import shutil
import sqlite3
import tempfile
from contextlib import closing
from datetime import datetime, timedelta

LOCAL = Path.home() / "Library/Application Support/ezBookkeeping"
DATABASE = Path("data/ezbookkeeping.db")


def hashes(root):
    result = {}
    for path in sorted(root.rglob("*")):
        if path.is_symlink():
            raise ValueError(f"Unexpected symbolic link in backup: {path.name}")
        if path.is_file() and path != root / "manifest.json":
            with path.open("rb") as handle:
                digest = hashlib.sha256()
                for chunk in iter(lambda: handle.read(1024 * 1024), b""):
                    digest.update(chunk)
            result[path.relative_to(root).as_posix()] = digest.hexdigest()
    return result


def readonly(path):
    return closing(sqlite3.connect(path.resolve().as_uri() + "?mode=ro", uri=True))


def verify(root):
    if hashes(root) != json.loads((root / "manifest.json").read_text()):
        raise ValueError("Backup checksum mismatch")
    with readonly(root / DATABASE) as db:
        if db.execute("PRAGMA integrity_check").fetchall() != [("ok",)]:
            raise ValueError("SQLite integrity check failed")


def backup(source, destination):
    destination.mkdir(mode=0o700, parents=True, exist_ok=True)
    name = "patrimonio-" + datetime.now().strftime("%Y%m%d-%H%M%S-%f")
    with tempfile.TemporaryDirectory(dir=destination) as tmp:
        stage = Path(tmp) / "snapshot"
        (stage / DATABASE.parent).mkdir(parents=True)
        with readonly(source / DATABASE) as db:
            version = db.execute("PRAGMA data_version").fetchone()
            with closing(sqlite3.connect(stage / DATABASE)) as copy:
                db.backup(copy)
            shutil.copytree(source / "storage", stage / "storage", symlinks=True)
            if hashes(source / "storage") != hashes(stage / "storage") or version != db.execute("PRAGMA data_version").fetchone():
                raise ValueError("Data changed during backup. Retry with ezBookkeeping closed.")
        (stage / "manifest.json").write_text(json.dumps(hashes(stage), indent=2))
        verify(stage)
        stage.rename(destination / name)
    return destination / name


def restore(snapshot, target):
    if target.exists():
        raise ValueError("Choose a new restore directory")
    verify(snapshot)
    with tempfile.TemporaryDirectory(dir=target.parent) as tmp:
        stage = Path(tmp) / "restore"
        shutil.copytree(snapshot, stage, symlinks=True)
        verify(stage)
        stage.rename(target)


def main():
    os.umask(0o077)
    parser = argparse.ArgumentParser()
    commands = parser.add_subparsers(dest="command", required=True)
    create = commands.add_parser("backup")
    create.add_argument("--source", type=Path, default=LOCAL)
    create.add_argument("--destination", type=Path)
    create.add_argument("--weekly", action="store_true")
    recover = commands.add_parser("restore")
    recover.add_argument("snapshot", type=Path)
    recover.add_argument("target", type=Path)
    args = parser.parse_args()
    if args.command == "restore":
        restore(args.snapshot, args.target)
    else:
        destination = args.destination or args.source / "backups"
        if args.weekly:
            cutoff = (datetime.now() - timedelta(days=7)).timestamp()
            if any(p.is_dir() and p.stat().st_mtime >= cutoff for p in destination.glob("patrimonio-*")):
                return
        print(backup(args.source, destination))


if __name__ == "__main__":
    main()
