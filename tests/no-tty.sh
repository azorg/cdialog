#!/usr/bin/env bash
# File: "no-tty.sh"
# spec: REQ-CLI-003
# origin: bugs/0002
# Регресс: без /dev/tty cdialog возвращает 255 и не паникует.
set -uo pipefail
ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
BIN="$ROOT/bin/cdialog"
[ -x "$BIN" ] || { echo "SKIP: no $BIN"; exit 0; }
out=$("$BIN" --stdout --passwordbox "pass?" 0 0 </dev/null 2>&1)
code=$?
if [ "$code" -ne 255 ]; then
    echo "FAIL: no tty code=$code (want 255), output: $out" >&2
    exit 1
fi
case "$out" in
    *panic*|*"close of nil channel"*) echo "FAIL: panic on no tty: $out" >&2; exit 1 ;;
esac
echo "PASS: no tty -> 255 without panic"
