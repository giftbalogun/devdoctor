#!/usr/bin/env sh
set -eu

go build -trimpath -o bin/devdoctor ./cmd/devdoctor
