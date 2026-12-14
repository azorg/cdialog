#!/usr/bin/env bash
# File: "cdialog-demo.sh"
# Интерактивная демонстрация всех возможностей cdialog (Clear Dialog):
# запускает по очереди все виджеты и опции, показывает результат и код
# возврата. Предназначен для ручной проверки TUI на терминале.
#
# Запуск:
#   tests/cdialog-demo.sh            # bin/cdialog из репозитория или PATH
#   CDIALOG=./bin/cdialog tests/cdialog-demo.sh
#
# Комментарии - русские; сообщения - английские (doc/CODING-STANDARD.md §1).

set -u

# В TUI терминал переведён в raw-режим, поэтому Ctrl+C приходит в cdialog
# как клавиша (код возврата 130). Вне TUI сигнал получает сам скрипт.
trap 'printf "\ncdialog-demo: interrupted by Ctrl+C\n" >&2; exit 130' INT

here="$(cd "$(dirname "$0")" && pwd)"
root="$(cd "$here/.." && pwd)"

# Найти cdialog: $CDIALOG -> bin/cdialog репозитория -> PATH.
CDIALOG="${CDIALOG:-}"
if [ -z "$CDIALOG" ]; then
	for cand in "$root/bin/cdialog" "$PWD/bin/cdialog"; do
		if [ -x "$cand" ]; then
			CDIALOG="$cand"
			break
		fi
	done
fi
if [ -z "$CDIALOG" ] && command -v cdialog >/dev/null 2>&1; then
	CDIALOG="$(command -v cdialog)"
fi
if [ -z "$CDIALOG" ] || [ ! -x "$CDIALOG" ]; then
	echo "cdialog-demo: cdialog not found (build it with: make cdialog)" >&2
	echo "cdialog-demo: or set CDIALOG=/path/to/cdialog" >&2
	exit 2
fi

if [ ! -t 0 ] || [ ! -t 1 ]; then
	echo "cdialog-demo: an interactive terminal (TTY) is required" >&2
	exit 2
fi

case "${TERM:-}" in
"" | dumb)
	echo "cdialog-demo: TERM must be a real terminal (current: '${TERM:-}')" >&2
	exit 2
	;;
esac

step=0

# rc_text CODE - человекочитаемое значение кода возврата dialog.
rc_text() {
	case "$1" in
	0) printf 'OK/Yes' ;;
	1) printf 'Cancel/No' ;;
	2) printf 'Help' ;;
	3) printf 'extra button/Back' ;;
	5) printf 'timeout' ;;
	130) printf 'Ctrl+C/interrupted' ;;
	255) printf 'Esc/no TTY' ;;
	*) printf 'unexpected' ;;
	esac
}

# banner TEXT - заголовок шага перед запуском диалога.
banner() {
	step=$((step + 1))
	printf '\n[%02d] %s\n' "$step" "$1"
}

# report NAME CODE - итог шага (результат диалог печатает сам при --stdout).
report() {
	printf '[%02d] %-28s exit %3d (%s)\n' \
		"$step" "$1" "$2" "$(rc_text "$2")"
}

# stop_on_interrupt CODE - Ctrl+C в cdialog возвращает 130: прерываем
# весь сценарий, а не переходим к следующему виджету.
stop_on_interrupt() {
	if [ "$1" -eq 130 ]; then
		printf '\ncdialog-demo: interrupted by Ctrl+C\n' >&2
		exit 130
	fi
}

# demo NAME ARGS... - запустить виджет и напечатать код возврата.
demo() {
	_name="$1"
	shift
	banner "$_name"
	"$CDIALOG" "$@"
	rc=$?
	report "$_name" "$rc"
	stop_on_interrupt "$rc"
}

# --- Информация (не TUI) -----------------------------------------------
banner "version"
"$CDIALOG" --version
rc=$?
report "version" "$rc"
stop_on_interrupt "$rc"

banner "help"
"$CDIALOG" --help | head -n 12
printf '... (full help: cdialog --help)\n'
report "help" 0

# --- P1: базовые виджеты ------------------------------------------------
demo "msgbox" \
	--title "1. Message box" \
	--msgbox $'Welcome to the cdialog demo.\nThis window has a single OK button.' \
	0 0

demo "yesno (Yes default)" \
	--title "2. Yes/No" \
	--yesno "Continue with the demonstration?" 0 0

demo "yesno (No default)" \
	--title "3. Yes/No with No default" \
	--defaultno --yesno "Delete all files?" 0 0

demo "inputbox" \
	--stdout --title "4. Input box" \
	--inputbox "Installation prefix:" 0 0 "/usr/local"

demo "password (masked)" \
	--stdout --title "5. Password (masked)" \
	--password "Enter password:" 0 0

demo "password (--insecure)" \
	--stdout --title "6. Password (echoed)" \
	--insecure --password "Enter password (visible):" 0 0 "secret"

# --- Меню и списки ------------------------------------------------------
demo "menu" \
	--stdout --title "7. Menu" \
	--default-item "node" \
	--menu "Select a component:" 0 0 0 \
	node "Mesh router" \
	point "Endpoint" \
	leaf "Leaf router"

demo "checklist (separate)" \
	--stdout --title "8. Checklist" \
	--separate-output \
	--checklist "Select components:" 0 0 0 \
	node "Mesh router" on \
	point "Endpoint" on \
	leaf "Leaf router" off

demo "radiolist" \
	--stdout --title "9. Radio list" \
	--radiolist "Select one profile:" 0 0 0 \
	user "User profile" on \
	root "Root profile" off \
	custom "Custom paths" off

