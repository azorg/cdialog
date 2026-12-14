#!/usr/bin/env bash
# File: "matrix-dialog.sh"
#
# Дифференциальная матрица cdialog против системного dialog(1) 1.3:
# одинаковые аргументы и клавиши -> одинаковый код возврата и stdout.
# TUI рисуется в tmux; сравниваются только результат и код.
#
#   tests/matrix-dialog.sh [--verbose]
# Требует dialog, tmux, bin/cdialog. Отсутствие инструментов - FAIL.

set -uo pipefail
ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
cd "$ROOT" || exit 2
VERBOSE=0
[ "${1:-}" = "--verbose" ] && VERBOSE=1

for t in dialog tmux; do
    command -v "$t" >/dev/null || { echo "FAIL: $t not found"; exit 1; }
done
make build >/dev/null 2>&1 || { echo "FAIL: build failed"; exit 1; }

TMP=$(mktemp -d "${TMPDIR:-/tmp}/cdialog-matrix.XXXXXX") || exit 2
trap 'rm -rf "$TMP"' EXIT
pass=0 fail=0

run_tui() { # bin name keys... -- args...
    local bin=$1 name=$2; shift 2
    local keys=()
    while [ "$1" != "--" ]; do keys+=("$1"); shift; done
    shift
    local s="mx-$$-$name"
    local out="$TMP/$name.out" code="$TMP/$name.code"
    rm -f "$out" "$code"
    local cmd
    printf -v cmd '%q ' "$bin" "$@"
    tmux kill-session -t "$s" 2>/dev/null || true
    tmux new-session -d -s "$s" "$cmd >'$out' 2>/dev/null; echo \$? >'$code'" || return 2
    sleep 0.4
    local k
    for k in "${keys[@]}"; do
        case "$k" in
            Enter|Escape|Tab|BTab|Down|Up|Left|Right|Space|PgUp|PgDn|Home|End|BSpace|DC) tmux send-keys -t "$s" "$k" ;;
            *) tmux send-keys -t "$s" -l "$k" ;;
        esac
        sleep 0.12
    done
    local i
    for i in $(seq 1 50); do [ -s "$code" ] && break; sleep 0.1; done
    tmux kill-session -t "$s" 2>/dev/null || true
    [ -s "$code" ] || { echo "FAIL $name: timeout"; return 1; }
    return 0
}

case_run() { # name keys... -- args...
    local name=$1; shift
    run_tui dialog "d-$name" "$@" || { fail=$((fail+1)); return; }
    local dcode dout
    dcode=$(cat "$TMP/d-$name.code"); dout=$(cat "$TMP/d-$name.out" 2>/dev/null)
    run_tui "$ROOT/bin/cdialog" "c-$name" "$@" || { fail=$((fail+1)); return; }
    local ccode cout
    ccode=$(cat "$TMP/c-$name.code"); cout=$(cat "$TMP/c-$name.out" 2>/dev/null)
    if [ "$dcode" = "$ccode" ] && [ "$dout" = "$cout" ]; then
        pass=$((pass+1)); [ "$VERBOSE" = 1 ] && echo "PASS $name (code=$dcode out=$(printf '%q' "$dout"))"
    else
        fail=$((fail+1))
        echo "FAIL $name: dialog(code=$dcode out=$(printf '%q' "$dout")) != cdialog(code=$ccode out=$(printf '%q' "$cout"))"
    fi
}

