#!/usr/bin/env bash
# File: "docs.sh"
# spec: REQ-DOC-001
# Проверка учтённости/актуальности текстовых документов.
set -uo pipefail
ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
cd "$ROOT" || exit 2
fail=0
need=(README.md AGENTS.md TODO.txt PLAN.md VERSION.txt
      doc/CODING-STANDARD.txt doc/man/cdialog.1
      doc/SPEC/SPEC.txt doc/SPEC/IDEA.txt doc/SPEC/README.txt
      doc/SPEC/SPEC-A-architecture.txt doc/SPEC/SPEC-B-data-model.txt
      doc/SPEC/SPEC-C-domain-rules.txt doc/SPEC/SPEC-D-interfaces.txt
      doc/SPEC/SPEC-E-nfr.txt doc/SPEC/SPEC-F-security.txt
      doc/SPEC/SPEC-G-test-basis.txt doc/SPEC/SPEC-H-traceability.txt
      doc/SPEC/SPEC-I-open-issues.txt doc/SPEC/SPEC-J-external-norms.txt
      doc/SPEC/SPEC-N-doc-tree.txt doc/SPEC/SPEC-O-contracts.txt
      doc/SPEC/SPEC-R-tools.txt doc/SPEC/SPEC-S-certification.txt
      doc/SPEC/SPEC-U-normative-refs.txt
      doc/ai/README.txt doc/ai/STATE.txt doc/ai/STRUCTURE.txt
      doc/ai/PARITY-MATRIX.txt doc/ai/index/TRACE.txt
      doc/ai/debt/TECH-DEBT.txt doc/ai/quality/DECISIONS.txt
      doc/ai/plans/README.txt doc/ai/bugs/README.txt)
for f in "${need[@]}"; do
    [ -s "$f" ] || { echo "MISSING: $f" >&2; fail=1; }
done
[ -e SPEC.txt ] && { echo "STALE: root SPEC.txt (канон doc/SPEC)" >&2; fail=1; }
[ -e IDEA.txt ] && { echo "STALE: root IDEA.txt (канон doc/SPEC)" >&2; fail=1; }
v=$(head -n1 VERSION.txt | tr -d '[:space:]')
grep -q "версия $v" README.md || { echo "README: no version $v" >&2; fail=1; }
grep -q "Версия: $v" doc/SPEC/SPEC.txt || { echo "SPEC: no version $v" >&2; fail=1; }
grep -q "Версия: $v" doc/ai/STATE.txt || { echo "STATE: no version $v" >&2; fail=1; }
grep -q 'doc/SPEC/SPEC.txt' README.md || { echo "README: no SPEC link" >&2; fail=1; }
grep -q 'PARITY-MATRIX' doc/ai/README.txt || { echo "doc/ai/README: no PARITY-MATRIX" >&2; fail=1; }
grep -q 'debt' doc/ai/README.txt || { echo "doc/ai/README: no debt" >&2; fail=1; }
[ -s doc/ai/DOCS-INVENTORY.txt ] || { echo "MISSING: doc/ai/DOCS-INVENTORY.txt" >&2; fail=1; }
for f in "${need[@]}"; do
    grep -qF "$f" doc/ai/DOCS-INVENTORY.txt || { echo "INVENTORY: no $f" >&2; fail=1; }
done
if [ "$fail" -ne 0 ]; then echo "docs-check: FAIL"; exit 1; fi
echo "docs-check: OK (version $v, $((${#need[@]})) docs)"
