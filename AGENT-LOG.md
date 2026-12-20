# AGENT-LOG — журнал ИИ-агента (cdialog)

Ведётся агентом по каждому законченному изменению; не нормативный. До 2026-12-13 файл назывался `ChangeLog.ai` (ai-rnd D-16, playbook E); записи и порядок не менялись.

## 2026-12-18 [Пт] (модель AI-ассистент, pi) <AI/pi>

- Внедрение требований безопасной разработки ai-rnd (REGULATION §6.9):
  - `doc/SPEC/SPEC-F-security.md` (активы, границы доверия, модель
    угроз, классы C-01..C-12, внутренний аудит ошибок),
    `SPEC-J-external-norms.md` (§4a SSDF/ASVS, §4b),
    `SPEC-U-normative-refs.md`; `REQ-SDL-001..005` в SPEC.md (§10);
  - чек-лист `checklists/secure-development.md`, блок
    «0. Классификация ошибки» в `templates/bug.md`;
  - внутренний аудит всех ошибок: `doc/ai/audit/
    2026-12-internal-audit-all-errors.md` (баги 0001, 0002; отчёты
    0001/0002 как входы; повторов классов нет);
  - гейт `make secdev-check` (в `process-check`), тест
    `secdev_process_test.go`, план 0008, решение D-06;
  - `make process-check`, `make check` — PASS; код и контракты не
    менялись.

## 2026-12-18 [Пт] (модель AI-ассистент, pi) <AI/pi>

- Внедрение строгого управления техдолгом ai-rnd (REGULATION §5.7,
  коммит `b8a3317`):
  - `doc/SPEC/SPEC-T-debt.md` (REQ-DEBT-001..008, AC-DEBT-01/02),
    `SPEC.md`, `SPEC-N-doc-tree.md`, `templates/debt.md`;
  - реестр `doc/ai/debt/TECH-DEBT.md` переведён на `### TD-NNN` с
    полями по статусу, сводка генерируется `debt_check.py --update`;
    TD-006 подтверждён решением D-05;
  - гейт `make debt-check` + `tests/debt-gate.sh` в `process-check`,
    `scripts/brief.sh` показывает очередь и красный флаг, тест
    трассировки `process_debt_test.go`, план `0007`;
  - обновлены DOCS-INVENTORY/tests/docs.sh и code-docrefs.conf;
    `make check` — PASS; код и контракты не менялись.

## 2026-12-18 [Пт] (модель AI-ассистент, pi) <AI/pi>

- Внедрение последних доработок ai-rnd (REGULATION §5.16, коммиты
  `cad06f0`/`e5e0840`): процесс внешнего аудита как процесс сессий,
  классификация первопричин (UPSTREAM/CORE/MIXED), обязательный явный
  upstream-ответ, итоговый отчёт MD+PDF с отпечатком.
  - Шаблоны `templates/external-audit.md`,
    `templates/external-audit-report.md`, `templates/bug.md`.
  - SPEC: `REQ-DEF-001` уточнён, `REQ-AUD-003..006`; гейт
    `scripts/audit-check.py` (`make audit-check` в `process-check`).
  - `doc/ai/PROCESS-0.0.2.md` §9, `AGENTS.md`, `doc/ai/bugs/README.md`,
    `doc/ai/audit/README.md`, `SPEC-N`; IDEA: принцип I-07 дополнен,
    `IDEA.pdf` пересобран; тест трассировки, план `0006`.
  - Код и контракты не менялись; старые записи не переписаны.

## 2026-12-17 [Чт] (модель AI-ассистент, pi) <AI/pi>

- Миграция на уточнённый регламент ai-rnd (IDEA-артефакт, протоколы
  испытаний, git-flow):
  - `IDEA.md` перенесён в корень (`git mv doc/SPEC/IDEA.md IDEA.md`),
    переработан по шаблону: принципы `I-01..I-09`
    (`idea:principles`), достаточность, оценка эффективности,
    карта `idea:spec-map` на `REQ-BUILD/CLI/UI/QA/COMPAT/DOC/OBS/
    DEF/CHG/AUD/ROLE/INV`; собран производный `IDEA.pdf`
    (отпечаток `IDEA-SHA256`).
  - SPEC: новый `REQ-BUILD-001` (статический бинарник, версия из
    VERSION.txt, потребители без копий); `REQ-DOC-004` (IDEA — живой
    артефакт); устранён конфликт ID: требование code-docrefs из
    «ПЕРЕДАЧА КОДА ВНЕ ПРОЕКТА» (дублировало REQ-DOC-001 §10) —
    перенумеровано в `REQ-DOC-003`; сводка §10 дополнена.
  - Makefile: цели `idea-check`/`idea-pdf`, `idea-check` в `check`/
    `process-check`.
  - Протоколы (§2.6/§13.F): `templates/protocol.md`,
    `templates/load-report.md`, `doc/ai/qa/README.md` — терминология
    «отчёт»/«протокол испытаний», именование, серия `load/`.
  - AGENTS.md: объявлен регламент git-flow (§5.12.1.0): GitHub Flow,
    ствол `main`.
  - `make idea-check` PASS; код и контракты не менялись.


