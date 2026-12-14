#!/usr/bin/env bash
# File: "trace.sh"
set -uo pipefail
ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd); cd "$ROOT" || exit 2
OUT=${TRACE_OUT:-doc/ai/index/TRACE.txt}
check_coverage() {
    python3 - "$ROOT" <<'PY'
import re, sys
root = sys.argv[1]
def ids(path):
    try:
        text = open(path, encoding="utf-8").read()
    except OSError:
        return set()
    return set(re.findall(r"\b(?:REQ-[A-Z]+-[0-9]{3}|INV-[0-9]{3})\b", text))
spec = ids(root + "/doc/SPEC/SPEC.md")
trace = ids(root + "/doc/ai/index/TRACE.txt")
missing = sorted(spec - trace)
if missing:
    print("trace: uncovered requirements: " + ", ".join(missing), file=sys.stderr)
    sys.exit(1)
print("trace-coverage: OK (%d ids)" % len(spec))
PY
}

gen() { python3 - "$ROOT" <<'PY'
import glob, os, re, sys
root=sys.argv[1]; rows=[]
for path in sorted(glob.glob(os.path.join(root,'**','*_test.go'),recursive=True)):
    rel=os.path.relpath(path,root)
    if rel.startswith(('vendor/','doc/','build/','bin/')): continue
    lines=open(path,encoding='utf-8',errors='replace').read().splitlines(); spec=[]
    for line in lines:
        m=re.match(r'\s*//\s*spec:\s*(.+)$',line)
        if m: spec.extend(x.strip() for x in m.group(1).split(',') if x.strip()); continue
        m=re.match(r'\s*//\s*origin:\s*(.+)$',line)
        origin=[x.strip() for x in m.group(1).split(',') if x.strip()] if m else []
        f=re.match(r'func\s+(Test(?!Main)\w+)\(',line)
        if f and spec:
            for tid in spec: rows.append((tid,f'{rel}:{f.group(1)}',','.join(origin)))
            spec=[]; origin=[]
print('cdialog — матрица трассировки (сгенерировано scripts/trace.sh; DO NOT EDIT)')
print(); print('Требование | Тест | Происхождение'); print('-----------|-----|--------------')
for tid,test,org in sorted(set(rows)): print(f'{tid} | {test} | {org or "-"}')
PY
}
if [ "${1:-}" = "--write" ]; then gen > "$OUT.tmp" && mv "$OUT.tmp" "$OUT"; echo "trace: written $OUT"; check_coverage; exit $?; fi
[ -f "$OUT" ] || { echo "trace: missing $OUT" >&2; exit 2; }
gen > "$OUT.tmp"; diff -u "$OUT" "$OUT.tmp" >/tmp/trace.diff || { echo "trace: stale; run --write" >&2; sed -n '1,60p' /tmp/trace.diff >&2; rm -f "$OUT.tmp"; exit 1; }
rm -f "$OUT.tmp"; echo "trace-check: ok"; check_coverage
