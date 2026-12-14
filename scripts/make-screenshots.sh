#!/usr/bin/env bash
# File: "make-screenshots.sh"
#
# Генерация снимков экрана для doc/release/cdialog.md: каждый виджет
# запускается в tmux, экран захватывается, превращается в SVG (текст
# моноширинным шрифтом) и PNG через LibreOffice.
#
# Использование: scripts/make-screenshots.sh [--check]
# Требует: tmux, soffice, python3, bin/cdialog. --check только проверяет
# наличие/размер готовых PNG (для CI без графических инструментов).

set -euo pipefail
ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
cd "$ROOT" || exit 2
OUT="$ROOT/doc/release/images"
TMP=$(mktemp -d "${TMPDIR:-/tmp}/cdialog-shots.XXXXXX")
trap 'rm -rf "$TMP"' EXIT
CHECK=0
[ "${1:-}" = "--check" ] && CHECK=1

if [ "$CHECK" -eq 1 ]; then
    fail=0
    for f in "$OUT"/*.png; do
        [ -s "$f" ] || { echo "MISSING: $f" >&2; fail=1; }
        [ "$(stat -c%s "$f")" -ge 1500 ] || {
            echo "TOO SMALL: $f" >&2; fail=1; }
    done
    [ "$fail" -eq 0 ] || exit 1
    echo "screenshots-check: OK ($(ls "$OUT"/*.png | wc -l) images)"
    exit 0
fi

for t in tmux soffice python3; do
    command -v "$t" >/dev/null || { echo "FAIL: $t not found" >&2; exit 1; }
done
make build >/dev/null 2>&1 || { echo "FAIL: build failed" >&2; exit 1; }
BIN="$ROOT/bin/cdialog"
mkdir -p "$OUT"

# capture_text NAME COMMAND - снять экран tmux и сохранить SVG.
capture_text() {
    local name=$1 cmd=$2
    local s="shot-$$-$name" txt="$TMP/$name.txt" svg="$TMP/$name.svg"
    tmux kill-session -t "$s" 2>/dev/null || true
    tmux new-session -d -s "$s" -x 100 -y 30 "$cmd" 2>/dev/null || {
        echo "FAIL: tmux start $name" >&2; return 1; }
    sleep 0.9
    tmux capture-pane -p -t "$s" > "$txt" 2>/dev/null || true
    tmux kill-session -t "$s" 2>/dev/null || true
    python3 - "$txt" "$svg" <<'PY'
import html, sys
src, dst = sys.argv[1], sys.argv[2]
lines = [l.rstrip() for l in open(src, encoding='utf-8').read().splitlines()]
while lines and not lines[-1]:
    lines.pop()
while lines and not lines[0]:
    lines.pop(0)
if not lines:
    lines = ['']
# Обрезаем кадр по содержимому: убираем общие поля терминала.
nonempty = [l for l in lines if l]
left = min((len(l) - len(l.lstrip()) for l in nonempty), default=0)
right = max((len(l.rstrip()) for l in nonempty), default=0)
lines = [l[left:right] for l in lines]
width = max(1, max(len(l) for l in lines))
font, size, lh, pad = 14, 26, 32, 20
w = max(240, int(width * 15.6) + 2 * pad)
h = len(lines) * lh + 2 * pad
parts = [
    f'<svg xmlns="http://www.w3.org/2000/svg" width="{w}" height="{h}" '
    f'viewBox="0 0 {w} {h}">',
    f'<rect width="100%" height="100%" fill="#ffffff"/>',
    f'<rect x="1" y="1" width="{w-2}" height="{h-2}" fill="none" '
    f'stroke="#c8c8c8" stroke-width="1"/>',
    f'<g font-family="DejaVu Sans Mono, monospace" font-size="{size}" '
    f'fill="#101418" xml:space="preserve">',
]
for i, line in enumerate(lines):
    y = pad + (i + 1) * lh - 4
    parts.append(f'<text x="{pad}" y="{y}">{html.escape(line)}</text>')
parts.append('</g></svg>')
open(dst, 'w', encoding='utf-8').write('\n'.join(parts))
PY
    soffice --headless --norestore \
        -env:UserInstallation="file://$TMP/lo" \
        --convert-to png --outdir "$OUT" "$svg" >/dev/null 2>&1 || {
        echo "FAIL: convert $name" >&2; return 1; }
    [ -s "$OUT/$name.png" ] || { echo "FAIL: no $name.png" >&2; return 1; }
    sz=$(stat -c%s "$OUT/$name.png")
    [ "$sz" -ge 1500 ] || { echo "FAIL: $name.png too small ($sz)" >&2; return 1; }
    printf '  %-16s %6s bytes\n' "$name.png" "$sz"
}

shot() { # NAME args...
    local name=$1; shift
    local cmd
    printf -v cmd '%q ' "$BIN" "$@"
    capture_text "$name" "$cmd"
}

shell_shot() { # NAME COMMAND
    capture_text "$1" "$2"
}

mkdir -p "$TMP/files"
printf 'Первая строка\nВторая строка\nТретья строка\n' > "$TMP/files/example.txt"
mkdir -p "$TMP/files/dir1" "$TMP/files/dir2"
printf 'x\n' > "$TMP/files/a.txt"
printf 'y\n' > "$TMP/files/b.txt"

echo "screenshots -> $OUT"
shot menu --title "Меню" --menu "Выберите действие:" 0 0 0 \
    open "Открыть файл" save "Сохранить" quit "Выход"
shot checklist --title "Checklist" --checklist "Компоненты:" 0 0 0 \
    core "Ядро" on docs "Документация" off gui "GUI" off
shot radiolist --title "Radiolist" --radiolist "Режим:" 0 0 0 \
    fast "Быстрый" on safe "Безопасный" off
shot inputmenu --title "Inputmenu" --inputmenu "Пункты:" 0 0 0 \
    alpha "Alpha" beta "Beta"
shot buildlist --title "Buildlist" --buildlist "Перенос пунктов:" 0 0 0 \
    one "Первый" on two "Второй" off three "Третий" off
shot treeview --title "Treeview" --treeview "Дерево:" 0 0 0 \
    root "Корень" on 0 child1 "Потомок 1" off 1 child2 "Потомок 2" off 1
shot inputbox --title "Inputbox" --inputbox "Имя пользователя:" 0 0 "demo"
shot passwordbox --title "Passwordbox" --insecure --passwordbox "Пароль:" 0 0 "secret"
shot form --title "Form" --form "Параметры:" 0 0 4 \
    "Имя:" 1 1 "demo" 1 12 20 40 \
    "Путь:" 2 1 "/usr/local" 2 12 20 40
shot mixedform --title "Mixedform" --mixedform "Учётная запись:" 0 0 4 \
    "Логин:" 1 1 "user" 1 12 20 40 0 \
    "Пароль:" 2 1 "secret" 2 12 20 40 1 \
    "Группа:" 3 1 "users" 3 12 20 40 2
shot passwordform --title "Passwordform" --passwordform "Секрет:" 0 0 3 \
    "Пароль:" 1 1 "secret" 1 12 20 40
shot textbox --title "Textbox" --textbox "$TMP/files/example.txt" 0 0
shot editbox --title "Editbox" --editbox "$TMP/files/example.txt" 0 0
shot tailbox --title "Tailbox" --tailbox "$TMP/files/example.txt" 0 0
shot tailboxbg --sleep 5 --title "Tailboxbg" --tailboxbg "$TMP/files/example.txt" 0 0
shot fselect --title "Fselect" --fselect "$TMP/files/" 0 0
shot dselect --title "Dselect" --dselect "$TMP/files" 0 0
shot calendar --title "Calendar" --calendar "Дата:" 0 0 14 12 2026
shot timebox --title "Timebox" --timebox "Время:" 0 0 12 34 56
shot rangebox --title "Rangebox" --rangebox "Значение:" 0 0 0 100 50
shot mixedgauge --sleep 5 --title "Mixedgauge" --mixedgauge "Установка:" 0 0 60 \
    done "Готово" install "Установка" wait "Ожидание"
shot pause --title "Pause" --pause "Продолжение через 10 секунд..." 0 0 10
shot yesno --title "Yesno" --yesno "Продолжить установку?" 0 0
shot msgbox --title "Msgbox" --msgbox $'Установка завершена.\nНажмите OK для выхода.' 0 0
shot infobox --sleep 5 --title "Infobox" --infobox "Идёт установка..." 0 0

shell_shot programbox "printf 'line 1\nline 2\nline 3\n' | $BIN --title Programbox --programbox 'Вывод команды:' 0 0"
shell_shot progressbox "( printf 'line 1\nline 2\nline 3\n'; sleep 5 ) | $BIN --title Progressbox --progressbox 'Вывод:' 0 0"
shell_shot prgbox "$BIN --title Prgbox --prgbox 'Вывод:' \"sh -c 'printf \\\"alpha\\\\nbeta\\\\n\\\"; sleep 5'\" 0 0"
shell_shot gauge "( echo 35; sleep 5 ) | $BIN --title Gauge --gauge 'Установка...' 0 0"

# Подбираем ширину вставки так, чтобы шрифт снимка был сопоставим с
# основным текстом: PNG отрендерен при 96 dpi, вставляем в 192 dpi
# (половинный размер), максимум 16 см.
python3 - "$ROOT/doc/release/cdialog.md" "$OUT" <<'PY'
import os, re, struct, sys
manual, outdir = sys.argv[1], sys.argv[2]
text = open(manual, encoding="utf-8").read()
for name in sorted(os.listdir(outdir)):
    if not name.endswith(".png"):
        continue
    path = os.path.join(outdir, name)
    data = open(path, "rb").read(33)
    px = struct.unpack(">I", data[16:20])[0]
    cm = min(16.0, px * 2.54 / 192.0)
    pat = re.compile(r"(!\[[^\]]*\]\()images/" + re.escape(name) +
                     r"(\)\{width=)([^}]*)(\})")
    text = pat.sub(lambda m: m.group(1) + "images/" + name +
                   m.group(2) + ("%.2fcm" % cm) + m.group(4), text)
open(manual, "w", encoding="utf-8").write(text)
PY
echo "screenshots: $(ls "$OUT"/*.png | wc -l) images"