## 2026.12.15 [Вт] (модель AI-ассистент, pi) <AI/pi>

- Миграция на актуальный каркас ai-rnd (план 0007, RSCH-0016):
  процесс `doc/ai/PROCESS-0.0.2.md` §8, план `0005`;
  классы знания `CODE-INVARIANTS.md` и `PITFALLS.md`,
  терминология `GLOSSARY`/FAQ, шаблоны/проверки по свойству.
- Код и контракты не менялись; старые записи сохранены.

## 2026.12.14 [Вс] (модель AI-ассистент, pi) <AI/pi>

- ЗАКРЫТО (техдолг/TODO): TD-001/003/005 и CD-0001..0004;
  аудит `doc/ai/audit/0002.tech-debt-closure.md`, `TODO.md` пуст,
  `TECH-DEBT.md` — открытого долга нет.
- ДОБАВЛЕНО: `scripts/trace.sh` проверяет все REQ/INV из SPEC
  (trace-coverage 40/40); `make coverage-check` (90.0%, гейт в CI);
  `doc/ai/quality/TERMINAL-PROTOCOL.md` (L5, принят без стенда).
- ДОБАВЛЕНО: тесты `process_test.go`, `coverage_*.go` — покрытие
  root 64% → 90.0%; теги INV-001..005, REQ-OBS/QA/AUD/DEF/DOC/ROLE.
- ИСПРАВЛЕНО: ширина снимков рассчитывается из пикселей (192 dpi,
  4…16 см), шрифт сопоставим с основным текстом (A-13); пустой
  buildlist возвращает 1, а не зависает.
- ПРОВЕРЕНО: `make check`, `make coverage-check`, `make docs`,
  `make docs-check`, `make ci`, `make matrix` (66/66).

## 2026.12.14 [Вс] (модель AI-ассистент, pi) <AI/pi>

- ДОБАВЛЕНО (REQ-DOC-002): полное руководство `doc/release/cdialog.md`
  (1084 строки, 29 разделов виджетов, рецепты/API/переход с dialog) и
  29 снимков `doc/release/images/*.png`; снимки генерируются
  `scripts/make-screenshots.sh` (tmux + SVG + LibreOffice PNG).
- ИСПРАВЛЕНО: `scripts/build-docs.sh` — A4/поля, `--resource-path` для
  картинок, `markdown-smart` (не ломать `--опции`), TOC depth 3; PDF
  руководства 24 страницы, 29 встроенных изображений.
- ДОБАВЛЕНО: `tests/docs-completeness.sh` (все виджеты/опции dialog,
  ссылки/размеры снимков, отсутствие устаревших формулировок) и
  `scripts/make-screenshots.sh --check`; включено в `make docs-check`.
- ДОКУМЕНТИРОВАНО: аудит `doc/ai/audit/0001.docs-completeness.md`
  (A-01…A-12 закрыты, R-01…R-04 приняты), SPEC §1.5a/§7.7/§9.5,
  SPEC-N/R/G, README, STATE, STRUCTURE, DECISIONS D-04.
- ПРОВЕРЕНО: `make docs`, `make docs-check`, `make check`, `make ci`,
  `make matrix` (66/66); PDF A4 24 стр.; 29 PNG.

## 2026.12.14 [Вс] (модель AI-ассистент, pi) <AI/pi>

- ДОБАВЛЕНО (паритет с dialog 1.3, 0.2.0): полный набор общих опций и
  синонимов dialog: --file/--args/--ignore/--and-widget/--, вывод
  (--stderr/--stdout/--output-fd/--input-fd, separators, quoted,
  single-quoted), кнопки/подписи, help/extra/default-button,
  help-status/help-tags/item-help, whitespace/colors/tab, timeout/sleep/
  last-key, print-*/create-rc/trace, DIALOGOPTS/DIALOG_*/DIALOG_TTY.
- ИСПРАВЛЕНО: fselect/dselect, editbox, inputmenu, buildlist, treeview
  были заглушками (возвращали входной путь/файл) — реализованы выбор,
  редактор, Rename (RENAMED, код 3), два списка с переносом и reorder,
  иерархия со сворачиванием. programbox/progressbox/prgbox сделаны
  потоковыми; gauge понимает протокол XXX; mixedgauge сразу 0;
  calendar учитывает длины месяцев/leap year; form получила курсор,
  flen/ilen и readonly; rangebox — разряды и +/-; pause — отсчёт.
- ДОБАВЛЕНО: text.go (whitespace, \Z-цвета, strftime, кавычки), trace.go,
  fd_unix.go/fd_other.go; --input-fd через dup2; --output-fd/коды из
  окружения; --print-size/--print-text-* совместимы по формату.
