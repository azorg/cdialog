# cdialog {{VERSION}} — полное руководство

**Clear Dialog** — функциональная Go-альтернатива `dialog(1)` для
shell-скриптов и небольших TUI-приложений. Один статический бинарник без
CGO, без `libdialog`/`libncurses` и без системного пакета `dialog`.

Документ описывает командную строку, все общие опции, все виджеты,
форматы результатов, коды возврата, переменные окружения, Go-API и
типовые сценарии. Нормативный источник требований — `doc/SPEC/SPEC.md`;
краткая справка — `cdialog --help`; man-страница — `cdialog(1)`.

---

## 1. О документе

### 1.1. Аудитория

Руководство рассчитано на:

- авторов shell-скриптов и инсталляторов, которые используют `dialog`;
- разработчиков, встраивающих TUI в Go-приложение;
- администраторов, которым нужен предсказуемый диалоговый инструмент без
  ncurses и X11.

### 1.2. Что считается паритетом

`cdialog` реализует **функциональный паритет** с `dialog` 1.3:

- поддержаны все виджеты (формы/диалоги) dialog;
- поддержаны все общие опции и флаги dialog, включая совместимые
  синонимы;
- совпадают аргументы, результат, формат вывода, коды возврата,
  цепочки `--and-widget` и переменные окружения;
- bash-скрипт, написанный для dialog, должен работать с cdialog без
  изменений.

Визуальное совпадение **не требуется**: рамка, цвета, шрифт, точная
геометрия и расположение элементов могут отличаться. Не требуется и
побайтовое совпадение экрана.

### 1.3. Обозначения

- `ТЕКСТ`, `ФАЙЛ`, `ТЕГ`, `ОПИСАНИЕ` — строковые аргументы;
- `H`, `W` — высота и ширина окна в знакоместах;
- `H_СПИСКА` — число видимых строк списка;
- `0` в размерах — авторазмер; отрицательное значение — весь экран;
- `ON|OFF` — состояние пункта checklist/radiolist/buildlist/treeview.

---

## 2. Что такое cdialog

### 2.1. Возможности

- Все виджеты dialog 1.3: меню, списки, формы, файловые диалоги,
  календарь, время, диапазон, шкалы, просмотр и редактирование файлов,
  потоки вывода команд, сообщения и подтверждения.
- Все общие опции dialog: вывод, разделители, кавычки, кнопки, help,
  цепочки, whitespace, цвета, таймауты, диагностика.
- Работа в терминале через `tcell` (pure Go), UTF-8, кириллица,
  широкие символы, `LANG=C`.
- Статическая сборка `CGO_ENABLED=0`.
- Go-API: `Parse`, `Run`, `Execute`, `Progress`.
- Дифференциальная матрица против установленного dialog.

### 2.2. Отличия от dialog

- Визуальное оформление и геометрия не копируются.
- `Ctrl+C` в cdialog возвращает код **130** и прерывает сценарий;
  в dialog это поведение зависит от терминала и реализации.
- `--insecure` показывает звёздочки; по умолчанию пароль не
  отображается.
- Неизвестная опция без `--ignore` — ошибка (код 255), а не молчаливый
  пропуск.
- `--tailboxbg` сразу возвращает 0; с `--no-kill` печатает PID.
  Отдельный фоновый процесс-просмотрщик не форкается (визуальное
  отличие).

### 2.3. Ограничения

- Нет оконного GUI, мышиных сценариев и замены ncurses.
- Нет встроенного языка сценариев: сценарий — это bash.
- Конфигурационный файл и переназначение клавиш поддерживаются в
  объёме `--create-rc`/`DIALOGRC`; побайтовая совместимость rc-файлов
  dialog не гарантируется.

---

## 3. Установка и сборка

### 3.1. Требования

- Go 1.27 или новее;
- `make` (для целей репозитория);
- терминал с поддержкой ANSI/UTF-8 (для TUI).

### 3.2. Сборка из репозитория

```sh
make                 # bin/cdialog, статический, версия из VERSION.txt
make build           # то же
make test            # go test ./...
make test-race       # go test -race -count=1 ./...
make check           # fmt, vet, тесты, API, трассировка, docs
make ci              # check + build + test-race
make matrix          # дифференциальная матрица против dialog
make demo            # интерактивная демонстрация всех виджетов
```

Без `make`:

```sh
CGO_ENABLED=0 go build -trimpath -o bin/cdialog ./cmd/cdialog
go install github.com/azorg/cdialog/cmd/cdialog@latest
```

### 3.3. Установка

```sh
sudo make install PREFIX=/usr/local
```

Устанавливаются:

- `$PREFIX/bin/cdialog`;
- `$PREFIX/share/man/man1/cdialog.1`;
- `$PREFIX/share/doc/cdialog/` (README, SPEC, лицензии).

