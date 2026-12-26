#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
export CGO_ENABLED=0 GOTOOLCHAIN=local GOFLAGS=-buildvcs=false
mkdir -p dist
git archive --format=tar HEAD | gzip -n >dist/zsync-source.tar.gz
cp dist/zsync-source.tar.gz cmd/zsync/source.tar.gz
GOOS=windows GOARCH=amd64 go build -mod=vendor -trimpath -ldflags="-s -w" -o dist/zsync.exe ./cmd/zsync
(cd dist && sha256sum zsync.exe zsync-source.tar.gz > SHA256SUMS)