- ДОКУМЕНТИРОВАНО: SPEC 0.2.0 (полный паритет, все опции/виджеты,
  форматы/коды/цепочки/окружение), man cdialog(1) полностью переписан
  (все опции, виджеты, форматы, коды, примеры), README, PARITY-MATRIX,
  STATE, TODO/PLAN, план 0002, STRUCTURE, DOCS-INVENTORY.
- ДОБАВЛЕНО: options_test.go (все опции/синонимы/цепочки/env),
  widgets_parity_test.go (fselect/editbox/inputmenu/buildlist/treeview/
  calendar/range/programbox/progressbox/help/defaultno).
- ИСПРАВЛЕНО: tests/matrix-dialog.sh — дифференциальная матрица 66
  сценариев против dialog 1.3; отсутствие dialog/tmux — FAIL (не SKIP);
  make matrix входит в CI.
- ИСПРАВЛЕНО: фокус кнопок как в dialog (OK по умолчанию, Tab/Backtab
  только по кнопкам, --visit-items добавляет список), стрелки/ввод не
  зависят от фокуса кнопок; --last-key не печатается при Esc и не
  добавляет ведущий пробел; --no-items игнорируется при --no-tags.
- ПРОВЕРЕНО: make check, go test ./..., go test -race ./..., make matrix
  (66/66), gofmt/vet; VERSION 0.2.0. Запись D-03 в DECISIONS.

## 2026.12.13 [Вс] (модель AI-ассистент, pi) <AI/pi>

- ПЕРЕВЕДЕНО (ai-rnd D-20): README пакетов из go doc — README.md
  (ai-rnd/tools/godocmd), README.txt (go doc -all). Созданы
  `cmd/cdialog/README.md` и `README.txt`; корневой README рукописный —
  исключён в `godocmd.conf` (`.: skip`).
- Makefile: цели `readme`/`readme-check`, `readme-check` входит в
  `make check`; AGENTS и doc/CODING-STANDARD §9 — правило.

## 2026.12.12 [Сб] (модель AI-ассистент, pi) <AI/pi>

- ВЫПУСК 0.0.2: паритет с dialog — P0 матрица/harness, тесты.
- ДОБАВЛЕНО: doc/ai/PARITY-MATRIX.txt, план 0002, tests/matrix-dialog.sh
  (system dialog + tmux: yesno/input/password/menu/checklist/radiolist/
  msgbox/infobox/no-tty), tests/no-tty.sh, make matrix/no-tty.
- ИСПРАВЛЕНО: --passwordbox (синоним --password); radiolist — стрелки
  двигают подсветку, Enter возвращает выбранный (паритет dialog);
  баг 0002: без /dev/tty не вызывать Fini после ошибки Init (паника
  close of nil channel) — 255 без паники.
- ПРОВЕРЕНО: make check, go test ./..., tests/matrix-dialog.sh (10/10),
  tests/no-tty.sh; VERSION 0.0.2.


## 2026.12.03 (Ср) (модель AI-ассистент, pi) <AI/pi>

- ДОБАВЛЕНО: самостоятельный репозиторий github.com/azorg/cdialog -
  простая Go-альтернатива dialog(1): корневой пакет cdialog, команда
  cmd/cdialog, модуль Go 1.27, статическая сборка без CGO. Виджеты
  работают на tcell (pure Go), API Execute/Progress - без subprocess.
- ДОБАВЛЕНО: README.md, SPEC.md, AGENTS.md,
  doc/CODING-STANDARD.md, doc/ai/README.md, doc/ai/STRUCTURE.txt,
  doc/ai/STATE.md, doc/ai/plans/0001.plan-bootstrap.txt,
  doc/ai/bugs/README.txt, man-страница, лицензии сторонних
  компонентов.
- ДОБАВЛЕНО: Makefile (bin/cdialog, версия из VERSION.txt + git-хеш
  через -X github.com/azorg/cdialog.Version), VERSION.txt 0.0.1,
  CI GitHub Actions, .gitignore, tests/cdialog-demo.sh.
- ДОКУМЕНТИРОВАНО: назначение сформулировано как "простая Go-альтернатива
  dialog(1)"; упоминания посторонних проектов из репозитория убраны.
- ПРОВЕРЕНО: go test ./..., go test -race -count=1 ./..., go vet ./...,
  gofmt -s; CGO_ENABLED=0 go build ./cmd/cdialog.
- Фаза 2 (переход проектов-потребителей на модуль) не начата: файлы
  потребителей не изменялись. План - doc/ai/plans/0001.plan-bootstrap.txt.

------------------------------------------------------------------------------
ИСТОРИЯ ПАКЕТА: основная рабочая копия
------------------------------------------------------------------------------


## 2026.11.29 (Вс)

