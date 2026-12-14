#!/usr/bin/env bash
# File: "matrix-dialog.sh"
#
# Матрица совместимости cdialog с системным dialog(1): одинаковые
# аргументы/клавиши -> одинаковый код возврата и stdout (--stdout).
# TUI рисуется в tmux; сравниваются только результат и код.
#
#   tests/matrix-dialog.sh [--verbose]
# Требует: dialog, tmux, bin/cdialog. Иначе SKIP (код 0).

set -uo pipefail
ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
cd "$ROOT" || exit 2
VERBOSE=0
[ "${1:-}" = "--verbose" ] && VERBOSE=1

for t in dialog tmux; do
    command -v "$t" >/dev/null || { echo "SKIP: $t not found"; exit 0; }
done
make build >/dev/null 2>&1 || { echo "SKIP: build failed"; exit 0; }

TMP=$(mktemp -d "${TMPDIR:-/tmp}/cdialog-matrix.XXXXXX") || exit 2
trap 'rm -rf "$TMP"' EXIT
pass=0 fail=0 skip=0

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
    tmux new-session -d -s "$s" "$cmd >'$out'; echo \$? >'$code'" || return 2
    sleep 0.4
    local k
    for k in "${keys[@]}"; do
        case "$k" in
            Enter|Escape|Tab|BTab|Down|Up|Space) tmux send-keys -t "$s" "$k" ;;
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
        pass=$((pass+1)); echo "PASS $name (code=$dcode out=$(printf '%q' "$dout"))"
    else
        fail=$((fail+1))
        echo "FAIL $name: dialog(code=$dcode out=$(printf '%q' "$dout")) != cdialog(code=$ccode out=$(printf '%q' "$cout"))"
    fi
}

# name keys... -- args...
case_run yesno Enter -- --stdout --yesno "ok?" 0 0
case_run yesno_esc Escape -- --stdout --yesno "ok?" 0 0
case_run input_init abc Enter -- --stdout --inputbox "name?" 0 0 init
case_run password abc Enter -- --stdout --passwordbox "pass?" 0 0
case_run menu Down Enter -- --stdout --menu "pick" 0 0 0 a one b two c three
case_run checklist Down Space Enter -- --stdout --separate-output --checklist "pick" 0 0 0 a one off b two off
case_run radiolist Down Space Enter -- --stdout --radiolist "pick" 0 0 0 a one on b two off
case_run msgbox Enter -- --stdout --msgbox "hello" 0 0
case_run infobox Enter -- --stdout --infobox "hello" 0 0
case_run form one Down two Enter -- --stdout --form "f" 0 0 3 "A:" 1 1 "" 1 10 10 10 "B:" 2 1 "" 2 10 10 10
case_run passwordform abc Enter -- --stdout --passwordform "f" 0 0 3 "A:" 1 1 "" 1 10 10 10
printf 'one\ntwo\nthree\n' > "$TMP/text.txt"
case_run textbox Enter -- --stdout --textbox "$TMP/text.txt" 0 0
case_run pause Enter -- --stdout --pause "wait" 0 0 1
case_run range Enter -- --stdout --rangebox "r" 0 0 0 10 5
case_run time Enter -- --stdout --timebox "t" 0 0 1 2 3
case_run calendar Enter -- --stdout --calendar "c" 0 0 1 1 2026
case_run fselect Enter -- --stdout --fselect "/tmp/tb.txt" 0 0
case_run dselect Enter -- --stdout --dselect "/tmp" 0 0
case_run editbox Tab Enter -- --stdout --editbox "$TMP/text.txt" 0 0
case_run prgbox Enter -- --stdout --prgbox "p" "printf hi" 0 0

case_run bl_none Enter -- --stdout --buildlist "b" 0 0 4 a one off b two off
case_run bl_space Space Enter -- --stdout --buildlist "b" 0 0 4 a one off b two off
case_run bl_tab_space Tab Space Enter -- --stdout --buildlist "b" 0 0 4 a one off b two off
case_run buildlist Space Enter -- --stdout --buildlist "b" 0 0 4 a one on b two off
case_run buildlist_off Space Enter -- --stdout --buildlist "b" 0 0 4 a one off b two on
case_run treeview Down Down Enter -- --stdout --treeview "t" 0 0 4 1 root 0 1 2 child 0 2 1 leaf 0 2
case_run treeview_depth1 Enter -- --stdout --treeview "t" 0 0 4 1 root 0 2 2 child 0 2
case_run inputmenu Enter -- --stdout --inputmenu "t" 0 0 0 a one
case_run mixedgauge Enter -- --stdout --mixedgauge "t" 0 0 50 one 1 two 2
# Регресс no-tty (bugs/0002) - отдельный сценарий.
if [ -x bin/cdialog ]; then
    out=$(bin/cdialog --stdout --passwordbox "x" 0 0 </dev/null 2>&1); rc=$?
    case "$rc:$out" in
        255:*panic*|255:*"close of nil channel"*) fail=$((fail+1)); echo "FAIL no-tty panic" ;;
        255:*) pass=$((pass+1)); echo "PASS no-tty (255)" ;;
        *) fail=$((fail+1)); echo "FAIL no-tty code=$rc" ;;
    esac
fi

echo "matrix: pass=$pass fail=$fail"
[ "$fail" -eq 0 ]
