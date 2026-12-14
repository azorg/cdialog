# cdialog — МАТРИЦА ПАРИТЕТА dialog(1)

| Поле | Значение |
|---|---|
| doc/ai/PARITY-MATRIX.txt | Дата: 2026.12.12 |

Статус: действует

| Виджет | Аргументы | Реализовано | Тест | Отличия/заметки |
|---|---|---|---|---|
| --menu | text h w mh tag desc... | да | UI/PTY/matrix | - |
| --checklist | ... tag item on/off | да | UI/PTY/matrix | separate-output |
| --radiolist | ... | да | UI/PTY/matrix | один выбор |
| --inputbox | text h w [init] | да | UI/PTY/matrix | - |
| --passwordbox | text h w [init] | да | UI/PTY | insecure |
| --yesno | text h w | да | UI/PTY/matrix | defaultno |
| --msgbox | text h w | да | UI/PTY/matrix | прокрутка |
| --infobox | text h w | да | UI/PTY | без ожидания |
| --gauge | text h w [pct] | да | UI/PTY | stdin/канал |
| --form | text h w fh label y x item y x flen ilen... | да | UI/matrix | - |
| --mixedform | ... + itype | да | UI/parse | - |
| --passwordform | ... | да | UI/matrix | - |
| --textbox | file h w | да | UI/matrix | - |
| --tailbox/--tailboxbg | file h w | да | UI | follow; bg - сразу; визуал не сверялся |
| --programbox/--progressbox | text h w | да | UI | stdin |
| --pause | text h w sec | да | UI/matrix | - |
| --buildlist | text h w lh tag item status... | да | UI/matrix | on/off; фокус слева; Tab→список выбранных, Enter там = 1 |
| --inputmenu | text h w mh tag item... | да | UI | базово |
| --treeview | ... depth | да | UI/matrix | с глубиной; матрица |
| --rangebox | text h w min max def | да | UI/matrix | базово |
| --timebox | text h w hh mm ss | да | UI/matrix | базово |
| --calendar | text h w day month year | да | UI/matrix | базово |
| --fselect | path h w | да | UI/matrix | без браузера; матрица |
| --dselect | dir h w | да | UI/matrix | без браузера |
| --editbox | file h w | да | UI/matrix | базовый редактор; матрица |
| --mixedgauge | text h w pct tag item... | да | UI | базово |
| --prgbox | text cmd h w | да | UI/matrix | shell |

Легенда: да - реализовано и покрыто; нет - запланировано. 0.1.0 - функциональный паритет (все виджеты); нюансы/полировка - debt/TODO.