pipe_case() { # name keys command-with-PLACEHOLDER
    local name=$1 keys=$2 tpl=$3
    local dcmd ccmd
    dcmd=${tpl//BIN/dialog}
    ccmd=${tpl//BIN/$ROOT/bin/cdialog}
    local s="mx-$$-$name"
    local dout="$TMP/d-$name.out" dcode="$TMP/d-$name.code"
    local cout="$TMP/c-$name.out" ccode="$TMP/c-$name.code"
    for pair in "d:$dcmd:$dout:$dcode" "c:$ccmd:$cout:$ccode"; do
        IFS=: read -r p cmd out code <<EOF2
$pair
EOF2
        tmux kill-session -t "$s" 2>/dev/null || true
        tmux new-session -d -s "$s" "$cmd >'$out' 2>/dev/null; echo \$? >'$code'"
        sleep 0.6
        [ -n "$keys" ] && { tmux send-keys -t "$s" Enter; sleep 0.3; }
        for i in $(seq 1 50); do [ -s "$code" ] && break; sleep 0.1; done
        tmux kill-session -t "$s" 2>/dev/null || true
    done
    if [ "$(cat "$dcode" 2>/dev/null)" = "$(cat "$ccode" 2>/dev/null)" ] &&
       [ "$(cat "$dout" 2>/dev/null)" = "$(cat "$cout" 2>/dev/null)" ]; then
        pass=$((pass+1))
    else
        fail=$((fail+1))
        echo "FAIL $name: dialog(code=$(cat "$dcode" 2>/dev/null) out=$(printf '%q' "$(cat "$dout" 2>/dev/null)")) != cdialog(code=$(cat "$ccode" 2>/dev/null) out=$(printf '%q' "$(cat "$cout" 2>/dev/null)"))"
    fi
}

# --- сообщения и ввод -----------------------------------------------------
case_run yesno Enter -- --stdout --yesno "ok?" 0 0
case_run yesno_esc Escape -- --stdout --yesno "ok?" 0 0
case_run yesno_no Down Enter -- --stdout --yesno "ok?" 0 0
case_run yesno_defaultno Enter -- --stdout --defaultno --yesno "ok?" 0 0
case_run msgbox Enter -- --stdout --msgbox "hello" 0 0
case_run infobox Enter -- --stdout --infobox "hello" 0 0
case_run input_init abc Enter -- --stdout --inputbox "name?" 0 0 init
case_run input_max abcdef Enter -- --stdout --max-input 3 --inputbox "n" 0 0
case_run password abc Enter -- --stdout --passwordbox "pass?" 0 0
case_run insecure abc Enter -- --stdout --insecure --passwordbox "pass?" 0 0

# --- меню и списки --------------------------------------------------------
case_run menu Down Enter -- --stdout --menu "pick" 0 0 0 a one b two c three
case_run menu_default Enter -- --stdout --default-item b --menu "pick" 0 0 0 a one b two
case_run menu_noitems Enter -- --stdout --no-items --menu "pick" 0 0 0 one two
case_run menu_notags Enter -- --stdout --no-tags --menu "pick" 0 0 0 t1 one
case_run menu_quoted Enter -- --stdout --quoted --menu "pick" 0 0 0 "a a" one
case_run menu_help Enter -- --stdout --help-button --default-button help --menu "pick" 0 0 0 a one b two
case_run menu_itemhelp Enter -- --stdout --help-button --item-help --default-button help --menu "pick" 0 0 0 a one help-a b two help-b
case_run menu_extra Enter -- --stdout --extra-button --default-button extra --menu "pick" 0 0 0 a one
case_run menu_nook Enter -- --stdout --no-ok --menu "pick" 0 0 0 a one
case_run menu_nocancel Escape -- --stdout --no-cancel --menu "pick" 0 0 0 a one
case_run checklist Down Space Enter -- --stdout --checklist "pick" 0 0 0 a one off b two off
case_run checklist_sep Enter -- --stdout --separate-output --checklist "pick" 0 0 0 a one on b two on
case_run checklist_outsep Enter -- --stdout --output-separator , --checklist "pick" 0 0 0 a one on b two on
case_run checklist_outsep2 Enter -- --stdout --separate-output --output-separator , --checklist "pick" 0 0 0 a one on b two on
case_run checklist_quoted Enter -- --stdout --quoted --checklist "pick" 0 0 0 "a a" one on
case_run checklist_help Enter -- --stdout --help-button --help-status --default-button help --checklist "pick" 0 0 0 a one on b two off
case_run radiolist Down Space Enter -- --stdout --radiolist "pick" 0 0 0 a one on b two off

# --- формы ----------------------------------------------------------------
case_run form Enter -- --stdout --form "f" 0 0 0 "A:" 1 1 aa 1 10 10 10 "B:" 2 1 bb 2 10 10 10
case_run form_outsep Enter -- --stdout --output-separator , --form "f" 0 0 0 "A:" 1 1 aa 1 10 10 10 "B:" 2 1 bb 2 10 10 10
case_run mixedform Enter -- --stdout --mixedform "f" 0 0 0 "A:" 1 1 aa 1 10 10 10 0 "B:" 2 1 bb 2 10 10 10 2
case_run passwordform abc Enter -- --stdout --passwordform "f" 0 0 0 "A:" 1 1 "" 1 10 10 10

# --- файлы, каталоги, редактор -------------------------------------------
printf 'one\ntwo\n' > "$TMP/text.txt"
case_run textbox Enter -- --stdout --textbox "$TMP/text.txt" 0 0
case_run editbox Tab Enter -- --stdout --editbox "$TMP/text.txt" 0 0
case_run editbox_sep Tab Enter -- --stdout --output-separator , --editbox "$TMP/text.txt" 0 0
case_run fselect Enter -- --stdout --fselect "$TMP/text.txt" 0 0
case_run dselect Enter -- --stdout --dselect "$TMP" 0 0

# --- дата, время, диапазон ------------------------------------------------
case_run calendar Enter -- --stdout --calendar "c" 0 0 1 1 2026
case_run calendar_fmt Enter -- --stdout --date-format %Y-%m-%d --calendar "c" 0 0 1 1 2026
case_run timebox Enter -- --stdout --timebox "t" 0 0 1 2 3
case_run timebox_fmt Enter -- --stdout --time-format %H.%M.%S --timebox "t" 0 0 1 2 3
case_run range Enter -- --stdout --rangebox "r" 0 0 0 10 5
case_run range_digit + Enter -- --stdout --rangebox "r" 0 0 0 10 5

# --- списки со статусами --------------------------------------------------
case_run buildlist Enter -- --stdout --buildlist "b" 0 0 0 a one on b two off
case_run buildlist_space Space Down Space Enter -- --stdout --buildlist "b" 0 0 0 a one off b two off
case_run buildlist_sep Enter -- --stdout --separate-output --buildlist "b" 0 0 0 a one on b two on
case_run treeview Down Space Enter -- --stdout --treeview "t" 0 0 0 a one on 0 b two off 1
case_run inputmenu Down Enter -- --stdout --inputmenu "m" 0 0 0 a one b two
case_run inputmenu_rename Enter new Enter -- --stdout --default-button extra --inputmenu "m" 0 0 0 a one

# --- прогресс и потоки ----------------------------------------------------
case_run mixedgauge -- --stdout --mixedgauge "m" 0 0 50 a one
case_run pause -- --stdout --pause "p" 0 0 0
case_run pause_esc Escape -- --stdout --pause "p" 0 0 5
pipe_case programbox enter 'printf "hi\nbye\n" | BIN --stdout --programbox p 0 0'
pipe_case progressbox '' 'printf "hi\nbye\n" | BIN --stdout --progressbox p 0 0'
pipe_case prgbox enter 'BIN --stdout --prgbox p "printf hi" 0 0'
pipe_case gauge '' 'printf "10\n50\n100\n" | BIN --stdout --gauge g 0 0'

# --- опции вывода и цепочки ----------------------------------------------
case_run chain Enter Enter -- --stdout --menu "m" 0 0 0 a one --and-widget --yesno "q" 0 0
case_run chain_sep Enter Enter -- --stdout --separate-widget :: --menu "m" 0 0 0 a one --and-widget --menu "n" 0 0 0 b two
case_run last_key Enter -- --stdout --last-key --menu "m" 0 0 0 a one
case_run print_size Enter -- --stdout --print-size --menu "m" 0 0 0 a one
case_run timeout -- --stdout --timeout 1 --yesno "q" 0 0
case_run print_text -- --print-text-only "hello world" 0 20
case_run print_text_size -- --print-text-size "hello world" 0 20

# --- разбор ---------------------------------------------------------------
printf -- '--stdout --menu "m" 0 0 0 a one' > "$TMP/params.txt"
case_run file Enter -- --file "$TMP/params.txt"
case_run unknown -- --badopt --stdout --yesno "q" 0 0
case_run quoted_form Enter -- --stdout --quoted --form "f" 0 0 0 "A:" 1 1 "a a" 1 10 10 10

# Регресс no-tty (bugs/0002).
out=$(bin/cdialog --stdout --passwordbox "x" 0 0 </dev/null 2>&1); rc=$?
case "$rc:$out" in
    255:*panic*) fail=$((fail+1)); echo "FAIL no-tty panic" ;;
    255:*) pass=$((pass+1)) ;;
    *) fail=$((fail+1)); echo "FAIL no-tty code=$rc" ;;
esac

echo "matrix: pass=$pass fail=$fail"
[ "$fail" -eq 0 ]
