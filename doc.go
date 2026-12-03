// File: "doc.go"

// Package cdialog - Clear Dialog: простая Go-альтернатива утилите dialog
// для shell-скриптов и небольших TUI-приложений.
//
// Поддерживается dialog-совместимое подмножество виджетов: --menu,
// --checklist, --radiolist, --inputbox, --password, --yesno, --msgbox,
// --infobox и --gauge, с опциями --title, --backtitle, --stdout,
// --default-item, --defaultno, --ok-label, --cancel-label,
// --extra-button, --extra-label, --separate-output, --insecure и
// --clear. Коды возврата: 0 - OK/Yes, 1 - Cancel/No, 3 - extra button,
// 130 - Ctrl+C (прерывание сценария), 255 - Esc/no TTY.
//
// Реализация на github.com/gdamore/tcell/v2: pure Go, без CGO;
// бинарник статический и не требует libdialog/libncurses.
//
// Для TUI-приложений есть Execute (результат без печати) и Progress
// (шкала по каналу процентов): они не парсят argv и не запускают
// subprocess, а работают в текущем процессе. Run остаётся точкой входа
// для shell-скриптов.
package cdialog

// EOF: "doc.go"
