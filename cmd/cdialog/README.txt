Command cdialog - Clear Dialog: TUI-диалоги для shell-скриптов и небольших
приложений.

Команда разбирает dialog-совместимую командную строку и вызывает cdialog.Run.
Единственный бинарник собирается статически (CGO_ENABLED=0) и не требует
libdialog/libncurses.