- ИСПРАВЛЕНО (долг 016, вариант A): в --menu тег пункта печатается
  только тогда, когда он не входит в описание отдельным словом.
  Списки регистратора передают в Tag тот же uid.ID, что уже есть в
  Desc, и строка выходила
  «fd005d19...4f - node x509+jwt exp=...  (fd005d19...4f)»: окно было
  почти вдвое шире нужного, а на терминале 80-100 колонок описание
  обрезалось. Введены menuLabel(desc,tag) и menuTagInDesc (ui.go):
  сравнение по словам, а не подстрокой - тег «diag» входит внутрь
  «Export diagnostics», и проверка подстрокой ошибочно прятала скобки
  там, где дублирования нет (поймано тестом). Пустой тег больше не
  печатается как «()». Пункты, где тег - отдельный ключ
  («Trust material  (trust)»), выглядят как раньше.
- ИСПРАВЛЕНО (там же, критерий 4.1): строка меню обрезалась на
  truncate(line, bw-6), хотя minW даёт ровно «> »+пункт+4 - последние
  2 символа самого длинного пункта терялись ВСЕГДА (в снимках
  регистратора обрезался uid.ID). Теперь bw-4 (текст кончается за
  одну ячейку до рамки), а у прокручиваемого списка запас bw-6
  сохранён - в столбце bx+bw-4 рисуются индикаторы «^»/«v».
- ДОБАВЛЕНЫ тесты menu_test.go: Test_Menu_TagInDescPrintedOnce (до
  фикса падал: окно шире строки, uid дважды),
  Test_Menu_EmptyTagNotPrinted (до фикса печаталось «()»),
  Test_Menu_TagSubstringOfWordPrinted и Test_Menu_TagShownWhenDistinct
  (регресс прежнего вида пунктов),
  Test_Menu_ScrollIndicatorNotOverwritten (длинный пункт в
  прокручиваемом списке не затирает «v» и не рвёт рамку).
- Проверки: GODEBUG=asyncpreemptoff=1 go test -race -count=1
  ./internal/cdialog/ ./internal/tui/ ./desktop/tui/ ./cmd/app-tui/ -
  PASS, покрытие cdialog 79.6%; go vet - чисто; снимки руководства
  §5.9 пересняты (make manual-shots-tui).


## 2026.11.09 (Пн)

- ИСПРАВЛЕНО (баг 0028): Enter на кнопке OK/extra в --inputbox и
  --password возвращает введённое значение, а не пустую строку.
  Раньше Tab -> OK -> Enter отдавал ("",0): emitResult не печатал
  ничего, вызывающий (_dlg инсталлятора) получал пустой ANSWER и
  сообщал "неверный пароль" при верном пароле (site-ca kit,
  запрос пароля ca.key). Контракт dialog(1) проверен на PTY:
  OK(0)/extra(3) - значение, Cancel(1)/Esc - пусто.
- ИСПРАВЛЕНО: --menu - Enter на кнопке возвращает подсвеченный тег
  (раньше пустой, и ui_menu молча подставлял default).
- ДОБАВЛЕНЫ тесты: Test_UI_Password_OkButtonKeepsValue,
  Test_UI_Inputbox_OkButtonKeepsValue,
  Test_UI_Inputbox_ExtraButtonKeepsValue,
  Test_UI_Menu_OkButtonKeepsSelection,
  Test_UI_Checklist_OkButtonKeepsSelection (контракт списка),
  Test_UI_Password_CancelButtonReturnsEmpty (негатив),
  Test_PTY_Password_OkButtonKeepsValue (реальный Run() в PTY:
  ввод -> Tab -> Enter; до фикса результат не печатался).
- doc/man/cdialog.1: уточнено, что Enter на OK/extra возвращает
  текущее значение поля/подсвеченный пункт.


## 2026.11.07 (Сб)

- ДОБАВЛЕНО: Execute(c) выполняет виджет в текущем процессе и
  возвращает результат без печати (TUI-приложениям не нужен argv и
  разбор вывода); Run сохраняет прежнее поведение для shell.
- ДОБАВЛЕНО: Progress(ctx,c,updates) - --gauge по каналу процентов:
  закрытие канала завершает шкалу, отмена ctx/Esc/Ctrl+C возвращает
  130/255. gauge разделён на источник и gaugeLoop; --gauge из stdin
  работает как раньше.
- ДОБАВЛЕНО: ErrNoTTY, ErrNotWidget, ErrNilCommand; runWith теперь
  возвращает ошибку инициализации экрана.
- ДОБАВЛЕНЫ тесты execute_test.go: dumb TERM, help/nil, обновления,
  отмена ctx, Esc.


## 2026.11.02 (Пн)