Удаление:

```sh
sudo make uninstall PREFIX=/usr/local
```

### 3.4. Версия

Единственный источник номера — `VERSION.txt`. Makefile подставляет номер
и git-хеш линкером:

```sh
bin/cdialog --version
# Version: 0.2.0+abc1234
```

---

## 4. Быстрый старт

### 4.1. Меню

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

`--menu` возвращает тег выбранного пункта. Без `--stdout` результат
пишется в stderr, как в dialog.

### 4.2. Подтверждение

```sh
if cdialog --yesno "Продолжить установку?" 0 0; then
    echo "yes"
else
    echo "no/cancel"
fi
```

### 4.3. Ввод строки

```sh
name=$(cdialog --stdout --inputbox "Имя:" 0 0 "по умолчанию") || exit 1
```

### 4.4. Checklist

```sh
selected=$(cdialog --stdout --separate-output \
    --checklist "Компоненты:" 0 0 0 \
    core "Ядро" on docs "Документация" off gui "GUI" off)
```

---

## 5. Командная строка

### 5.1. Синтаксис

```
cdialog [общие-опции] ВИДЖЕТ АРГУМЕНТЫ...
        [--and-widget [общие-опции] ВИДЖЕТ АРГУМЕНТЫ...]
```

Порядок: сначала общие опции, затем виджет и его аргументы. Общие опции
действуют на следующий виджет; в цепочке их можно повторять перед каждым
`--and-widget`.

### 5.2. Общие опции

Полный справочник — раздел 7. Кратко:

- оформление: `--title`, `--backtitle`, `--begin`, `--aspect`,
  `--no-lines`, `--hline`, `--colors`, `--scrollbar`;
- кнопки: `--ok-label`, `--cancel-label`, `--yes-label`,
  `--no-label`, `--extra-button`, `--extra-label`, `--help-button`,
  `--help-label`, `--exit-label`;
- списки: `--default-item`, `--default-button`, `--defaultno`,
  `--no-items`, `--no-tags`, `--no-hot-list`, `--item-help`,
  `--help-status`, `--help-tags`, `--visit-items`;
- ввод: `--max-input`, `--insecure`;
- вывод: `--stdout`, `--stderr`, `--output-fd`, `--separate-output`,
  `--output-separator`, `--separate-widget`, `--quoted`,
  `--single-quoted`, `--last-key`;
- текст: `--cr-wrap`, `--trim`, `--no-collapse`, `--no-nl-expand`,
  `--tab-correct`, `--tab-len`, `--column-separator`;
- управление: `--timeout`, `--sleep`, `--clear`, `--keep-window`,
  `--erase-on-exit`, `--input-fd`;
- диагностика: `--print-*`, `--trace`, `--args`, `--file`, `--ignore`.

### 5.3. Цепочки виджетов

`--and-widget` запускает следующий виджет. Выполнение останавливается на
первом ненулевом коде. Результаты непустых виджетов соединяются строкой
`--separate-widget` (по умолчанию TAB):

```sh
cdialog --stdout --separate-widget $'\n' \
    --inputbox "Имя:" 0 0 --and-widget \
    --checklist "Компоненты:" 0 0 0 \
    core "Ядро" on docs "Документация" off
```

Допустима и неявная цепочка: следующий виджет без `--and-widget`.

### 5.4. `--file`, `--args`, `--`

