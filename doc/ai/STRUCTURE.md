# cdialog — СТРУКТУРА РЕПОЗИТОРИЯ

==============================================================================

Дата: 2026.12.03 Назначение: карта файлов и каталогов; что где лежит и что можно править.

---

## 1. ДЕРЕВО

cdialog/

```
  .github/workflows/ci.yml     CI: build, vet, test, test-race
  .gitignore                   bin/, coverage, логи, случайные бинарники
  AGENTS.md                    правила работы AI-агентов
  AGENT-LOG.md                 история AI-сессий (продолжается)
  LICENSE                      MIT, Copyright (c) 2026 Alex Zorg
  Makefile                     сборка, тесты, проверки, install
  README.md                    обзор для пользователя (артефакт SPEC)
  TODO.md, PLAN.md            текущие задачи и направления
  tests/                       матрица dialog, no-tty, demo
  doc/SPEC/                    SPEC, IDEA, приложения (требования)
  VERSION.txt                  единственный источник номера версии
  go.mod, go.sum               модуль github.com/azorg/cdialog
```

```
  args.go                      Kind, Item, Command, Parse, все опции/виджеты
  args_test.go                 разбор CLI и негативные случаи
  options_test.go              все общие опции, синонимы, цепочки, env
  cdialog.go                   Version, ошибки, Run, Execute, спецрежимы
  doc.go                       пакетная документация
  execute_test.go              Execute и Progress на SimulationScreen
  layout_test.go               рамка, перенос, ширина рун, размеры
  menu_test.go                 строки меню, теги, индикаторы прокрутки
  messages_test.go             runtime-сообщения только на английском
  progress.go                  Progress: шкала по каналу процентов
  pty_linux_test.go            реальный PTY: Run, клавиши, коды, Ctrl+C
  result_test.go               вывод результата и коды возврата
  form.go                      --form/--mixedform/--passwordform
  form_test.go                 формы: разбор/UI
  ui.go                        экран, рамка, меню/списки/ввод/сообщения
  ui_test.go                   поведение виджетов на SimulationScreen
  extra.go                     fselect/dselect, editbox, inputmenu, buildlist, treeview
  boxes.go                     textbox/tailbox/tailboxbg/pause
  misc.go                      rangebox/timebox/calendar/gauge/mixedgauge/programbox/prgbox
  text.go                      пробелы, \Z-цвета, strftime, кавычки
  trace.go                     --trace и коды клавиш (--last-key)
  fd_unix.go, fd_other.go      --input-fd (dup2) и не-Unix заглушка
  widgets_parity_test.go       поведение виджетов паритета и опций
```

cmd/cdialog/

```
    main.go                    точка входа: argv -> Parse -> Run
    doc.go                     документация команды
```

doc/

```
    CODING-STANDARD.txt        обязательный кодинг-стандарт
    ai/                        служебные документы AI (см. ниже)
    licenses/                  тексты лицензий сторонних компонентов
    man/cdialog.1              man-страница
```

tests/

cdialog-demo.sh интерактивная демонстрация всех виджетов
matrix-dialog.sh дифференциальная матрица против dialog 1.3 (гейт)
no-tty.sh      регресс отсутствия TTY
docs.sh        проверка документов и версии

---

## 2. doc/ai/

```
  README.txt                   соглашения серии, типы документов
  STRUCTURE.txt                этот файл
  STATE.txt                    текущее состояние, проверки, открытые задачи
  plans/README.md              правила ведения планов
  plans/0001.plan-bootstrap.txt   старт проекта и переход потребителей
  bugs/README.md               реестр баг-отчётов и правила
  audit/                       аудиты (0001 docs, 0002 debt)
  quality/TERMINAL-PROTOCOL.md протокол L5 (Astra/Aurora)
```

Новые документы:

```
    plans/NNNN.plan-кратко.txt      план работ
    bugs/NNNN.кратко.txt            баг-отчёт
    quality/*.txt                   замеры покрытия/производительности
    audit/*.txt                     аудит (при необходимости)
```

Каждый план и баг содержит раздел «Пакеты»: какие файлы/пакеты затронуты и что именно меняется. Документы маркеров File/EOF не имеют.

---

## 3. ЧТО ГЕНЕРИРУЕТСЯ, А ЧТО ПРАВИТСЯ РУКАМИ

 - bin/ - только результат make build; в git не входит.
 - test-cover.html - результат make cover; в git не входит.
 - README.md, doc/SPEC/**, AGENTS.md, doc/** - ручные документы;
 - go.mod/go.sum - go mod tidy; версии фиксируются осознанно.
 - AGENT-LOG.md - дописывается вручную (агентами), старые записи
сохраняются.

---

## 4. ГРАНИЦЫ

 - Корневой пакет cdialog не импортирует cmd/ и не знает о конкретных
приложениях и Fyne.

 - cmd/cdialog импортирует только корневой пакет и стандартную библиотеку.
 - Тесты пакета могут использовать creack/pty; runtime-зависимостей
больше, чем tcell + uniseg, быть не должно без решения Автора.