- ДОБАВЛЕНО: Ctrl+C в любом TUI-виджете возвращает 130 (CodeInterrupt,
  128 + SIGINT) и означает "прервать весь сценарий". Esc по-прежнему
  возвращает 255 и отменяет только текущий виджет. Обработка добавлена
  в --menu, --inputbox/--password, --checklist/--radiolist,
  --yesno/--msgbox и --gauge; helpText, doc.go и man cdialog(1)
  обновлены.
- ДОБАВЛЕНО: tests/cdialog-demo.sh останавливается на коде 130 (и по
  SIGINT вне TUI), а не переходит к следующему шагу; в итоговой
  справке указан код 130.
- ИСПРАВЛЕНО (гонка): readGauge получает stdin явным *os.File, а не
  читает глобальный os.Stdin из горутины (гонка с подменой os.Stdin
  в тестах, обнаружена Test_UI_Gauge_CtrlC под -race).
- ДОБАВЛЕНЫ тесты: Test_UI_CtrlC (все циклы виджетов),
  Test_UI_Gauge_CtrlC, Test_PTY_CtrlC (реальный 0x03 в PTY).


## 2026.11.01 (ВС)

- СИНХРОНИЗАЦИЯ: пакет приведён к общей версии с эталонной копией.
  cdialog.go, ui.go, ui_test.go, pty_linux_test.go и Makefile пакета
  идентичны; различаются только путь импорта в README (генерируется)
  и история в AGENT-LOG.md.
- ИСПРАВЛЕНО (регресс 2026.10.20): Version снова var и задаётся через
  -ldflags (CDIALOG_LDFLAGS). Вариант const молча игнорировал -X, и
  "cdialog --version" печатал 0.0.1 вместо версии сборки; helpText
  тоже var (конкатенация на старте).
- ИСПРАВЛЕНО (тесты, -race): runPTYCapture читал buf.String() без
  ожидания горутины io.Copy - гонка, Test_PTY_MenuHeight падал под
  -race в обоих проектах. Reader синхронизирован через readerDone
  (ожидание с таймаутом), sleep 50 мс убран.
- ИСПРАВЛЕНО (оформление): маркер EOF в pty_linux_test.go стоял в
  середине файла (после него был дописан Test_PTY_MenuHeight);
  перенесён в конец.
- ИСПРАВЛЕНО (Makefile): "make cdialog" был в .PHONY без правила и
  ничего не собирал; добавлена псевдоцель cdialog: $(CDIALOG).
- ПРОВЕРЕНО: make в каталоге пакета (fmt/simplify/vet/test-race/doc),
  make cdialog -> bin/cdialog 0.1.17+<хеш>; go test -race чист.


## 2026.10.29 (ЧТ)

- ИСПРАВЛЕНО (баг 0070): --menu игнорировал menu-height.
  Число видимых пунктов ограничивается MenuHeight, при скрытых пунктах
  рисуются ASCII-индикаторы прокрутки "^"/"v" (Unicode-стрелки не
  отображаются при LANG=C). Патч синхронно внесён в параллельную копию.
- ДОБАВЛЕН тест Test_PTY_MenuHeight (10 пунктов, menu-height=3,
  проверка индикатора).
- Инсталлятор (packaging/installer/lib/ui-dialog.sh): размеры окон
  считаются через tui_text_width/tui_text_height/tui_menu_height/
  tui_menu_list_height вместо 0/0/0.


## 2026.10.26 (Пн)

- СИНХРОНИЗАЦИЯ: из эталонной копии cdialog перенесены неконфликтующие
  чистки — runWith(screen) для тестов, удалены неиспользуемые
  newUI()/size()/close(), bodyH/maxTop объявляются без начальных
  значений (ineffassign). Критичные исправления этого проекта
  (результат печатается до Fini; Tab/Backtab обходят список и кнопки
  по кругу) сохранены: эталонная копия их ещё не содержит.
- ИСПРАВЛЕНО: результат печатается до Fini(), пока терминал ещё в
  raw-режиме. После Fini() ядро с ONLCR превращало "\n" в "\r\n",
  и Bash в "$(cdialog ...)" получал "keys\r": pki-kit не распознавал
  выбор меню, окно закрывалось, действие не выполнялось (симптом
  "нажал OK, ничего не произошло"). dialog(1) печатает результат в
  raw-режиме, поэтому с ним ошибка не проявлялась.
- ИСПРАВЛЕНО: в --menu/--checklist/--radiolist Tab/Backtab теперь
  обходят список и кнопки по кругу. Раньше Tab уводил фокус на
  [OK]/[Cancel], а вернуться в список было нельзя (BUG pki-kit TUI).
  После последней кнопки Tab возвращает фокус в список; Backtab с
  первой кнопки - тоже. Добавлены Test_UI_Menu_TabCycle и
  Test_UI_Checklist_TabCycle.


## 2026.10.22 (Чт)

