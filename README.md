# cdialog

**Clear Dialog** — простая Go-альтернатива утилите `dialog(1)`: TUI-диалоги
для shell-скриптов и небольших приложений.

[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

`cdialog` рисует диалоги в терминале через
[tcell](https://github.com/gdamore/tcell) (pure Go, без CGO) и не требует
`libdialog`, `libncurses` или системного пакета `dialog`. Один небольшой
статический бинарник — без сборочных зависимостей и без внешних библиотек.

## Зачем

- **Для shell-скриптов** — dialog-совместимая командная строка, коды
  возврата и вывод результата. Достаточно заменить `dialog` на `cdialog`.
- **Для TUI-приложений** — тот же движок доступен как Go-пакет:
  `Execute` выполняет виджет в текущем процессе без `argv` и subprocess,
  `Progress` показывает шкалу по каналу процентов.
- **Для переносимых сценариев** — статическая сборка (`CGO_ENABLED=0`),
  ASCII-рамка, работа при `LANG=C`, UTF-8/кириллица, автоматический размер
  окна.

## Возможности

Полный функциональный набор `dialog(1)` 1.3: все виджеты и все опции.
Визуальное оформление может отличаться, но аргументы, клавиатурное
поведение, результат, формат вывода и коды возврата совместимы.

Виджеты:

| Виджет | Назначение |
|---|---|
| `--menu` | выбор одного пункта, возвращает тег |
| `--checklist` | несколько отметок, теги через пробел/построчно |
| `--radiolist` | один пункт из списка |
| `--inputmenu` | меню с переименованием пункта (`RENAMED`, код 3) |
| `--buildlist` | два списка: невыбранные/выбранные |
| `--treeview` | иерархический список со сворачиванием |
| `--inputbox` | строка ввода |
| `--passwordbox` / `--password` | скрытый ввод (`--insecure` — звёздочки) |
| `--form` | форма: поля, типы, значения по строке |
| `--mixedform` | форма со скрытыми/readonly полями |
| `--passwordform` | форма со скрытыми полями |
| `--textbox` | файл с прокруткой и поиском |
| `--editbox` | многострочный редактор |
| `--tailbox` / `--tailboxbg` | слежение за файлом / фон |
| `--fselect` / `--dselect` | выбор файла/каталога |
| `--calendar` | календарь, `--date-format`, `--week-start` |
| `--timebox` | время, `--time-format` |
| `--rangebox` | число из диапазона |
| `--pause` | таймер с обратным отсчётом |
| `--gauge` | шкала; stdin, протокол `XXX` |
| `--mixedgauge` | шкала со статусами |
| `--programbox` / `--progressbox` | потоковый вывод stdin |
| `--prgbox` | потоковый вывод команды |
| `--yesno` / `--msgbox` / `--infobox` | вопрос/сообщение/инфо |

Опции: все общие опции dialog 1.3, включая `--title`, `--backtitle`,
`--begin`, `--aspect`, `--stdout/--stderr/--output-fd`, `--input-fd`,
`--output-separator`, `--separate-widget`, `--quoted`, `--single-quoted`,
`--default-button`, `--default-item`, `--defaultno`, `--no-ok`,
`--no-cancel`, `--no-items`, `--no-tags`, `--no-hot-list`, `--item-help`,
`--help-button`, `--help-label`, `--help-status`, `--help-tags`,
`--extra-button`, `--extra-label`, `--max-input`, `--insecure`,
`--visit-items`, `--cr-wrap`, `--trim`, `--no-collapse`, `--no-nl-expand`,
`--tab-correct`, `--tab-len`, `--colors`, `--column-separator`,
`--scrollbar`, `--last-key`, `--timeout`, `--sleep`, `--trace`,
`--print-size`, `--print-version`, `--print-maxsize`, `--print-text-only`,
`--print-text-size`, `--create-rc`, `--args`, `--file`, `--ignore`,
`--and-widget`, `--`. Поддержаны синонимы dialog/whiptail (`--guage`,
`--nocancel`, `--noitem`, `--notags`, `--ok-button`, `--cancel-button`,
`--yes-button`, `--no-button`, `--topleft`, `--scrolltext`, `--separator`).

Поведение:

- размер окна вычисляется по тексту; 0 — авто, отрицательное — весь
  экран, явное — нижняя граница; длинный текст переносится;
- цепочки `--and-widget`: результаты соединяются `--separate-widget`
  (TAB по умолчанию), выполнение останавливается на ненулевом коде;
- списки: горячие клавиши, `--no-items`, `--no-tags`, `--item-help`,
  `--column-separator`, `--visit-items`;
- формы: перемещение по полям и внутри поля, `FLEN`/`ILEN`, hidden и
  readonly;
- `--fselect`/`--dselect`/`--editbox` — реальные выбор и редактор;
- `--gauge`/`--programbox`/`--progressbox`/`--prgbox` — потоковый вывод;
- Ctrl+C — 130, Esc — 255, Help — 2, Extra — 3, timeout — 255/5;
- `TERM=dumb` и отсутствие TTY дают 255 — вызывающий скрипт переходит к
  построчному режиму.

Коды возврата: `0` — OK/Yes, `1` — Cancel/No, `2` — Help, `3` — Extra,
`5` — timeout при `DIALOG_TIMEOUT=5`, `130` — Ctrl+C, `255` — Esc/нет
TTY/ошибка. Переопределение — переменными `DIALOG_*`.

## Сборка

Требования: Go 1.27+ и `make`.

```sh
make                 # bin/cdialog (статический, версия из VERSION.txt)
make test            # go test ./...
make test-race       # go test -race -count=1 ./...
make ci              # check + build + test-race
make demo            # интерактивная демонстрация всех виджетов
make install         # bin/cdialog и man-страница в PREFIX (по умолчанию /usr/local)
```

Без `make`:

```sh
CGO_ENABLED=0 go build -trimpath -o bin/cdialog ./cmd/cdialog
go install github.com/azorg/cdialog/cmd/cdialog@latest
```

## Использование из shell

```sh
if role=$(cdialog --stdout --title "Роль" \
        --menu "Выберите роль:" 0 0 0 \
        node "Маршрутизатор" point "Точка" leaf "Лист"); then
    echo "выбрано: $role"
else
    case $? in
    1|255) echo "отменено" ;;
    130)   exit 130 ;;
    esac
fi
```

`--stdout` печатает результат в stdout; без него — в stderr (как `dialog`).
Вывод есть при кодах `0`, `2` (Help) и `3` (Extra).

## Использование из Go

```go
import "github.com/azorg/cdialog"

c, err := cdialog.Parse([]string{
    "--title", "Deploy",
    "--yesno", "Continue?", "0", "0",
})
if err != nil {
    return err
}
code := cdialog.Run(c) // поведение shell-утилиты, включая печать
```

Для приложения, которое само владеет экраном:

```go
cmd := &cdialog.Command{
    Kind:  cdialog.KindMenu,
    Title: "Profile",
    Items: []cdialog.Item{{Tag: "user", Desc: "User"}, {Tag: "root", Desc: "Root"}},
}
value, code, err := cdialog.Execute(cmd) // без печати и без subprocess
```

`Progress` показывает `--gauge` по каналу процентов:

```go
code, err := cdialog.Progress(ctx, &cdialog.Command{
    Kind: cdialog.KindGauge, Title: "Mining", Text: "working",
}, updates) // updates <-chan int, 0..100; закрытие канала = завершение
```

`Run` остаётся точкой входа для shell-скриптов; `Execute` и `Progress` не
разбирают `argv` и не запускают дочерних процессов.

## Состав репозитория

```
.                    пакет cdialog: разбор CLI, виджеты, Execute, Progress
cmd/cdialog/         приложение cdialog (единственный бинарник)
doc/CODING-STANDARD.md  обязательный кодинг-стандарт
doc/ai/              служебные документы AI: структура, состояние, планы, баги
doc/licenses/        лицензии сторонних компонентов
doc/man/cdialog.1    man-страница
tests/cdialog-demo.sh  интерактивная демонстрация всех виджетов
```

## Совместимость

Цель — **функциональный паритет с `dialog(1)` 1.3**: все виджеты, все
общие опции/флаги, форматы результатов, коды возврата, цепочки
`--and-widget` и переменные окружения. Bash-скрипт, написанный для
dialog, должен работать с cdialog без изменений. Визуальное совпадение
(рамка, цвета, геометрия) не требуется. Неизвестная опция — ошибка
(код 255), если не указан `--ignore`; неизвестный виджет — ошибка
разбора.

## Документация

| Документ | Что внутри |
|---|---|
| [`doc/SPEC/SPEC.md`](doc/SPEC/SPEC.md) | требования и контракт (source of truth) |
| [`AGENTS.md`](AGENTS.md) | правила работы AI-агентов |
| [`doc/CODING-STANDARD.md`](doc/CODING-STANDARD.md) | стандарт кода |
| [`doc/ai/STRUCTURE.md`](doc/ai/STRUCTURE.md) | карта файлов и каталогов |
| [`doc/ai/STATE.md`](doc/ai/STATE.md) | текущее состояние работ |
| [`doc/ai/PARITY-MATRIX.md`](doc/ai/PARITY-MATRIX.md) | матрица паритета с dialog |
| [`doc/ai/plans/`](doc/ai/plans/) | планы развития |
| [`doc/man/cdialog.1`](doc/man/cdialog.1) | man-страница: все опции, виджеты, форматы, коды |
| [`doc/release/cdialog.md`](doc/release/cdialog.md) | полное руководство: 29 снимков диалогов, рецепты, API, переход с dialog |
| [`doc/release/images/`](doc/release/images/) | снимки каждого виджета (генерируются `make screenshots`) |
| `AGENT-LOG.md` | история AI-сессий |

## Статус

2026.12.14 — версия 0.2.0. Полный функциональный паритет с dialog 1.3:
все виджеты, все опции/синонимы, форматы вывода, цепочки, окружение;
дифференциальная матрица против установленного dialog.
2026.12.12 — версия 0.1.0. Функциональный паритет по виджетам;
матрица 21/21.
2026.12.03 — версия 0.0.1. Пакет, команда `cmd/cdialog`, документация и
сборка оформлены как самостоятельный модуль `github.com/azorg/cdialog`.
`make ci` и `go test -race ./...` зелёные. Ориентир — простая и
предсказуемая альтернатива `dialog(1)` без лишних зависимостей.

## Лицензия

MIT, см. [LICENSE](LICENSE). Copyright (c) 2026 Alex Zorg.
Лицензии сторонних компонентов — [`doc/licenses/`](doc/licenses/).