- `--file ФАЙЛ` читает аргументы из файла. Пробелы разделяют токены,
  двойные кавычки и `\` защищают символы. Если имя начинается с `&`,
  остаток — номер файлового дескриптора.
- `--args` печатает разобранные аргументы в stderr и продолжает работу.
- `--` делает следующий токен не опцией (экранирование значения,
  начинающегося с дефиса).
- `--ignore` не считает неизвестные опции ошибкой.

### 5.5. Размеры и позиция

- `H=0`, `W=0` — авторазмер по тексту и содержимому;
- отрицательное значение — весь экран;
- явно заданный размер — нижняя граница, но не больше экрана;
- `--begin Y X` — позиция левого верхнего угла;
- `--aspect R` — соотношение ширина/высота при авторазмере (по
  умолчанию 9).

---

## 6. Результат, потоки и коды возврата

### 6.1. Куда пишется результат

По умолчанию — в **stderr**, как в dialog. Управление:

- `--stdout` — в stdout;
- `--stderr` — в stderr (по умолчанию);
- `--output-fd FD` — в произвольный файловый дескриптор.

Сообщения об ошибках всегда пишутся в stderr.

### 6.2. Формат результата

- Одиночные значения (`--menu`, `--radiolist`, `--inputmenu`,
  `--inputbox`, `--passwordbox`, `--rangebox`, `--timebox`,
  `--calendar`, `--fselect`, `--dselect`) — без завершающего перевода
  строки.
- `--checklist`, `--buildlist` — теги через пробел; элементы с
  пробелами/кавычками заключаются в двойные кавычки (или одиночные при
  `--single-quoted`). `--separate-output` — по одному тегу в строке без
  кавычек. `--output-separator` заменяет разделитель.
- `--treeview` — тег выбранного пункта.
- `--form` — значения редактируемых полей, каждое с переводом строки
  (или `--output-separator`). Нередактируемые поля (`FLEN=0` или `<0`)
  не выводятся.
- `--editbox` — строки файла через перевод строки без завершающего
  перевода; с `--output-separator` — после каждой строки.
- `--yesno`, `--msgbox`, `--infobox`, `--gauge`, `--pause`,
  `--mixedgauge`, `--programbox`, `--progressbox`, `--prgbox`,
  `--textbox`, `--tailbox` — результата не печатают.
- `--inputmenu` после Rename — `RENAMED ТЕГ НОВОЕ_ОПИСАНИЕ`, код 3.
- Кнопка Help — `HELP ТЕКСТ` (плюс состояние при `--help-status`),
  код 2.
- `--last-key` добавляет ` КОД ` (код клавиши) к результату, если
  виджет завершён успешно.
- `--print-size` печатает `Size: H, W` перед результатом.

### 6.3. Коды возврата

| Код | Значение |
|---|---|
| 0 | OK / Yes |
| 1 | Cancel / No |
| 2 | Help |
| 3 | Extra / Rename |
| 5 | timeout при `DIALOG_TIMEOUT=5` |
| 130 | Ctrl+C, сценарий прерван |
| 255 | Esc, timeout по умолчанию, нет TTY, `TERM=dumb`, ошибка |

Коды можно переопределить переменными `DIALOG_OK`, `DIALOG_CANCEL`,
`DIALOG_HELP`, `DIALOG_EXTRA`, `DIALOG_ITEM_HELP`, `DIALOG_TIMEOUT`,
`DIALOG_ERROR`, `DIALOG_ESC`.

### 6.4. Без TTY и TERM=dumb

TUI не запускается, в stderr пишется сообщение на английском, код 255.
Скрипт должен перейти к построчному режиму. `--help`, `--version` и
`--print-*` работают без TTY.

---

## 7. Справочник общих опций

### 7.1. Специальные режимы

| Опция | Аргумент | Назначение |
|---|---|---|
| `--help`, `-h` | — | справка в stdout, код 0 |
| `--version` | — | версия в stdout, код 0 |
| `--print-version` | — | версия в выходной поток, продолжить |
| `--print-maxsize` | — | `MaxSize: H, W`, код 0 |
| `--print-size` | — | `Size: H, W` перед результатом |
| `--print-text-only` | ТЕКСТ [H [W]] | перенос текста, код 0 |
| `--print-text-size` | ТЕКСТ [H [W]] | `H W`, код 0 |
| `--create-rc` | ФАЙЛ | записать образец конфигурации |
| `--args` | — | аргументы в stderr |
| `--file` | ФАЙЛ | аргументы из файла |
| `--ignore` | — | игнорировать неизвестные опции |
| `--and-widget` | — | следующий виджет цепочки |
| `--` | — | следующий токен не опция |

### 7.2. Оформление и размеры

| Опция | Аргумент | Назначение |
|---|---|---|
| `--ascii-lines` | — | ASCII-рамка (в cdialog всегда) |
| `--no-lines` | — | рамка без линий |
| `--aspect` | R | соотношение ширина/высота |
| `--begin` | Y X | позиция окна |
| `--title` | ТЕКСТ | заголовок окна |
| `--backtitle` | ТЕКСТ | общий заголовок экрана |
| `--hline` | ТЕКСТ | строка внизу окна |
| `--hfile` | ФАЙЛ | textbox по F1 |
| `--colors` | — | разбор `\Z`-цветов |
| `--color-mode` | N | маска цветов содержимого |
| `--scrollbar` | — | полоса прокрутки |
| `--no-shadow` / `--shadow` | — | тень |
| `--cursor-off-label` | — | курсор после подписи кнопки |
| `--erase-on-exit` | — | очистить экран при выходе |
| `--clear` | — | очищать экран между виджетами |
| `--keep-window` | — | не затирать предыдущий виджет |
| `--keep-tite` | — | init-строки терминала |
| `--size-err` | — | проверка размера (устаревшее) |
| `--no-mouse` | — | не включать мышь |

### 7.3. Текст и пробелы

| Опция | Аргумент | Назначение |
|---|---|---|
| `--cr-wrap` | — | сохранять переводы строк |
| `--trim` | — | убрать ведущие/повторные пробелы |
| `--no-collapse` | — | не сжимать пробелы/табы |
| `--no-nl-expand` | — | не превращать `\n` в перевод строки |
| `--tab-correct` | — | раскрывать табуляции |
| `--tab-len` | N | ширина табуляции (8) |
| `--column-separator` | СТРОКА | разделитель колонок списков |

### 7.4. Списки и ввод

| Опция | Аргумент | Назначение |
|---|---|---|
| `--default-item` | ТЕГ | начальный пункт |
| `--default-button` | ИМЯ | кнопка фокуса: ok/yes/cancel/no/help/extra |
| `--defaultno` | — | по умолчанию No/Cancel |
| `--no-ok` | — | убрать OK (Enter подтверждает) |
| `--no-cancel` | — | убрать Cancel (Esc действует) |
| `--no-items` | — | списки без колонки описания |
| `--no-tags` | — | не показывать теги |
| `--no-hot-list` | — | отключить горячие клавиши |
| `--item-help` | — | help-текст пункта |
| `--help-button` | — | кнопка Help (код 2) |
| `--help-label` | ТЕКСТ | подпись Help |
| `--help-status` | — | состояние списка/формы в HELP |
| `--help-tags` | — | в HELP всегда тег |
| `--visit-items` | — | включить список в обход Tab |
| `--max-input` | N | предел ввода (2048) |
| `--insecure` | — | пароль звёздочками |
| `--reorder` | — | buildlist: порядок добавления |

### 7.5. Кнопки и подписи

| Опция | Аргумент | Назначение |
|---|---|---|
| `--ok-label` | ТЕКСТ | подпись OK |
| `--cancel-label` | ТЕКСТ | подпись Cancel |
| `--yes-label` | ТЕКСТ | подпись Yes |
| `--no-label` | ТЕКСТ | подпись No |
| `--exit-label` | ТЕКСТ | подпись EXIT |
| `--extra-button` | — | дополнительная кнопка (код 3) |
| `--extra-label` | ТЕКСТ | подпись Extra/Rename |

### 7.6. Вывод и диагностика

| Опция | Аргумент | Назначение |
|---|---|---|
| `--stdout` | — | результат в stdout |
| `--stderr` | — | результат в stderr |
| `--output-fd` | FD | результат в дескриптор |
| `--input-fd` | FD | клавиатура из дескриптора |
| `--separate-output` | — | по одному результату в строке |
| `--output-separator` | СТРОКА | разделитель результатов |
| `--separate-widget` | СТРОКА | разделитель виджетов цепочки |
| `--quoted` | — | кавычки по необходимости |
| `--single-quoted` | — | одиночные кавычки |
| `--last-key` | — | код последней клавиши |
| `--sleep` | СЕК | пауза после виджета |
| `--timeout` | СЕК | таймаут ожидания |
| `--trace` | ФАЙЛ | журнал аргументов/клавиш |

### 7.7. Синонимы и совместимость

Принимаются синонимы dialog/whiptail:

`--guage` → `--gauge`, `--nocancel` → `--no-cancel`, `--noitem` →
`--no-items`, `--notags` → `--no-tags`, `--ok-button` → `--ok-label`,
`--cancel-button` → `--cancel-label`, `--yes-button` → `--yes-label`,
`--no-button` → `--no-label`, `--topleft` → `--begin 0 0`,
`--scrolltext` → `--scrollbar`, `--separator` → `--separate-output`.

Игнорируются как совместимые: `--beep`, `--beep-after`, `--fb`,
`--fullbutton`, `--fixed-font`, `--icon`, `--screen-center`,
`--auto-placement`, `--allow-close`, `--no-close`, `--under-mouse`,
`--wmclass`, `--keep-colors`, `--smooth`, `--no-cr-wrap`.

---

## 8. Справочник виджетов

### 8.1. `--menu`

```
--menu ТЕКСТ H W H_СПИСКА [ТЕГ ОПИСАНИЕ]...
```

![Меню](images/menu.png){width=6.72cm}


Меню. Up/Down/Home/End/PgUp/PgDn, горячие клавиши (первый символ тега
или описания, цифры 1..9), Tab/Backtab, Enter. Возвращает тег выбранного
пункта. `--item-help` добавляет поле HELP; `--no-items` оставляет только
ТЕГ; `--no-tags` скрывает тег.

```sh
tag=$(cdialog --stdout --menu "Файл:" 0 0 0 \
    open "Открыть" save "Сохранить" quit "Выход")
