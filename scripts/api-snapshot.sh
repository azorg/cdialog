#!/usr/bin/env bash
# File: "api-snapshot.sh"
set -uo pipefail
ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd); cd "$ROOT" || exit 2
SNAP=${SNAP:-doc/SPEC/SPEC-contracts.snapshot}
PKGS=(. ./cmd/cdialog)
gen() { local p; for p in "${PKGS[@]}"; do echo "================================================================"; echo "PACKAGE $p"; echo "================================================================"; go doc -all "$p" 2>/dev/null || return 1; echo; done; }
if [ "${1:-}" = "--write" ]; then
  tmp=$(mktemp); trap 'rm -f "$tmp"' EXIT; gen > "$tmp" || exit 2
  { echo "cdialog                                 СНИМОК КОНТРАКТОВ (СГЕНЕРИРОВАНО)";
    echo "doc/SPEC/SPEC-contracts.snapshot        Дата: $(date -u +%Y-%m-%d)";
    echo "Ревизия: $(git rev-parse --short HEAD 2>/dev/null || echo no-git)  Инструмент: go doc -all";
    echo "DO NOT EDIT: scripts/api-snapshot.sh --write."; echo; cat "$tmp"; } > "$SNAP"
  echo "api-snapshot: written $SNAP"; exit 0
fi
[ -f "$SNAP" ] || { echo "api-snapshot: missing $SNAP" >&2; exit 2; }
tmp=$(mktemp); old=$(mktemp); trap 'rm -f "$tmp" "$old"' EXIT
gen > "$tmp" || exit 2
tail -n +6 "$SNAP" > "$old"
diff -u "$old" "$tmp" >/tmp/api.diff || { echo "api-snapshot: API changed; run --write" >&2; sed -n '1,60p' /tmp/api.diff >&2; exit 1; }
echo "api-check: ok"