# --- Кнопки, заголовки, extra-кнопка ------------------------------------
demo "custom button labels" \
	--title "10. Custom labels" \
	--ok-label "Next" --cancel-label "Cancel" \
	--yesno "Proceed to the next step?" 0 0

demo "extra button (Back)" \
	--stdout --title "11. Extra button (Tab to Back)" \
	--ok-label "Next" --cancel-label "Cancel" \
	--extra-button --extra-label "Back" \
	--inputbox "Step 2 of 3. Press Tab twice, then Enter on Back." \
	0 0 "/usr/local"

demo "backtitle + title" \
	--title "12. Window title" \
	--backtitle "cdialog demo" \
	--msgbox "The text at the top of the screen is --backtitle." 0 0

demo "--clear (compatibility)" \
	--clear --title "13. --clear" \
	--msgbox "The --clear option is accepted for dialog(1) compatibility." \
	0 0

# --- Устойчивость раскладки ---------------------------------------------
demo "long wrapped text" \
	--title "14. Long text" \
	--msgbox "This is a deliberately long prompt text. It must wrap inside the window, keep the frame intact and never overlap the buttons, even when the requested width is smaller than the text." \
	0 0

demo "UTF-8 (Cyrillic)" \
	--stdout --title "15. UTF-8" \
	--menu "Выберите компонент:" 0 0 0 \
	node "Узел (маршрутизатор)" \
	point "Точка (endpoint)" \
	leaf "Leaf (поддерево)"

demo "narrow window (width 24)" \
	--stdout --title "16. Narrow" \
	--extra-button --extra-label "Back" \
	--inputbox "Path:" 0 24 "/usr/local/bin"


# --- Формы --------------------------------------------------------------
demo "form" \
	--stdout --title "19. Form" \
	--form "Install parameters:" 0 0 4 \
	"Name:" 1 1 "demo" 1 12 20 40 \
	"Path:" 2 1 "/usr/local" 2 12 20 40

demo "mixedform (hidden/readonly)" \
	--stdout --title "20. Mixed form" \
	--mixedform "Account:" 0 0 4 \
	"Login:" 1 1 "user" 1 12 20 40 0 \
	"Password:" 2 1 "" 2 12 20 40 1 \
	"Group:" 3 1 "users" 3 12 20 40 2

demo "passwordform" \
	--stdout --title "21. Password form" \
	--passwordform "Secret:" 0 0 3 \
	"Password:" 1 1 "" 1 12 20 40

# --- Файлы и редактор ---------------------------------------------------
text_file=$(mktemp "${TMPDIR:-/tmp}/cdialog-demo.XXXXXX")
printf 'first line\nsecond line\nthird line\n' > "$text_file"
demo "textbox" --stdout --title "22. Textbox" --textbox "$text_file" 0 0
demo "editbox" --stdout --title "23. Editbox" --editbox "$text_file" 0 0
demo "tailbox (follow)" --stdout --title "24. Tailbox" --tailbox "$text_file" 0 0
demo "fselect" --stdout --title "25. File select" --fselect "$HOME/" 0 0
demo "dselect" --stdout --title "26. Directory select" --dselect "$HOME" 0 0
rm -f "$text_file"

# --- Дата, время, диапазон ----------------------------------------------
demo "calendar" --stdout --title "27. Calendar" --calendar "Select a date:" 0 0
demo "timebox" --stdout --title "28. Time" --timebox "Select time:" 0 0
demo "rangebox" --stdout --title "29. Range" --rangebox "Value:" 0 0 0 100 50

# --- Списки со статусами ------------------------------------------------
demo "buildlist" --stdout --title "30. Build list" \
	--buildlist "Move items:" 0 0 6 \
	one "First" on two "Second" off three "Third" off
demo "treeview" --stdout --title "31. Tree view" \
	--treeview "Select a node:" 0 0 6 \
	root "Root" on 0 child1 "Child 1" off 1 child2 "Child 2" off 1
demo "inputmenu" --stdout --title "32. Input menu" \
	--inputmenu "Rename an item:" 0 0 3 a "Alpha" b "Beta"

# --- Потоки и таймеры ---------------------------------------------------
demo "programbox" --stdout --title "33. Program box" \
	--programbox "Command output:" 8 50 < <(printf 'line 1\nline 2\nline 3\n')
demo "prgbox" --stdout --title "34. Program box (command)" \
	--prgbox "Command output:" "printf 'alpha\\nbeta\\n'" 8 50
demo "pause" --stdout --title "35. Pause" --pause "Continuing in 2 seconds..." 0 0 2
demo "mixedgauge" --stdout --title "36. Mixed gauge" \
	--mixedgauge "Progress:" 0 0 60 install "Installing" done "Finished"

# --- Информационное окно и шкала ---------------------------------------
banner "infobox"
"$CDIALOG" --title "17. Info box" \
	--infobox $'This message disappears immediately.\nUse --msgbox if you need a button.' 0 0
rc=$?
report "infobox" "$rc"
stop_on_interrupt "$rc"

banner "gauge (percent stream)"
{
	for p in 0 10 25 40 60 80 100; do
		echo "$p"
		sleep 0.25
	done
} | "$CDIALOG" --title "18. Gauge" \
	--gauge "Installing..." 0 0 0
rc=$?
report "gauge" "$rc"
stop_on_interrupt "$rc"

# --- Итог ---------------------------------------------------------------
cat <<'EOF'

All cdialog widgets have been shown.
Exit code reference: 0 = OK/Yes, 1 = Cancel/No, 2 = Help,
3 = extra button (Back), 5 = timeout, 130 = Ctrl+C (interrupt),
255 = Esc or no TTY.
EOF
