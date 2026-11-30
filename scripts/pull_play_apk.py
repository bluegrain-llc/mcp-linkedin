#!/usr/bin/env python3
"""Pull only LinkedIn APKs from an explicitly selected Android device."""

import argparse
import hashlib
import json
import subprocess
from pathlib import Path

PACKAGE = "com.linkedin.android"


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--adb", default="adb")
    parser.add_argument("--serial", required=True)
    parser.add_argument("--output", type=Path, default=Path("research/artifacts/play"))
    args = parser.parse_args()

    def adb(*arguments):
        return subprocess.run(
            [args.adb, "-s", args.serial, *arguments],
            check=True,
            capture_output=True,
            text=True,
            timeout=120,
        ).stdout.strip()

    installer = adb("shell", "pm", "list", "packages", "-i", PACKAGE)
    if f"package:{PACKAGE} " not in installer or "installer=com.android.vending" not in installer:
        parser.error("LinkedIn must first be installed from Google Play on the selected device.")
    paths = [
        line.removeprefix("package:").strip()
        for line in adb("shell", "pm", "path", PACKAGE).splitlines()
        if line.startswith("package:")
    ]
    if not paths:
        parser.error("No installed LinkedIn APK paths were returned.")
    args.output.mkdir(parents=True, exist_ok=True)
    files = []
    for index, remote in enumerate(paths):
        if not remote.startswith("/data/app/") or not remote.endswith(".apk"):
            parser.error("Unexpected package-manager APK path.")
        local = args.output / f"{index:02d}-{Path(remote).name}"
        if local.exists():
            parser.error(f"Output already exists: {local}; use a fresh output directory.")
        adb("pull", remote, str(local))
        files.append({"file": local.name, "sha256": hashlib.sha256(local.read_bytes()).hexdigest()})
    (args.output / "provenance.json").write_text(
        json.dumps(
            {
                "package": PACKAGE,
                "installer": "com.android.vending",
                "files": files,
                "note": "Installer metadata and pulled hashes; independently verify APK signing certificates.",
            },
            indent=2,
        )
        + "\n"
    )
    print(json.dumps({"pulled": len(files), "output": str(args.output)}))


if __name__ == "__main__":
    main()
