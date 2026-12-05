#!/bin/sh
set -e

exec md2html \
  --host "${MD2HTML_HOST:-0.0.0.0}" \
  --port "${MD2HTML_PORT:-8080}" \
  "$@"
