#!/usr/bin/env sh
set -eu
go build -mod=vendor -o /tmp/h2flow ./cmd/h2flow