```

### 8.2. `--checklist`

```
--checklist ТЕКСТ H W H_СПИСКА [ТЕГ ОПИСАНИЕ ON|OFF]...
```

![Checklist](images/checklist.png){width=10.85cm}


Независимые отметки. Space переключает пункт; Enter возвращает
отмеченные теги. `--separate-output` — по одному в строке;
`--output-separator` — свой разделитель; `--quoted`/`--single-quoted` —
кавычки.

```sh
components=$(cdialog --stdout --separate-output \
    --checklist "Компоненты:" 0 0 0 \
    core "Ядро" on docs "Документация" off)
```

### 8.3. `--radiolist`

```
--radiolist ТЕКСТ H W H_СПИСКА [ТЕГ ОПИСАНИЕ ON|OFF]...
```

![Radiolist](images/radiolist.png){width=10.85cm}


Один выбор. Space ставит отметку (снимая остальные), Enter возвращает
тег отмеченного пункта.

### 8.4. `--inputmenu`

```
--inputmenu ТЕКСТ H W H_СПИСКА [ТЕГ ОПИСАНИЕ]...
```

![Inputmenu](images/inputmenu.png){width=10.85cm}


Меню с кнопкой Rename (F2). Переименование возвращает
`RENAMED ТЕГ НОВОЕ_ОПИСАНИЕ` и код 3; обычный Enter — тег.

### 8.5. `--buildlist`

```
--buildlist ТЕКСТ H W H_СПИСКА [ТЕГ ОПИСАНИЕ STATUS]...
```

![Buildlist](images/buildlist.png){width=13.73cm}


Два списка: слева невыбранные, справа выбранные. Space/Enter переносит
пункт, `^`/`$` переключают список, Tab/Backtab и `--visit-items`
управляют обходом. Результат — теги правого списка; `--reorder` —
порядок добавления, иначе порядок ввода.

### 8.6. `--treeview`

```
--treeview ТЕКСТ H W H_СПИСКА [ТЕГ ОПИСАНИЕ STATUS ГЛУБИНА]...
```

![Treeview](images/treeview.png){width=10.85cm}


Иерархический список. Left/Right сворачивают/разворачивают узел,
Up/Down двигают выбор, Space отмечает пункт. Возвращает тег отмеченного
пункта.

### 8.7. `--inputbox`

```
--inputbox ТЕКСТ H W [НАЧАЛЬНОЕ_ЗНАЧЕНИЕ]
```

![Inputbox](images/inputbox.png){width=6.72cm}


Строка ввода. Left/Right/Home/End, Backspace/Delete, вставка, прокрутка;
`--max-input` ограничивает длину. Enter/OK возвращает строку.

### 8.8. `--passwordbox` / `--password`

```
--passwordbox ТЕКСТ H W [НАЧАЛЬНОЕ_ЗНАЧЕНИЕ]
```

![Passwordbox](images/passwordbox.png){width=6.72cm}


Скрытый ввод. По умолчанию символы не отображаются; `--insecure`
показывает звёздочки. Начальное значение видно в таблице процессов —
использовать осторожно.

### 8.9. `--form`, `--mixedform`, `--passwordform`

```
--form ТЕКСТ H W ВЫСОТА_ФОРМЫ
       [МЕТКА LY LX ITEM IY IX FLEN ILEN]...