- ИСПРАВЛЕНО: в inputbox Tab/Backtab теперь обходят поле ввода и
  кнопки по кругу; после последней кнопки фокус возвращается в
  строку, иначе из режима кнопок нельзя было вернуться к правке
  (BUGS-installer.txt п.2). Добавлен Test_UI_InputTabCycle.
- Стрелки Left/Right на кнопках по-прежнему перебирают только
  кнопки; в поле ввода - двигают курсор.


## 2026.10.19 (ВС)

- ДОБАВЛЕНО: пакет cdialog - переносимая замена dialog (TUI на tcell,
  ASCII-рамка, без внешних зависимостей).
  Виджеты: --menu, --checklist, --radiolist, --inputbox, --password,
  --yesno, --msgbox, --infobox, --gauge.
  Опции: --title, --backtitle, --stdout, --default-item, --defaultno,
  --ok-label, --cancel-label, --extra-button, --extra-label,
  --separate-output, --insecure, --clear.
  Коды возврата 0/1/3/255; результат печатается при кодах 0 и 3 (как в
  dialog(1)); TERM=dumb -> 255.
- ДОБАВЛЕНО: тесты args_test.go, ui_test.go (tcell.SimulationScreen),
  layout_test.go (рамка/перенос/длинные слова/ширина рун),
  result_test.go, messages_test.go (runtime-сообщения на английском),
  pty_linux_test.go (реальный терминал через creack/pty).
- ДОБАВЛЕНО: tests/cdialog-demo.sh - интерактивная демонстрация всех
  виджетов и опций для ручной проверки TUI.

------------------------------------------------------------------------------
ИСТОРИЯ ПАКЕТА: параллельная рабочая копия
------------------------------------------------------------------------------


## 2026.11.09 (Пн)

- ИСПРАВЛЕНО (баг 0100): Enter на кнопке OK/extra в --inputbox и
  --password возвращает введённое значение, а не пустую строку.
  Раньше Tab -> OK -> Enter отдавал ("",0): emitResult не печатал
  ничего, вызывающий (оболочка инсталлятора с --stdout) получал
  пустой ANSWER - для запроса пароля это выглядело как "неверный
  пароль" при верном пароле. Контракт dialog(1) проверен на PTY:
  OK(0)/extra(3) - значение, Cancel(1)/Esc - пусто.
- ИСПРАВЛЕНО: --menu - Enter на кнопке возвращает подсвеченный тег
  (раньше пустой, и оболочка молча подставляла default).
- ДОБАВЛЕНЫ тесты: Test_UI_Password_OkButtonKeepsValue,
  Test_UI_Inputbox_OkButtonKeepsValue,
  Test_UI_Inputbox_ExtraButtonKeepsValue,
  Test_UI_Menu_OkButtonKeepsSelection,
  Test_UI_Checklist_OkButtonKeepsSelection (контракт списка),
  Test_UI_Password_CancelButtonReturnsEmpty (негатив),
  Test_PTY_Password_OkButtonKeepsValue (реальный Run() в PTY:
  ввод -> Tab -> Enter; до фикса результат не печатался).
- doc/man/cdialog.1: уточнено, что Enter на OK/extra возвращает
  текущее значение поля/подсвеченный пункт.


## 2026.11.02 (Пн)

- СИНХРОНИЗАЦИЯ: из эталонной копии cdialog перенесены правки Ctrl+C.
  cdialog.go, doc.go, ui.go, ui_test.go, pty_linux_test.go и Makefile
  совпадают с эталоном; различаются только путь импорта в README
  (генерируется) и история в AGENT-LOG.md.
- ДОБАВЛЕНО: Ctrl+C в любом TUI-виджете возвращает 130 (CodeInterrupt,
  128 + SIGINT) и означает "прервать весь сценарий". Esc по-прежнему
  возвращает 255 и отменяет только текущий виджет. Обработка добавлена
  в --menu, --inputbox/--password, --checklist/--radiolist,
  --yesno/--msgbox и --gauge; helpText, doc.go и man cdialog(1)
  обновлены (в man добавлен раздел УПРАВЛЕНИЕ).
- ДОБАВЛЕНО: tests/cdialog-demo.sh останавливается на коде 130 (и по
  SIGINT вне TUI), а не переходит к следующему шагу; в итоговой
  справке указан код 130.
- ИСПРАВЛЕНО (гонка): readGauge получает stdin явным *os.File, а не
  читает глобальный os.Stdin из горутины (гонка с подменой os.Stdin
  в тестах, обнаружена Test_UI_Gauge_CtrlC под -race).
- ДОБАВЛЕНЫ тесты: Test_UI_CtrlC (все циклы виджетов),
  Test_UI_Gauge_CtrlC, Test_PTY_CtrlC (реальный 0x03 в PTY).


## 2026.11.01 (ВС)

- СИНХРОНИЗАЦИЯ: пакет приведён к общей версии с эталонной копией.
  cdialog.go, ui.go, ui_test.go, pty_linux_test.go и Makefile пакета
  идентичны; различаются только путь импорта в README (генерируется)
  и история в AGENT-LOG.md.
