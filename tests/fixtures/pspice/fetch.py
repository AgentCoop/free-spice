#!/usr/bin/env python3
"""Restore or verify pinned local PSpice fixtures; no third-party dependencies."""

import argparse
import hashlib
import io
import json
from pathlib import Path, PurePosixPath
import urllib.request
import zipfile


ROOT = Path(__file__).resolve().parent
EXTENSIONS = {".lib", ".cir", ".mod", ".net", ".inc", ".sub", ".spi", ".txt", ".pdf"}


def digest(data):
    return hashlib.sha256(data).hexdigest()


def check(data, expected, label):
    if digest(data) != expected:
        raise ValueError(f"{label}: SHA-256 mismatch; refusing to replace pinned fixture")


def restore(entry, verify_only):
    part = entry["part"]
    dest = ROOT / "vendor" / part
    archive = dest / (entry["revision"] + ".zip")
    if archive.exists():
        data = archive.read_bytes()
    elif verify_only:
        raise FileNotFoundError(archive)
    else:
        request = urllib.request.Request(entry["url"], headers={"User-Agent": "Mozilla/5.0"})
        with urllib.request.urlopen(request, timeout=60) as response:
            data = response.read(40 * 1024 * 1024 + 1)
        if len(data) > 40 * 1024 * 1024:
            raise ValueError("archive exceeds size limit")
    check(data, entry["archive_sha256"], archive.name)
    with zipfile.ZipFile(io.BytesIO(data)) as z:
        if z.testzip() is not None:
            raise ValueError("invalid archive")
        if not verify_only:
            dest.mkdir(parents=True, exist_ok=True)
            if not archive.exists():
                archive.write_bytes(data)
            for info in z.infolist():
                path = PurePosixPath(info.filename.replace(chr(92), "/"))
                if path.is_absolute() or ".." in path.parts or ":" in str(path):
                    raise ValueError(f"unsafe archive member: {path}")
                if info.is_dir() or path.suffix.lower() not in EXTENSIONS:
                    continue
                out = dest / "original" / path
                content = z.read(info)
                if out.exists():
                    check(out.read_bytes(), digest(content), str(out))
                else:
                    out.parent.mkdir(parents=True, exist_ok=True)
                    out.write_bytes(content)
    for fixture in entry["files"]:
        path = ROOT / fixture["path"]
        check(path.read_bytes(), fixture["sha256"], str(path))
    print(f"{part}: verified archive and {len(entry['files'])} netlist file(s)")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--verify", action="store_true", help="verify local files without downloading")
    args = parser.parse_args()
    manifest = json.loads((ROOT / "manifest.json").read_text())
    for entry in manifest["packages"]:
        restore(entry, args.verify)


if __name__ == "__main__":
    main()