--mixedform ... ITYPE
--passwordform ...
```

![Form](images/form.png){width=6.72cm}

![Mixedform](images/mixedform.png){width=6.72cm}

![Passwordform](images/passwordform.png){width=6.72cm}


Поля формы. Up/Down (Ctrl+N/P) переключают поля, Tab/Backtab — кнопки,
Left/Right/Home/End двигают курсор, Backspace/Delete правят. FLEN —
видимая длина, ILEN — предел ввода (0 означает FLEN). FLEN=0 или <0 —
поле только для чтения и не выводится. ITYPE: 1 hidden, 2 readonly.
Результат — значения редактируемых полей, каждое с переводом строки или
`--output-separator`.

```sh
cdialog --stdout --form "Параметры" 0 0 4 \
    "Имя:" 1 1 "" 1 12 20 40 \
    "Путь:" 2 1 "/usr/local" 2 12 20 40
```

### 8.10. `--textbox`

```
--textbox ФАЙЛ H W
```

![Textbox](images/textbox.png){width=10.85cm}


Просмотр файла: Up/Down/PgUp/PgDn/Home/End, Left/Right и `h/l`, `0`
сбрасывает сдвиг, `/` и `?` — поиск, `B/N` — страницы. Кнопка EXIT
(подпись `--exit-label`).

### 8.11. `--editbox`

```
--editbox ФАЙЛ H W
```

![Editbox](images/editbox.png){width=12.91cm}


Многострочный редактор: стрелки/Home/End/PgUp/PgDn, Backspace/Delete,
Enter разбивает строку; Tab уводит на кнопки. Результат — содержимое
файла с правками.

### 8.12. `--tailbox`, `--tailboxbg`

```
--tailbox ФАЙЛ H W
--tailboxbg ФАЙЛ H W
```

![Tailbox](images/tailbox.png){width=10.85cm}

![Tailboxbg](images/tailboxbg.png){width=10.85cm}


`--tailbox` следит за файлом (аналог `tail -f`), `--tailboxbg` сразу
возвращает 0; с `--no-kill` печатает PID.

### 8.13. `--fselect`, `--dselect`

```
--fselect ПУТЬ H W
--dselect КАТАЛОГ H W
```

![Fselect](images/fselect.png){width=12.91cm}

![Dselect](images/dselect.png){width=12.91cm}


Выбор файла/каталога: два окна (каталоги/файлы) и строка ввода.
Tab/стрелки переключают окна, Space копирует выбор, печатный символ
переключает на ввод и ищет совпадение, Enter возвращает путь.

### 8.14. `--calendar`

```
--calendar ТЕКСТ H W [ДЕНЬ [МЕСЯЦ [ГОД]]]
```

![Calendar](images/calendar.png){width=7.54cm}


Календарь с учётом длин месяцев и leap year. Стрелки/Tab/цифры меняют
дату. Результат — `DD/MM/YYYY` или `--date-format` (strftime).
`--week-start`/`--iso-week` задают неделю.

### 8.15. `--timebox`

```
--timebox ТЕКСТ H W [ЧАС [МИНУТА [СЕКУНДА]]]
```

![Timebox](images/timebox.png){width=6.72cm}


Выбор времени. Результат — `HH:MM:SS` или `--time-format`.

### 8.16. `--rangebox`

```
--rangebox ТЕКСТ H W MIN MAX ЗНАЧЕНИЕ
```

![Rangebox](images/rangebox.png){width=6.72cm}


Число из диапазона. Left/Right выбирают разряд, `+`/`-` и цифры меняют
значение, Home/End — min/max, PgUp/PgDn — сдвиг на колонку.

### 8.17. `--gauge`

```
--gauge ТЕКСТ H W [ПРОЦЕНТ]
```

![Gauge](images/gauge.png){width=10.85cm}


Шкала. Проценты читаются из stdin построчно. Протокол `XXX`:
`XXX`, процент, строки подписи, `XXX`. EOF — код 0.

```sh
( for p in 0 25 50 75 100; do echo "$p"; sleep 1; done ) | \
    cdialog --gauge "Установка..." 0 0 0
