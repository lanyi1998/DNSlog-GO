#!/bin/bash
set -euo pipefail

cd "$(dirname "$0")"
mkdir -p build

build_archive() {
    local os="$1" arch="$2" target="$3" binary="$4" archive="$5"
    shift 5

    mkdir -p "$(dirname "$binary")"
    env CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" go build -o "$binary" "./cmd/$target"
    rm -f "$archive"
    zip -j "$archive" "$binary" "$@"
}

for target in macos-arm64 macos-amd64 linux-amd64 windows-amd64; do
    os="${target%%-*}"
    arch="${target##*-}"
    label="$os"
    suffix=""

    case "$os" in
        macos) os=darwin ;;
        windows) os=windows; suffix=.exe ;;
    esac
    # amd64 保持原有文件名，arm64 追加后缀
    [ "$arch" = amd64 ] || label="$label-$arch"

    build_archive "$os" "$arch" server "build/dnslog-$label$suffix" "build/dnslog-$label.zip" config.yaml
    build_archive "$os" "$arch" dnslog-cli "build/cli-$label/dnslog-cli$suffix" "build/dnslog-cli-$label.zip"
done