- ИСПРАВЛЕНО: результат печатается до Fini(), пока терминал в
  raw-режиме. После Fini() ядро с ONLCR превращало "\n" в "\r\n", и
  Bash в "$(cdialog ...)" получал лишний CR.
- ИСПРАВЛЕНО: в --menu/--checklist/--radiolist и --inputbox
  Tab/Backtab обходят список/поле и кнопки по кругу (раньше из
  кнопок нельзя было вернуться к списку или вводу). Тесты
  Test_UI_Menu_TabCycle, Test_UI_Checklist_TabCycle,
  Test_UI_InputTabCycle.
- ИСПРАВЛЕНО: Version снова var и задаётся через -ldflags. В Makefile
  добавлены CDIALOG_LDFLAGS и цель "cdialog" (раньше "make cdialog"
  не собирал bin/cdialog, а const Version молча игнорировал -X).
- ИСПРАВЛЕНО (тесты, -race): runPTYCapture читал buf.String() без
  ожидания io.Copy - гонка, Test_PTY_MenuHeight падал под -race.
  Reader синхронизирован через readerDone (ожидание с таймаутом).
- ИСПРАВЛЕНО (оформление): маркер EOF в pty_linux_test.go перенесён
  в конец файла.
- Удалены неиспользуемые newUI()/size()/close() (Fini вызывает Run).


## 2026.10.29 (ЧТ)

- ИСПРАВЛЕНО (баг 0070): --menu игнорировал menu-height.
  Число видимых пунктов ограничивается MenuHeight, при скрытых пунктах
  рисуются ASCII-индикаторы прокрутки "^"/"v" (Unicode-стрелки не
  отображаются при LANG=C). Патч синхронно внесён в параллельную копию.
- ДОБАВЛЕН тест Test_PTY_MenuHeight (10 пунктов, menu-height=3,
  проверка индикатора).
- Инсталлятор (packaging/installer/lib/ui-dialog.sh): размеры окон
  считаются через tui_text_width/tui_text_height/tui_menu_height/
  tui_menu_list_height вместо 0/0/0.


## 2026.10.20 [ВТ] (модель deepseek-v4.1-flash, opencode)

- ИСПРАВЛЕНО (0040/F4, ineffassign): bodyH/maxTop объявляются без
  начальных значений (всегда перезаписываются в цикле).


## 2026.10.20 [ВТ] (модель deepseek-v4.1-flash, opencode)

- ДОБАВЛЕНО/ИСПРАВЛЕНО: прокрутка текста в --msgbox
  (Up/Down/PgUp/PgDn/Home/End, top/bodyH/maxTop); реализована опция
  --clear (очистка экрана после диалога, важно для финального отчёта
  инсталлятора). Тест Test_UI_Msg_Scroll. Синхронизировано с параллельной копией.


## 2026.10.19 [ПН] (модель deepseek-v4.1-flash, opencode)

- ДОБАВЛЕНО (план 0036, P7; 0027 INS-31/OQ9): extra-кнопка
  --extra-button/--extra-label (по умолчанию "Back", код возврата 3;
  порядок кнопок Back, Cancel, Next - коды 3/1/0) во всех виджетах.
  Стрелки Left/Right перебирают все кнопки по порядку: средняя Cancel
  достижима и стрелками, а не только Tab (регресс Test_UI_ArrowButtons).
  Результат печатается при коде 0 и 3 (как в dialog(1)); при Cancel/Esc -
  не печатается. Тест result_test.go.
- ИСПРАВЛЕНО (раскладка, артефакты): кнопки центрируются и обрезаются
  по рамке окна, а не по экрану; явно заданный размер - нижняя граница
  (окно не меньше содержимого); текст подсказки переносится/обрезается
  по ширине и не наезжает на поле ввода; длинные слова переносятся;
  учитывается ширина рун (uniseg). Регресс: layout_test.go
  (Test_Layout_FrameIntact, Test_Layout_ExplicitSizeIsLowerBound),
  ui_test.go (Test_UI_ExtraButton).
- ДОБАВЛЕНО: tests/cdialog-demo.sh - интерактивная демонстрация всех
  виджетов и опций cdialog (для ручной проверки TUI).

## 2026.10.19 [ПН] (модель deepseek-v4.1-flash, opencode)

- ИСПРАВЛЕНО (план 0036, п.2.8; doc/CODING-STANDARD.md §1): рантайм-
  сообщения cdialog переведены на английский - справка `--help`
  (helpText), сообщение об отсутствии TUI при TERM=dumb. Русскими
  остаются только комментарии/go-doc/man/ChangeLog. Добавлен
  регресс-тест messages_test.go (Test_Messages_English): кириллица в
  справке и ошибках разбора запрещена.

## 2026.10.19 [ПН] (модель deepseek-v4.1-flash, opencode)

