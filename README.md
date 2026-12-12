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

Виджеты:

| Виджет | Назначение |
|---|---|
| `--menu` | выбор одного пункта, возвращает тег |
| `--checklist` | несколько отметок, теги через пробел или построчно |
| `--radiolist` | один пункт из списка |
| `--inputbox` | строка ввода |
| `--password` / `--passwordbox` | скрытый ввод (`--insecure` показывает символы) |
| `--form` | форма: несколько полей, значения по строке |
| `--mixedform` | форма со скрытыми/readonly полями (itype) |
| `--passwordform` | форма со скрытыми полями |
| `--textbox` | файл с прокруткой |
| `--tailbox` / `--tailboxbg` | статический показ файла (follow — P2) |
| `--pause` | текст и таймер (Enter/Esc раньше) |
| `--rangebox` | диапазон min..max |
| `--timebox` | время HH:MM:SS |
| `--calendar` | дата DD/MM/YYYY |
| `--fselect` / `--dselect` | выбор файла/каталога (базово) |
| `--editbox` | файл (базовый просмотр/возврат) |
| `--buildlist` | список со статусами |
| `--inputmenu` | меню с редактируемым пунктом |
| `--treeview` | иерархический список |
| `--mixedgauge` | шкала с пунктами |
| `--programbox` / `--progressbox` | вывод stdin |
| `--prgbox` | вывод команды |
| `--yesno` | Yes/No (`--defaultno` меняет кнопку по умолчанию) |
| `--msgbox` | сообщение с OK и прокруткой длинного текста |
| `--infobox` | информационное окно без ожидания |
| `--gauge` | индикатор выполнения, проценты из stdin или канала |

Опции: `--title`, `--backtitle`, `--stdout`, `--default-item`,
`--ok-label`, `--cancel-label`, `--extra-button`, `--extra-label`,
`--separate-output`, `--insecure`, `--clear`, `--help`, `--version`.

Поведение:

- размер окна вычисляется по тексту и содержимому; явно заданный размер —
  нижняя граница, длинный текст переносится, кнопки не выходят за рамку;
- `--menu` печатает тег в скобках только если его ещё нет в описании
  отдельным словом (длинные uid не дублируются);
- `menu-height` ограничивает список, при скрытых пунктах видны индикаторы
  прокрутки `^` / `v`;
- Tab/Backtab обходят поле или список и кнопки по кругу; в форме
  поля переключаются Up/Down, Tab — на кнопки (как в dialog);
- Ctrl+C прерывает весь сценарий (код 130), Esc отменяет текущий виджет
  (код 255);
- результат печатается до возврата терминала в cooked-режим, поэтому
  `$(cdialog ...)` не получает лишний `\r`;
- `TERM=dumb` и отсутствие TTY дают код 255 — вызывающий скрипт должен
  перейти к построчному режиму.

Коды возврата: `0` — OK/Yes, `1` — Cancel/No, `3` — дополнительная кнопка,
`130` — Ctrl+C, `255` — Esc/нет TTY/ошибка терминала.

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
Вывод есть только при кодах `0` и `3`.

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
doc/CODING-STANDARD.txt  обязательный кодинг-стандарт
doc/ai/              служебные документы AI: структура, состояние, планы, баги
doc/licenses/        лицензии сторонних компонентов
doc/man/cdialog.1    man-страница
tests/cdialog-demo.sh  интерактивная демонстрация всех виджетов
```

## Совместимость

Цель — **полная совместимость с `dialog(1)` 1.3** по виджетам,
аргументам, кодам возврата и результату. Сейчас реализованы меню, списки,
ввод, подтверждения, сообщения, шкала и формы (`--form`,
`--mixedform`, `--passwordform`); отсутствующие виджеты перечислены в
`doc/ai/PARITY-MATRIX.txt` и плане `0002` (цель — 0.1.0). Неизвестные
длинные опции пропускаются для совместимости со скриптами; неизвестный
виджет — ошибка разбора (код 2).

## Документация

| Документ | Что внутри |
|---|---|
| [`doc/SPEC/SPEC.txt`](doc/SPEC/SPEC.txt) | требования и контракт (source of truth) |
| [`AGENTS.md`](AGENTS.md) | правила работы AI-агентов |
| [`doc/CODING-STANDARD.txt`](doc/CODING-STANDARD.txt) | стандарт кода |
| [`doc/ai/STRUCTURE.txt`](doc/ai/STRUCTURE.txt) | карта файлов и каталогов |
| [`doc/ai/STATE.txt`](doc/ai/STATE.txt) | текущее состояние работ |
| [`doc/ai/PARITY-MATRIX.txt`](doc/ai/PARITY-MATRIX.txt) | матрица паритета с dialog |
| [`doc/ai/plans/`](doc/ai/plans/) | планы развития |
| [`doc/man/cdialog.1`](doc/man/cdialog.1) | man-страница |
| `ChangeLog.ai` | история AI-сессий |

## Статус

2026.12.12 — версия 0.1.0. Функциональный паритет с dialog 1.3: все виджеты (формы, boxes, списки, файлы, календарь, прогресс); матрица 21/21.
2026.12.12 — версия 0.0.2. Паритет с dialog: матрица/harness, тесты.
2026.12.03 — версия 0.0.1. Пакет, команда `cmd/cdialog`, документация и
сборка оформлены как самостоятельный модуль `github.com/azorg/cdialog`.
`make ci` и `go test -race ./...` зелёные. Ориентир — простая и
предсказуемая альтернатива `dialog(1)` без лишних зависимостей.

## Лицензия

MIT, см. [LICENSE](LICENSE). Copyright (c) 2026 Alex Zorg.
Лицензии сторонних компонентов — [`doc/licenses/`](doc/licenses/).
