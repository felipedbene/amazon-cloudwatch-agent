#!/bin/sh
# haiku/build.sh OUTDIR -- build amazon-cloudwatch-agent, config-translator and
# config-downloader for haiku/arm64 (cross from Linux or natively).
#
# Needs the haiku/arm64 Go toolchain first on PATH (korli/go go1.26.1-haiku1 plus
# every felipedbene/Haiku-Graviton graviton/go-arm64/patches/0*.patch). See
# haiku/HAIKU.md.
#
# Third-party fixes are not vendored. haiku/overlay.txt lists files to add to
# (or replace in) a few modules. For each such module this script copies the
# version go.mod selects out of the module cache into OUTDIR/mods, puts the
# files in, and builds with a copy of go.mod (-modfile) that replaces the module
# with that copy. The checked-in go.mod and go.sum are not touched, and every
# other module still comes from the module cache, checked against go.sum.
set -eu

[ $# -eq 1 ] || { echo "usage: haiku/build.sh OUTDIR" >&2; exit 2; }
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
mkdir -p "$1"
OUT="$(cd "$1" && pwd)"
die() { echo "haiku/build.sh: $*" >&2; exit 1; }

export GOOS=haiku GOARCH=arm64 CGO_ENABLED=0 GOTOOLCHAIN=local
cd "$ROOT"
[ "$(go env GOOS)" = haiku ] || die "go does not target haiku"

MODS="$OUT/mods"
MODFILE="$OUT/go.haiku.mod"
rm -rf "$MODS"
mkdir -p "$MODS"
cp go.mod "$MODFILE"
cp go.sum "$OUT/go.haiku.sum"

LIST="$OUT/overlay.list"
grep -v '^[[:space:]]*\(#\|$\)' haiku/overlay.txt > "$LIST"
for mod in $(awk '{print $1}' "$LIST" | sort -u); do
	mv="$(go list -m -f '{{.Path}}@{{.Version}} {{.Dir}}' "$mod")" || die "module $mod is not in the build"
	ver="${mv%% *}"; dir="${mv#* }"
	[ -d "$dir" ] || die "module $ver has no directory (run go mod download)"
	dst="$MODS/$ver"
	mkdir -p "$(dirname "$dst")"
	cp -R "$dir" "$dst"
	chmod -R u+w "$dst"
	# A replacement directory needs a go.mod; pre-modules releases have none.
	[ -f "$dst/go.mod" ] || printf 'module %s\n' "$mod" > "$dst/go.mod"
	go mod edit -modfile="$MODFILE" -replace "$mod=$dst"
	echo "patched $ver"
done
while read -r mod rel src; do
	[ -f "haiku/overlay/$src" ] || die "missing haiku/overlay/$src"
	ver="$(go list -modfile="$MODFILE" -m -f '{{.Replace.Path}}' "$mod")"
	cp "haiku/overlay/$src" "$ver/$rel"
done < "$LIST"

VERSION="${VERSION:-$(git describe --tags --always)}"
LDFLAGS="-s -w -X github.com/aws/amazon-cloudwatch-agent/cfg/agentinfo.VersionStr=$VERSION"
# config-downloader fetches a JSON config (ssm:<parameter>, file:, default)
# for amazon-cloudwatch-agent-ctl fetch-config / append-config.
for cmd in amazon-cloudwatch-agent config-translator config-downloader; do
	echo "== $cmd =="
	go build -modfile="$MODFILE" -trimpath -ldflags "$LDFLAGS" -o "$OUT/$cmd" "./cmd/$cmd"
done
# The agent reads its version from CWAGENT_VERSION next to the binary
# (internal/version), as upstream's packages ship it; install it alongside.
printf '%s\n' "${VERSION#v}" > "$OUT/CWAGENT_VERSION"
echo "== built $VERSION for haiku/arm64 in $OUT =="
