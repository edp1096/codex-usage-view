#!/usr/bin/env bash
set -euo pipefail

cd -- "$(dirname -- "$(realpath -- "${BASH_SOURCE[0]}")")"
arch=$(go env GOHOSTARCH)
case "$arch" in
    amd64) package_arch=x64 ;;
    arm64) package_arch=arm64 ;;
    *) echo "Unsupported Linux architecture: $arch" >&2; exit 1 ;;
esac
export GOOS=linux GOARCH="$arch" CGO_ENABLED=1

go test -count=1 ./...
go vet ./...

mkdir -p dist
stage=$(mktemp -d)
archive=
cleanup() {
    rm -f -- "$stage"/{CodexUsageView,README.md,NOTICES.txt,licenses}
    rmdir -- "$stage"
    if [[ -n $archive ]]; then rm -f -- "$archive"; fi
}
trap cleanup EXIT

go build -trimpath -ldflags '-s -w' -o "$stage/CodexUsageView" .
install -m 644 README.md "$stage/README.md"

# Collect module and package notices, including nested licenses for the
# Material icons and HarfBuzz. Exclude test-only and Windows-only modules.
go list -deps -f '{{with .Module}}{{if not .Main}}{{.Path}}@{{.Version}}{{"\t"}}{{.Dir}}{{"\n"}}{{$.ImportPath}}{{"\t"}}{{$.Dir}}{{end}}{{end}}' . |
    LC_ALL=C sort -u > "$stage/licenses"
shopt -s nullglob
declare -A seen=()
{
    printf 'Go / LICENSE\n\n'
    cat "$(go env GOROOT)/LICENSE"
    while IFS=$'\t' read -r name dir; do
        [[ -n $dir ]] || continue
        for f in "$dir"/{LICENSE*,LICENCE*,COPYING*,NOTICE*}; do
            [[ -f $f && -z ${seen["$f"]:-} ]] || continue
            seen["$f"]=1
            printf '\n\n%s / %s\n\n' "$name" "${f##*/}"
            cat "$f"
        done
    done < "$stage/licenses"
} > "$stage/NOTICES.txt"

release="dist/CodexUsageView-linux-$package_arch.tar.gz"
archive=$(mktemp dist/.usageview-linux-XXXXXXXX)
files=(CodexUsageView README.md NOTICES.txt)
chmod 755 "$stage/CodexUsageView"
chmod 644 "$stage/NOTICES.txt"
tar --owner=0 --group=0 --numeric-owner -czf "$archive" -C "$stage" "${files[@]}"
tar -tzf "$archive" | diff -u <(printf '%s\n' "${files[@]}") -
chmod 644 "$archive"
mv -fT -- "$archive" "$release"
archive=
sha256sum "$release"
