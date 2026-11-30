# Reproducing the Android client inventory

The Go runtime does not need these tools. Offline extraction uses Python 3.11+ with `androguard==4.1.4`, an Android SDK `adb`, `readelf`, and optionally JADX for bounded, targeted class decompilation. APKs and tool binaries are ignored; metadata, signatures, and recovered declarations are retained.

Pull the official Google Play installation from the user's connected device:

```sh
python3 scripts/pull_play_apk.py --adb /path/to/adb --serial DEVICE_SERIAL --output research/artifacts/play
```

Install the optional research dependencies in an isolated environment, or use uv without a Python project:

```sh
uv run --no-project --with androguard==4.1.4 python scripts/extract_client_api.py --help
uv run --no-project --with androguard==4.1.4 python scripts/extract_client_api.py research/artifacts/play/*.apk --database research/artifacts/client-api-rebuild.sqlite3 --output docs/api/inventory
python3 scripts/build_api_catalog.py --database research/artifacts/client-api-rebuild.sqlite3 --output docs/api
```

Use `--help` for extractor flags when updating the extraction. The database can exceed 1 GB. The extractor indexes all DEX definitions, methods, field declarations, constants, calls, and linear register evidence; it does not execute the app or prove backend behavior. Merged methods and switch branches can yield method-wide candidate variable bindings. The catalog explicitly flags ambiguous transports. Repeated map assignments are retained as evidence.

The specification and golden wire cases are manually reviewed and are not overwritten by catalog generation. Review changes in app version, query IDs, model declarations, headers, and transport behavior before updating the Go implementation or fixtures. Never use generated expected values from the client to approve its own encoder.

Input provenance: [Play installation](play-provenance.json), [signatures](play-signatures.json), [APK metadata](play-apk-evidence.json), and [coverage](../docs/api/inventory/coverage.json). See [the specification](../docs/api/client-api-specification.md) for precise evidence levels and limits.
