#!/bin/sh
# ARA 489 — Validador BR: compila (só stdlib) e repassa o comando.
set -e
cd "$(dirname "$0")"
exec go run . "$@"
