#!/usr/bin/env bash
# File: "docs-completeness.sh"
# spec: REQ-DOC-001, REQ-DOC-002
#
# Формальная проверка полноты документации:
#   - man/help/руководство содержат все виджеты;
#   - man/help содержат все опции dialog (если dialog установлен);
#   - руководство содержит снимок каждого виджета;
#   - ссылки на изображения существуют и не пусты;
#   - нет устаревших формулировок («подмножество», «базово», P2-debt).
set -uo pipefail
ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
cd "$ROOT" || exit 2
fail=0
say() { printf '%s\n' "$*" >&2; }
bad() { say "FAIL: $*"; fail=1; }

MAN=doc/man/cdialog.1
MANUAL=doc/release/cdialog.md
HELP_BIN=bin/cdialog
IMGDIR=doc/release/images

WIDGETS=(menu checklist radiolist inputmenu buildlist treeview inputbox
    passwordbox form mixedform passwordform textbox editbox tailbox
    tailboxbg fselect dselect calendar timebox rangebox gauge mixedgauge
    pause programbox progressbox prgbox yesno msgbox infobox)

# 1. Обязательные файлы и размер руководства.
for f in "$MAN" "$MANUAL" "$IMGDIR" doc/release/release-docs.tsv; do
    [ -e "$f" ] || bad "missing $f"
done
lines=$(wc -l < "$MANUAL" 2>/dev/null || echo 0)
[ "$lines" -ge 800 ] || bad "$MANUAL too short ($lines lines, need >=800)"
say "manual: $lines lines"

# 2. Все виджеты есть в man/help/руководстве.
man_txt=$(sed 's/\\-/-/g' "$MAN")
[ -x "$HELP_BIN" ] || go build -o "$HELP_BIN" ./cmd/cdialog >/dev/null 2>&1
help_txt=$("$HELP_BIN" --help 2>/dev/null || true)
for w in "${WIDGETS[@]}"; do
    grep -q -- "--$w" "$MANUAL" || bad "manual: no --$w"
    grep -q -- "--$w" <<<"$man_txt" || bad "man: no --$w"
    grep -q -- "--$w" <<<"$help_txt" || bad "help: no --$w"
done

# 3. Все опции dialog есть в man и help (если dialog доступен).
if command -v dialog >/dev/null 2>&1; then
    dialog --help 2>/dev/null | grep -oE '\-\-[a-z][a-z0-9-]+' | sort -u > /tmp/dlgopts.$$ 
    while read -r opt; do
        grep -q -- "$opt" <<<"$man_txt" || bad "man: no option $opt"
        grep -q -- "$opt" <<<"$help_txt" || bad "help: no option $opt"
    done < /tmp/dlgopts.$$
    rm -f /tmp/dlgopts.$$
else
    say "note: dialog not installed; option list check skipped"
fi

# 4. Снимки: каждый виджет имеет изображение, каждая ссылка существует.
if ! bash scripts/make-screenshots.sh --check >/dev/null 2>&1; then
    bad "screenshots check failed (scripts/make-screenshots.sh --check)"
fi
refs=$(grep -oE 'images/[a-z0-9_-]+\.png' "$MANUAL" | sort -u)
for w in "${WIDGETS[@]}"; do
    grep -q "images/$w.png" "$MANUAL" || bad "manual: no screenshot for $w"
    [ -s "$IMGDIR/$w.png" ] || bad "missing image $IMGDIR/$w.png"
    [ "$(stat -c%s "$IMGDIR/$w.png" 2>/dev/null || echo 0)" -ge 1500 ] ||
        bad "image too small: $IMGDIR/$w.png"
done
while read -r ref; do
    [ -s "doc/release/$ref" ] || bad "broken image link $ref"
done <<<"$refs"

# Ширина вставки подобрана под размер основного текста (4..16 см).
python3 - "$MANUAL" <<'PY'
import re, sys
text = open(sys.argv[1], encoding="utf-8").read()
vals = [float(x) for x in re.findall(
    r"images/[^\s)]+\.png\)\{width=([0-9.]+)cm\}", text)]
if len(vals) != 29:
    print("FAIL: image width attrs: %d, want 29" % len(vals), file=sys.stderr)
    sys.exit(1)
if min(vals) < 4 or max(vals) > 16:
    print("FAIL: image width %.2f..%.2f cm out of 4..16" %
          (min(vals), max(vals)), file=sys.stderr)
    sys.exit(1)
PY
[ $? -eq 0 ] || fail=1

# 5. Нет устаревших формулировок в пользовательских документах.
for f in README.md "$MANUAL" "$MAN"; do
    for word in 'подмножеств' 'базово' 'P2' 'TODO/debt'; do
        grep -qi -- "$word" "$f" && bad "$f: stale wording '$word'"
    done
done

# 6. Если собран PDF - проверить объём.
pdf=$(find dist/docs -name cdialog.pdf -type f 2>/dev/null | head -n1)
if [ -n "$pdf" ] && command -v pdfinfo >/dev/null 2>&1; then
    pages=$(pdfinfo "$pdf" 2>/dev/null | awk '/^Pages:/{print $2}')
    [ "${pages:-0}" -ge 10 ] || bad "$pdf: only ${pages:-0} pages"
    say "pdf: ${pages:-0} pages"
fi

if [ "$fail" -ne 0 ]; then say "docs-completeness: FAIL"; exit 1; fi
echo "docs-completeness: OK (${#WIDGETS[@]} widgets, $(wc -l < "$MANUAL") lines manual, $(ls "$IMGDIR"/*.png | wc -l) images)"
