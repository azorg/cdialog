# cdialog — МАТРИЦА ПАРИТЕТА dialog(1)

| Поле | Значение |
|---|---|
| doc/ai/PARITY-MATRIX.md | Дата: 2026.12.14 |
| Версия: 0.2.0 | Статус: действует |

Критерий: функциональный паритет с dialog 1.3 - bash-скрипт, написанный
для dialog, работает с cdialog без изменений. Визуальное совпадение не
требуется.

## Виджеты

| Виджет | Аргументы | Реализовано | Тест | Примечания |
|---|---|---|---|---|
| --menu | text h w mh [tag item]... | да | UI/PTY/matrix | hotkeys, no-items, no-tags, item-help, help-button |
| --checklist | ... tag item on/off | да | UI/PTY/matrix | quoting, separate-output, output-separator |
| --radiolist | ... | да | UI/matrix | один выбор |
| --inputmenu | ... tag item | да | UI/matrix | Rename, RENAMED, код 3 |
| --buildlist | ... tag item status | да | UI/matrix | два списка, ^/$, reorder |
| --treeview | ... tag item status depth | да | UI/matrix | сворачивание, выбор Space/On |
| --inputbox | text h w [init] | да | UI/PTY/matrix | max-input, курсор |
| --passwordbox | text h w [init] | да | UI/PTY/matrix | скрыто, --insecure |
| --form | text h w fh label... | да | UI/matrix | курсор, flen/ilen, readonly |
| --mixedform | ... itype | да | UI/parse | hidden/readonly |
| --passwordform | ... | да | UI/matrix | все hidden |
| --textbox | file h w | да | UI/matrix | прокрутка, поиск, h/l, 0 |
| --editbox | file h w | да | UI/matrix | редактор, output-separator |
| --tailbox/--tailboxbg | file h w | да | UI | follow; bg сразу + PID |
| --fselect/--dselect | path h w | да | UI/matrix | два окна, ввод, Space |
| --calendar | text h w [d [m [y]]] | да | UI/matrix | leap year, date-format, week-start |
| --timebox | text h w [h [m [s]]] | да | UI/matrix | time-format |
| --rangebox | text h w min max def | да | UI/matrix | цифры, +/-, PgUp/PgDn |
| --pause | text h w sec | да | UI/matrix | отсчёт, Esc/Ctrl+C |
| --gauge | text h w [pct] | да | UI/matrix | stdin, протокол XXX |
| --mixedgauge | text h w pct [tag item]... | да | UI/matrix | статичен, сразу 0 |
| --programbox | [text] h w | да | UI/matrix | поток stdin, ждёт Enter |
| --progressbox | [text] h w | да | UI/matrix | поток stdin, выход по EOF |
| --prgbox | [text] cmd h w | да | UI/matrix | sh -c, потоковый вывод |
| --yesno | text h w | да | UI/PTY/matrix | yes/no labels, defaultno |
| --msgbox | text h w | да | UI/PTY/matrix | прокрутка |
| --infobox | text h w | да | UI/PTY/matrix | сразу 0 |

## Общие опции

| Группа | Опции | Статус |
|---|---|---|
| Спецрежимы | help, version, print-version, print-maxsize, print-size, print-text-only, print-text-size, create-rc, args, file, ignore, and-widget, -- | да |
| Оформление | ascii-lines, no-lines, aspect, begin, title, backtitle, hline, hfile, colors, color-mode, scrollbar, no-shadow/shadow, cursor-off-label, erase-on-exit, clear, keep-window, keep-tite, size-err, no-mouse | да (визуальные - в рамках движка) |
| Текст | cr-wrap, trim, no-collapse, no-nl-expand, tab-correct, tab-len, column-separator | да |
| Списки/ввод | default-item, default-button, defaultno, no-ok, no-cancel, no-items, no-tags, no-hot-list, item-help, help-button, help-label, help-status, help-tags, visit-items, max-input, insecure, reorder | да |
| Кнопки | ok-label, cancel-label, yes-label, no-label, exit-label, extra-button, extra-label | да |
| Вывод | stdout, stderr, output-fd, input-fd, separate-output, output-separator, separate-widget, quoted, single-quoted, last-key, sleep, timeout, print-size | да |
| Диагностика | trace, print-* | да |
| Синонимы | guage, nocancel, noitem, notags, ok-button, cancel-button, yes-button, no-button, topleft, scrolltext, separator; Xdialog/whiptail-флаги | да |

## Гейт

`tests/matrix-dialog.sh` запускает dialog и cdialog с одинаковыми
аргументами/клавишами и сравнивает код возврата и stdout. Матрица
входит в CI (`make matrix`); отсутствие dialog/tmux - FAIL.
