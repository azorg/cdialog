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
	3) printf 'extra button/Back' ;;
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
Exit code reference: 0 = OK/Yes, 1 = Cancel/No, 3 = extra button (Back),
130 = Ctrl+C (interrupt), 255 = Esc or no TTY.
EOF
