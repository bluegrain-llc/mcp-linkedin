#!/usr/bin/env bash
# Release archives are built on Linux with GNU tar; the binaries run standalone.
set -euo pipefail

project_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$project_root"
export CGO_ENABLED=0
export GOFLAGS=-mod=readonly
version="$(go run -buildvcs=false ./cmd/mcp-linkedin version)"
if [[ ! "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
  printf 'Invalid binary version.\n' >&2
  exit 1
fi
if [[ -n "${RELEASE_TAG:-}" && "$RELEASE_TAG" != "v$version" ]]; then
  printf 'Release tag must match binary version v%s.\n' "$version" >&2
  exit 1
fi

commit="$(git rev-parse HEAD 2>/dev/null || printf 'uncommitted')"
staging="$(mktemp -d)"
trap 'rm -rf "$staging"' EXIT
mkdir -p dist "$staging/licenses"
cp "$(go env GOROOT)/LICENSE" "$staging/licenses/go-LICENSE.txt"
go mod download
while IFS='|' read -r module directory; do
  [[ "$module" == github.com/bluegrain-llc/mcp-linkedin || -z "$directory" ]] && continue
  for license in "$directory"/LICENSE* "$directory"/COPYING* "$directory"/NOTICE*; do
    if [[ -f "$license" ]]; then
      cp "$license" "$staging/licenses/${module//\//_}_$(basename "$license")"
    fi
  done
done < <(go list -m -f '{{.Path}}|{{.Dir}}' all)

archives=()
for target in linux/amd64 linux/arm64 darwin/amd64 darwin/arm64; do
  target_os="${target%/*}"
  target_arch="${target#*/}"
  package="mcp-linkedin_${version}_${target_os}_${target_arch}"
  directory="$staging/$package"
  mkdir -p "$directory/docs/api"
  GOOS="$target_os" GOARCH="$target_arch" go build -buildvcs=false -trimpath \
    -ldflags='-s -w' -o "$directory/mcp-linkedin" ./cmd/mcp-linkedin
  cp README.md "$directory/"
  cp docs/api/contracts.json docs/api/client-api-specification.md "$directory/docs/api/"
  cp -R "$staging/licenses" "$directory/THIRD_PARTY_LICENSES"
  printf 'version: %s\ncommit: %s\ntarget: %s\n' "$version" "$commit" "$target" > "$directory/BUILDINFO.txt"
  cat > "$directory/INSTALL.txt" <<'EOF'
The mcp-linkedin executable requires no Go or Python installation.

./mcp-linkedin version
./mcp-linkedin serve
./mcp-linkedin auth login --account personal

Enter credentials only in your own interactive terminal. Writes are disabled by
default. Native authentication and account operations remain live unverified.

Full documentation and the static API inventory:
https://github.com/bluegrain-llc/mcp-linkedin
EOF
  tar --sort=name --mtime=@0 --owner=0 --group=0 --numeric-owner \
    -C "$staging" -cf - "$package" | gzip -n > "dist/$package.tar.gz"
  archives+=("$package.tar.gz")
  if [[ "$target" == linux/amd64 ]]; then
    test "$("$directory/mcp-linkedin" version)" = "$version"
  fi
done
(cd dist && sha256sum "${archives[@]}" > SHA256SUMS && sha256sum --check SHA256SUMS)
