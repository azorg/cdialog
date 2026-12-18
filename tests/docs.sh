#!/usr/bin/env bash
# File: "docs.sh"
# spec: REQ-DOC-001
# Проверка учтённости/актуальности текстовых документов.
set -uo pipefail
ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
cd "$ROOT" || exit 2
fail=0
need=(README.md AGENTS.md TODO.md PLAN.md VERSION.txt
      IDEA.md IDEA.pdf
      doc/CODING-STANDARD.md doc/man/cdialog.1
      doc/SPEC/SPEC.md doc/SPEC/README.md
      doc/SPEC/SPEC-A-architecture.md doc/SPEC/SPEC-B-data-model.md
      doc/SPEC/SPEC-C-domain-rules.md doc/SPEC/SPEC-D-interfaces.md
      doc/SPEC/SPEC-E-nfr.md doc/SPEC/SPEC-F-security.md
      doc/SPEC/SPEC-G-test-basis.md doc/SPEC/SPEC-H-traceability.md
      doc/SPEC/SPEC-I-open-issues.md doc/SPEC/SPEC-J-external-norms.md
      doc/SPEC/SPEC-N-doc-tree.md doc/SPEC/SPEC-O-contracts.md
      doc/SPEC/SPEC-R-tools.md doc/SPEC/SPEC-S-certification.md
      doc/SPEC/SPEC-U-normative-refs.md
      doc/ai/README.md doc/ai/STATE.md doc/ai/STRUCTURE.md
      doc/ai/PARITY-MATRIX.md doc/ai/index/TRACE.txt
      doc/ai/debt/TECH-DEBT.md doc/ai/quality/DECISIONS.md
      doc/ai/audit/README.md doc/ai/audit/0001.docs-completeness.md
      doc/ai/audit/0002.tech-debt-closure.md
      doc/ai/quality/TERMINAL-PROTOCOL.md
      doc/ai/plans/README.md doc/ai/bugs/README.md
      templates/bug.md templates/external-audit.md
      templates/external-audit-report.md
      doc/ai/plans/0006.plan-ai-rnd-audit-process.md
      doc/ai/plans/0006.findings.md
      doc/SPEC/SPEC-T-debt.md doc/ai/debt/TECH-DEBT.md
      doc/ai/debt/README.md templates/debt.md tests/debt-gate.sh
      doc/ai/plans/0007.plan-ai-rnd-debt-management.md
      doc/ai/plans/0007.findings.md)
for f in "${need[@]}"; do
    [ -s "$f" ] || { echo "MISSING: $f" >&2; fail=1; }
done
[ -e SPEC.txt ] && { echo "STALE: root SPEC.txt (канон doc/SPEC)" >&2; fail=1; }
[ -e IDEA.txt ] && { echo "STALE: root IDEA.txt (канон doc/SPEC)" >&2; fail=1; }
v=$(head -n1 VERSION.txt | tr -d '[:space:]')
grep -q "версия $v" README.md || { echo "README: no version $v" >&2; fail=1; }
grep -q "Версия: $v" doc/SPEC/SPEC.md || { echo "SPEC: no version $v" >&2; fail=1; }
grep -q "Версия: $v" doc/ai/STATE.md || { echo "STATE: no version $v" >&2; fail=1; }
grep -q 'doc/SPEC/SPEC.md' README.md || { echo "README: no SPEC link" >&2; fail=1; }
grep -q 'PARITY-MATRIX' doc/ai/README.md || { echo "doc/ai/README: no PARITY-MATRIX" >&2; fail=1; }
grep -q 'debt' doc/ai/README.md || { echo "doc/ai/README: no debt" >&2; fail=1; }
[ -s doc/ai/DOCS-INVENTORY.txt ] || { echo "MISSING: doc/ai/DOCS-INVENTORY.txt" >&2; fail=1; }
for f in "${need[@]}"; do
    grep -qF "$f" doc/ai/DOCS-INVENTORY.txt || { echo "INVENTORY: no $f" >&2; fail=1; }
done
if [ "$fail" -ne 0 ]; then echo "docs-check: FAIL"; exit 1; fi
echo "docs-check: OK (version $v, $((${#need[@]})) docs)"