```

### 8.18. `--mixedgauge`

```
--mixedgauge ТЕКСТ H W ПРОЦЕНТ [ТЕГ ОПИСАНИЕ]...
```

![Mixedgauge](images/mixedgauge.png){width=8.78cm}


Шкала со списком статусов. stdin не читает, сразу возвращает 0.

### 8.19. `--pause`

```
--pause ТЕКСТ H W СЕКУНД
```

![Pause](images/pause.png){width=10.85cm}


Обратный отсчёт. Enter/OK — 0, Cancel/Esc — 255, Ctrl+C — 130.
`--timeout` игнорируется.

### 8.20. `--programbox`, `--progressbox`, `--prgbox`

```
--programbox [ТЕКСТ] H W
--progressbox [ТЕКСТ] H W
--prgbox [ТЕКСТ] КОМАНДА H W
```

![Programbox](images/programbox.png){width=10.85cm}

![Progressbox](images/progressbox.png){width=10.85cm}

![Prgbox](images/prgbox.png){width=10.85cm}


Потоковый вывод stdin или команды. `--progressbox` завершается по EOF,
`--programbox` ждёт Enter, `--prgbox` выполняет команду через `sh -c`.

### 8.21. `--yesno`

```
--yesno ТЕКСТ H W
```

![Yesno](images/yesno.png){width=6.51cm}


Вопрос Yes/No. Подписи — `--yes-label`/`--no-label`; `--defaultno` —
No по умолчанию; `--extra-button` — третья кнопка.

### 8.22. `--msgbox`, `--infobox`

```
--msgbox ТЕКСТ H W
--infobox ТЕКСТ H W
```

![Msgbox](images/msgbox.png){width=10.23cm}

![Infobox](images/infobox.png){width=10.85cm}


Сообщение с OK (msgbox прокручивается) или информационное окно без
ожидания (infobox сразу возвращает 0).

---

## 9. Клавиатура

### 9.1. Общие клавиши

| Клавиша | Действие |
|---|---|
| Up/Down | перемещение по списку/полям, прокрутка |
| PgUp/PgDn | страница; в rangebox — сдвиг шкалы |
| Home/End | начало/конец списка или текста |
| Space | отметка checklist/radiolist, перенос buildlist, выбор treeview |
| Tab/Backtab | обход кнопок; с `--visit-items` — вместе со списком |
| Left/Right | курсор в поле; в меню/списке — кнопки |
| Enter | подтвердить/нажать кнопку |
| Esc | отмена текущего виджета (255) |
| Ctrl+C | прервать сценарий (130) |
| F1 | показать `--hfile` |
| F2 | Rename в inputmenu |

### 9.2. Особенности

- Фокус по умолчанию стоит на кнопке OK (Yes); Tab переводит на
  Extra, Cancel, Help.
- Стрелки и ввод работают независимо от фокуса кнопки: список и поле
  остаются активными.
- В форме Up/Down переключают поля, Tab — кнопки.
- В fselect/dselect Tab/стрелки переключают окна, Space копирует
  выбранное в строку.

---

## 10. Текст, пробелы, цвета

### 10.1. Whitespace

- `--cr-wrap` — сохранять переводы строк;
- `--trim` — убрать ведущие/повторные пробелы и переводы строк;
- `--no-collapse` — не сжимать пробелы/табы;
- `--no-nl-expand` — не превращать `\n` в перевод строки;
- `--tab-correct` и `--tab-len N` — раскрывать табы;
- `--column-separator` — выравнивать колонки списков.

### 10.2. Цвета

`--colors` включает разбор `\Z`-последовательностей:

- `\Z0`…`\Z7` — цвета ANSI;
- `\Zb`/`\ZB` — bold on/off;
- `\Zr`/`\ZR` — reverse on/off;
- `\Zu`/`\ZU` — underline on/off;
- `\Zn` — сброс.

`--color-mode 2` применяет цвета к содержимому textbox/tailbox/
programbox.

---

## 11. Go-API

### 11.1. Разбор и запуск

```go
import "github.com/azorg/cdialog"