- ДОБАВЛЕНО (план 0036, P3): расширенные виджеты --checklist,
  --radiolist, --password (скрытие ввода, --insecure), --infobox,
  --gauge (обновление процентов из stdin через PostEvent), а также
  --backtitle, --separate-output; разбор статусов on/off и
  ограничение шкалы 0..100. Тесты разбора и simulation-тесты виджетов.
- ИСПРАВЛЕНО (тесты): simulation-стенд инициализирует экран до запуска
  инъектора событий (runOn) - устранена гонка при go test -race.
- ДОБАВЛЕНО (P5): тест TERM=dumb -> код 255; pty-тесты реального
  терминала (xterm/screen/linux, LANG=C; Enter/Esc/inputbox) через
  дочерний процесс и creack/pty; race-clean. man cdialog(1) и лицензии
  сторонних компонентов (doc/licenses) - P4.

## 2026.10.19 [ПН] (модель deepseek-v4.1-flash, opencode)

- ДОБАВЛЕНО (план 0036, P1): пакет cdialog - переносимая замена dialog.
  Виджеты --menu/--inputbox/--yesno/--msgbox на tcell (ASCII-рамка),
  разбор dialog-совместимого CLI (args.go), коды возврата 0/1/255,
  вывод результата при --stdout (иначе stderr), TERM=dumb -> 255.
  runWith(screen) для тестов. Тесты: args_test.go, ui_test.go
  (tcell.SimulationScreen). Статический бинарник (CGO off) ~2.95 МБ.

------------------------------------------------------------------------------
ИСТОРИЯ КОМАНДЫ: основная рабочая копия
------------------------------------------------------------------------------


## 2026.10.19 (ВС)

- ДОБАВЛЕНО: точка входа cmd/cdialog (Clear Dialog) - статический TUI
  без внешних зависимостей; разбор argv и вызов cdialog.Run.
  Сборка: make cdialog -> bin/cdialog; цель входит в make all.

------------------------------------------------------------------------------
ИСТОРИЯ КОМАНДЫ: параллельная рабочая копия
------------------------------------------------------------------------------


## 2026.12.01 [Вт] (модель AI-ассистент, pi) <AI/pi>

- ДОКУМЕНТИРОВАНО (TD-062/TD-063): гигиена маркеров Go-файлов - маркер
  `// EOF:` добавлен (92 файла) или приведён к концу файла с верным
  именем (34 файла). Код и поведение не менялись. Файлы: doc.go.


## 2026.10.19 [ПН] (модель deepseek-v4.1-flash, opencode)

- ИСПРАВЛЕНО (план 0036, п.2.8; doc/CODING-STANDARD.md §1): сообщение
  об отсутствии виджета в cmd/cdialog переведено на английский.

## 2026.10.19 [ПН] (модель deepseek-v4.1-flash, opencode)

- ДОБАВЛЕНО (план 0036): точка входа cmd/cdialog (Clear Dialog) -
  статический TUI без внешних зависимостей; разбор argv и вызов
  cdialog.Run. Сборка: make cdialog (bin/cdialog), а также в
  packaging/build-installer.sh (в поставку SFX).

## 2026-12-19 [Пт] (модель AI-ассистент, pi) <AI/pi>

 * ВНЕДРЕНЫ результаты research 0018 (ai-rnd): safety/security,
   Go-профиль, class-sweep/валидация, RG-01/RG-02, контрольный проход
   классификации; обновлены `doc/SPEC/SPEC-F-security.md`,
`checklists/secure-development.md`, `templates/bug.md;
   добавлены скилы `.agents/skills/safe-go/SKILL.md` и
   `.agents/skills/security-audit/SKILL.md`. Код и контракты не менялись.
 * ПРОВЕРЕНО: гейты проекта (docs/links/secdev/process-check) — см. STATE.

## 2026-12-19 [Пт] (модель AI-ассистент, pi) <AI/pi>

 * ВОЛНА 1 плана 0009: в `scripts/safe-go-scan.py` добавлен детектор
   безопасного Go (10 правил research 0018), цель `make safe-go-scan`
   включена в `process-check`; храповик ошибок —
   `doc/ai/quality/SAFE-GO-BASELINE.tsv` (текущие значения зафиксированы,
   рост запрещён). Код и контракты не менялись.
 * ПРОВЕРЕНО: `make safe-go-scan` и гейты проекта.

## 2026-12-19 [Пт] (модель AI-ассистент, pi) <AI/pi>

 * ЗАКРЫТЫ ОСТАТКИ research 0018: `SAFE-GO-BASELINE.tsv` — 0 ошибок
   (снимок снижен до нуля); `make safe-go-scan` — PASS. Детекторы
   D-001/D-006/D-014/D-020/D-022 уточнены (warn/контекст/исключения
   с причиной); @latest запинены; D-011/D-018 добавлены.
