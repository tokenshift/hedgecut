#!/bin/sh
# Builds hedgecut for every release target, writes the license notices
# that must accompany the binaries: the license of Go (whose runtime and
# standard library are compiled in) and of every module linked into them,
# and writes the SHA-256 checksums of those files.
# Fails if a module has no license file at its root.
#
# Usage: scripts/build-release.sh <output directory> <version>
# Writes hedgecut-<version>-<os>-<arch>[.exe], THIRD_PARTY_NOTICES.txt, and
# SHA256SUMS.
# Keep the output directory outside the checkout: untracked files there make
# Go stamp the binaries with a +dirty version.
set -eu

out=$1
version=$2
targets="linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64"

mkdir -p "$out"
for target in $targets; do
  os=${target%/*} arch=${target#*/} ext=""
  [ "$os" = windows ] && ext=.exe
  CGO_ENABLED=0 GOOS=$os GOARCH=$arch go build -trimpath -o "$out/hedgecut-$version-$os-$arch$ext" ./cmd/hedgecut
done

modules=$(for target in $targets; do
  GOOS=${target%/*} GOARCH=${target#*/} go list -deps -f '{{with .Module}}{{if not .Main}}{{.Path}}@{{.Version}} {{.Dir}}{{end}}{{end}}' ./cmd/hedgecut
done | sort -u)

{
  printf 'Hedgecut includes the following software, under these licenses.\n\n\n%s\n\n' "Go $(go env GOVERSION)"
  cat "$(go env GOROOT)/LICENSE"
  printf '%s\n' "$modules" | while read -r module dir; do
    [ -n "$module" ] || continue
    licenses=$(find "$dir" -maxdepth 1 -type f \( -iname 'LICENSE*' -o -iname 'LICENCE*' -o -iname 'COPYING*' \) | sort)
    if [ -z "$licenses" ]; then
      echo "No license file found for $module in $dir" >&2
      exit 1
    fi
    printf '\n\n%s\n\n' "$module"
    for license in $licenses; do cat "$license"; done
  done
} > "$out/THIRD_PARTY_NOTICES.txt"

# sha256sum is missing from macOS, and shasum from some Linux installs.
if command -v sha256sum >/dev/null; then sha256=sha256sum; else sha256="shasum -a 256"; fi
(cd "$out" && $sha256 hedgecut-"$version"-* THIRD_PARTY_NOTICES.txt > SHA256SUMS)