cmd, err := cdialog.Parse([]string{
    "--title", "Deploy",
    "--yesno", "Continue?", "0", "0",
})
if err != nil { return err }
code := cdialog.Run(cmd) // печать результата, как shell-утилита
```

### 11.2. Встраивание

```go
cmd := &cdialog.Command{
    Kind:  cdialog.KindMenu,
    Title: "Profile",
    Items: []cdialog.Item{
        {Tag: "user", Desc: "User"},
        {Tag: "root", Desc: "Root"},
    },
}
value, code, err := cdialog.Execute(cmd) // без печати и argv
```

`Execute` не печатает результат и не запускает subprocess. `Run`
сохраняет поведение shell-утилиты.

### 11.3. Прогресс

```go
code, err := cdialog.Progress(ctx, &cdialog.Command{
    Kind: cdialog.KindGauge, Title: "Mining", Text: "working",
}, updates) // updates <-chan int, 0..100
```

### 11.4. Ошибки и версия

- `ErrNoTTY` — TUI недоступен;
- `ErrNotWidget` — help/version не виджет;
- `ErrNilCommand` — nil-команда;
- `Version` — подставляется `-ldflags`.

### 11.5. Цепочки в API

`Parse` заполняет `Command.Next`; `Run` выполняет цепочку. `Execute`
возвращает объединённый результат.

---

## 12. Рецепты

### 12.1. Отмена и Ctrl+C

```sh
if value=$(cdialog --stdout --inputbox "Значение:" 0 0); then
    echo "ok: $value"
else
    case $? in
    1|255) echo "отменено" ;;
    130)   exit 130 ;;
    2)     echo "help" ;;
    3)     echo "extra" ;;
    esac
fi
```

### 12.2. Обязательный выбор

```sh
until tag=$(cdialog --stdout --menu "Выберите:" 0 0 0 \
        a "Вариант A" b "Вариант B"); do
    [ $? -eq 1 ] && exit 1
done
```

### 12.3. Форма

```sh
result=$(cdialog --stdout --form "Параметры" 0 0 4 \
    "Имя:" 1 1 "" 1 12 20 40 \
    "Путь:" 2 1 "/usr/local" 2 12 20 40) || exit 1
name=$(printf '%s\n' "$result" | sed -n 1p)
path=$(printf '%s\n' "$result" | sed -n 2p)
```

### 12.4. Выбор файла

```sh
file=$(cdialog --stdout --fselect "$HOME/" 0 0) || exit 1
```

### 12.5. Прогресс из команды

```sh
( for p in 0 10 25 50 75 100; do echo "$p"; sleep 0.5; done ) | \
    cdialog --gauge "Установка..." 0 0 0
```

### 12.6. Несколько виджетов

```sh
cdialog --stdout --separate-widget $'\n' \
    --inputbox "Имя:" 0 0 --and-widget \
    --checklist "Компоненты:" 0 0 0 \
    core "Ядро" on docs "Документация" off
```

### 12.7. Неинтерактивный режим

```sh
if [ ! -t 0 ] || [ "${TERM:-}" = dumb ]; then
    # TUI недоступен: cdialog вернёт 255, используйте значения по умолчанию
    name="default"
else
    name=$(cdialog --stdout --inputbox "Имя:" 0 0 "default") || name="default"
fi
```

---

## 13. Переход с dialog

### 13.1. Что менять не нужно

- аргументы виджетов;
- общие опции и синонимы;
- коды возврата и формат результата;
- `--stdout`/`--output-fd`/`--separate-output`;
- `--and-widget` и `--separate-widget`;
- переменные `DIALOG*`.

### 13.2. Что проверить

- визуальное оформление (ожидаемо отличается);
- `Ctrl+C` (cdialog — 130);
- `--insecure` (звёздочки);
- `--tailboxbg` (нет отдельного фонового процесса);
- пароль по умолчанию (не отображается).

### 13.3. Чек-лист

1. Заменить `dialog` на `cdialog`.
2. Прогнать сценарии с `--stdout` и проверить коды.
3. Проверить отмену/Esc/Ctrl+C.
4. Проверить формы и файловые диалоги.
5. Прогнать `make matrix` на эталонном dialog.

---

## 14. Диагностика

### 14.1. Проверка версии и помощи

```sh
cdialog --version
cdialog --help
cdialog --print-maxsize
cdialog --print-text-only "проверка" 0 40
```

### 14.2. Трассировка

```sh
cdialog --trace /tmp/cdialog.trace --menu "m" 0 0 0 a one
cat /tmp/cdialog.trace
```

### 14.3. Типовые ошибки

| Симптом | Причина | Решение |
|---|---|---|
| код 255, сообщение TUI unavailable | нет TTY или `TERM=dumb` | запускать в терминале; `--help/--version` работают всегда |
| код 255 «unknown option» | опечатка/неизвестная опция | `--help`, `--ignore` |
| пустой результат | Cancel/Esc или Help | проверять код, а не только вывод |
| «мусор» в `$(...)` | результат в stderr | использовать `--stdout` |
| пароль виден | `--insecure` | убрать опцию |

### 14.4. Матрица

`make matrix` запускает dialog и cdialog в tmux с одинаковыми
аргументами/клавишами и сравнивает код и stdout. При отсутствии
dialog/tmux матрица завершается FAIL.

---

## 15. Безопасность

- Пароль по умолчанию не отображается; `--insecure` — осознанный
  компромисс.
- Начальное значение пароля в argv видно в `ps`; не передавайте секреты
  аргументами.
- `--trace` пишет клавиши в файл; не используйте для секретов.
- Результат пишется в выбранный поток; не направляйте пароли в
  общедоступные файлы.
- cdialog не читает конфигурацию приложения и не пишет файлы, кроме
  `--trace` и `--create-rc`.

---

## 16. Совместимость и матрица

Полная матрица — `doc/ai/PARITY-MATRIX.md`. Кратко:

- все 29 виджетов dialog 1.3;
- все общие опции и синонимы;
- форматы результатов, разделители, кавычки;
- коды 0/1/2/3/5/130/255 и `DIALOG*`;
- цепочки `--and-widget`.

Тесты: unit/UI/PTY, `options_test.go`, `widgets_parity_test.go`,
`tests/matrix-dialog.sh` (66 сценариев).

---

## 17. FAQ

**Чем cdialog отличается от dialog?**
Функционально — ничем в заявленном контракте; визуально — оформлением.

**Почему результат в stderr?**
Так исторически делает dialog. Используйте `--stdout` для stdout.

**Почему `$(cdialog ...)` пуст?**
Виджет отменён (код 1/255) или результат ушёл в stderr.

**Как получить код возврата?**
`$?` после вызова; 0 — OK, 1 — Cancel, 2 — Help, 3 — Extra,
130 — Ctrl+C, 255 — Esc/нет TTY.

**Как отключить проверку TTY?**
Нельзя: TUI требует терминал. Для неинтерактивных сценариев
предусмотрите fallback по коду 255.

**Есть ли Windows?**
Основная среда — Linux/Unix; tcell поддерживает и другие терминалы,
но PTY/матрица проверяются на Linux.

---

## 18. Ссылки и лицензия

- `doc/SPEC/SPEC.md` — нормативные требования;
- `doc/man/cdialog.1` — man-страница;
- `doc/ai/PARITY-MATRIX.md` — матрица паритета;
- `AGENTS.md`, `doc/CODING-STANDARD.md` — правила проекта;
- лицензия MIT, Copyright (c) 2026 Alex Zorg;
- лицензии сторонних компонентов — `doc/licenses/`.
