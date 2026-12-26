//go:build windows

// SPDX-License-Identifier: GPL-3.0-or-later

// GoIDE Studio - hafif, tek dosyalik, bagimliliksiz Go IDE (Win32 API).
//
// Derleme:  go build -ldflags="-H=windowsgui -s -w" -o GoIDE.exe main.go
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"
	"unsafe"
)

const appName = "GoIDE Studio"

// ---------------------------------------------------------------------------
// Win32 sabitleri
// ---------------------------------------------------------------------------

const (
	wsOverlappedWin = 0x00CF0000
	wsCaption       = 0x00C00000
	wsThickFrame    = 0x00040000
	wsClipChildren  = 0x02000000
	wsVisible       = 0x10000000
	wsChild         = 0x40000000
	wsVScroll       = 0x00200000
	wsHScroll       = 0x00100000
	wsTabStop       = 0x00010000
	wsExAcceptFiles = 0x00000010

	bsOwnerDraw       = 0x000B
	cbsDropDownList   = 0x0003
	cbsHasStrings     = 0x0200
	lbsNotify         = 0x0001
	lbsNoIntegralH    = 0x0100
	ssOwnerDraw       = 0x000D
	ssCenterImage     = 0x0200
	esMultiLine       = 0x0004
	esAutoVScroll     = 0x0040
	esAutoHScroll     = 0x0080
	esNoHideSel       = 0x0100
	esReadOnly        = 0x0800
	esWantReturn      = 0x1000
	esDisableNoScroll = 0x2000

	wmDestroy        = 0x0002
	wmSize           = 0x0005
	wmSetRedraw      = 0x000B
	wmSetText        = 0x000C
	wmGetText        = 0x000D
	wmGetTextLength  = 0x000E
	wmClose          = 0x0010
	wmActivateApp    = 0x001C
	wmSetCursor      = 0x0020
	wmGetMinMaxInfo  = 0x0024
	wmDrawItem       = 0x002B
	wmSetFont        = 0x0030
	wmKeyDown        = 0x0100
	wmChar           = 0x0102
	wmSysKeyDown     = 0x0104
	wmCommand        = 0x0111
	wmTimer          = 0x0113
	wmCtlColorEdit   = 0x0133
	wmCtlColorListBx = 0x0134
	wmCtlColorStatic = 0x0138
	wmMouseMove      = 0x0200
	wmLButtonDown    = 0x0201
	wmLButtonUp      = 0x0202
	wmLButtonDblClk  = 0x0203
	wmRButtonUp      = 0x0205
	wmMButtonUp      = 0x0208
	wmMouseWheel     = 0x020A
	wmDropFiles      = 0x0233
	wmCut            = 0x0300
	wmCopy           = 0x0301
	wmUser           = 0x0400
	wmAppCall        = 0x8001

	cbAddString    = 0x0143
	cbGetCurSel    = 0x0147
	cbSetCurSel    = 0x014E
	cbResetContent = 0x014B
	lbAddString    = 0x0180
	lbResetContent = 0x0184
	lbGetCurSel    = 0x0188
	lbnDblClk      = 2
	cbnSelChange   = 1
	cbnCloseUp     = 8
	enChange       = 0x0300

	emGetSel              = 0x00B0
	emSetSel              = 0x00B1
	emScrollCaret         = 0x00B7
	emGetLineCount        = 0x00BA
	emLineIndex           = 0x00BB
	emReplaceSel          = 0x00C2
	emGetLine             = 0x00C4
	emLimitText           = 0x00C5
	emLineFromChar        = 0x00C9
	emGetFirstVisibleLine = 0x00CE
	emSetMargins          = 0x00D3
	emPosFromChar         = 0x00D6
	emExGetSel            = wmUser + 52
	emExLimitText         = wmUser + 53
	emExLineFromChar      = wmUser + 54
	emExSetSel            = wmUser + 55
	emHideSelection       = wmUser + 63
	emPasteSpecial        = wmUser + 64
	emSetBkgndColor       = wmUser + 67
	emSetCharFormat       = wmUser + 68
	emSetEventMask        = wmUser + 69
	emSetParaFormat       = wmUser + 71
	emSetTargetDevice     = wmUser + 72
	emSetUndoLimit        = wmUser + 82
	emGetTextEx           = wmUser + 94
	emGetTextLengthEx     = wmUser + 95
	emSetLangOptions      = wmUser + 120
	emGetLangOptions      = wmUser + 121
	emGetScrollPos        = wmUser + 221
	emSetScrollPos        = wmUser + 222

	enmChange    = 0x00000001
	scfSelection = 0x0001
	scfAll       = 0x0004
	cfmColor     = 0x40000000
	cfmFace      = 0x20000000
	cfmSize      = 0x80000000
	cfmBold      = 0x00000001
	pfmTabStops  = 0x00000010

	dtLeft        = 0x0000
	dtCenter      = 0x0001
	dtRight       = 0x0002
	dtVCenter     = 0x0004
	dtSingleLine  = 0x0020
	dtNoPrefix    = 0x0800
	dtEndEllipsis = 0x8000

	vkTab     = 0x09
	vkReturn  = 0x0D
	vkShift   = 0x10
	vkControl = 0x11
	vkMenu    = 0x12
	vkEscape  = 0x1B
	vkSpace   = 0x20
	vkPrior   = 0x21
	vkNext    = 0x22
	vkUp      = 0x26
	vkDown    = 0x28
	vkInsert  = 0x2D
	vkAdd     = 0x6B
	vkSubtr   = 0x6D
	vkF1      = 0x70
	vkF3      = 0x72
	vkF4      = 0x73
	vkF5      = 0x74
	vkF11     = 0x7A
	vkOemPlus = 0xBB
	vkOemMin  = 0xBD
	vkOem2    = 0xBF

	mbOK          = 0x00
	mbYesNoCancel = 0x03
	mbYesNo       = 0x04
	mbIconError   = 0x10
	mbIconQuest   = 0x20
	mbIconWarn    = 0x30
	idCancel      = 2
	idYes         = 6

	mfString    = 0x000
	mfGrayed    = 0x001
	mfChecked   = 0x008
	mfPopup     = 0x010
	mfSeparator = 0x800
	tpmReturn   = 0x100

	ofnOverwritePrompt = 0x00000002
	ofnNoChangeDir     = 0x00000008
	ofnPathMustExist   = 0x00000800
	ofnFileMustExist   = 0x00001000

	createNoWindow = 0x08000000
	idcArrow       = 32512
	idcSizeNS      = 32645
	cfUnicodeText  = 13
)

// Kontrol ve komut kimlikleri
const (
	idCode = 100 + iota
	idOut
	idGutter
	idTabs
	idFiles
	idStatus
	idOutHeader
	idLang
	idTarget
	idName
	idArgs
	idInput
	idLblArgs
	idLblInput
	idFind
	idReplace
	idGoto
	idLblFind
	idLblReplace
	idLblGoto
)

const (
	cmdNew = 1000 + iota
	cmdOpen
	cmdOpenFolder
	cmdSave
	cmdSaveAs
	cmdSaveAll
	cmdCloseTab
	cmdExplorer
	cmdSaveLog
	cmdUndo
	cmdRedo
	cmdCut
	cmdCopy
	cmdPaste
	cmdSelectAll
	cmdComment
	cmdDuplicate
	cmdDeleteLine
	cmdMoveUp
	cmdMoveDown
	cmdFind
	cmdReplaceBar
	cmdGotoLine
	cmdSymbols
	cmdComplete
	cmdRun
	cmdStop
	cmdBuild
	cmdFmt
	cmdVet
	cmdTest
	cmdBench
	cmdCover
	cmdTidy
	cmdModInit
	cmdDoc
	cmdNextError
	cmdClear
	cmdTheme
	cmdSidebar
	cmdFullscreen
	cmdZoomIn
	cmdZoomOut
	cmdFormatOnSave
	cmdMenu
	cmdFindNext
	cmdFindPrev
	cmdReplaceOne
	cmdReplaceAll
	cmdGotoGo
	cmdBarClose
)

// ---------------------------------------------------------------------------
// Dil tablosu: EN, RU, TR, TK
// ---------------------------------------------------------------------------

var texts = map[string][4]string{
	"new":        {"New", "Нов", "Yeni", "Täze"},
	"open":       {"Open", "Откр", "Aç", "Aç"},
	"save":       {"Save", "Сохр", "Kaydet", "Ýatda"},
	"run":        {"▶ Run", "▶ Пуск", "▶ Çalıştır", "▶ Işlet"},
	"stop":       {"■ Stop", "■ Стоп", "■ Dur", "■ Dur"},
	"build":      {"Build", "Сборка", "Derle", "Ýygna"},
	"test":       {"Test", "Тест", "Test", "Synag"},
	"next":       {"Next", "Далее", "Sonraki", "Indiki"},
	"prev":       {"Prev", "Назад", "Önceki", "Öňki"},
	"replace":    {"Replace", "Замен.", "Değiştir", "Çalyş"},
	"all":        {"All", "Все", "Tümü", "Hemmesi"},
	"go":         {"Go", "Идти", "Git", "Git"},
	"lblFind":    {"Find:", "Поиск:", "Bul:", "Tap:"},
	"lblRepl":    {"With:", "Замена:", "Yeni:", "Täzesi:"},
	"lblLine":    {"Line:", "Стр:", "Satır:", "Setir:"},
	"lblArgs":    {"Args:", "Арг:", "Argüman:", "Argument:"},
	"lblInput":   {"Input:", "Ввод:", "Girdi:", "Giriş:"},
	"output":     {"OUTPUT  (double-click an error to jump)", "ВЫВОД  (двойной клик по ошибке)", "ÇIKTI  (hataya çift tıkla)", "NETIJE  (ýalňyşa iki gezek bas)"},
	"ready":      {"Ready", "Готово", "Hazır", "Taýýar"},
	"running":    {"Running...", "Выполняется...", "Çalışıyor...", "Işleýär..."},
	"building":   {"Building...", "Сборка...", "Derleniyor...", "Ýygnalýar..."},
	"done":       {"Done", "Готово", "Tamamlandı", "Tamamlandy"},
	"failed":     {"Failed", "Ошибка", "Hata", "Ýalňyşlyk"},
	"stopped":    {"Stopped", "Остановлено", "Durduruldu", "Duruzuldy"},
	"timeout":    {"Timeout", "Тайм-аут", "Zaman aşımı", "Wagt gutardy"},
	"busy":       {"A task is already running (use Stop)", "Задача уже выполняется (Стоп)", "Bir işlem zaten çalışıyor (Dur)", "Amal eýýäm işleýär (Dur)"},
	"saved":      {"Saved", "Сохранено", "Kaydedildi", "Ýatda saklandy"},
	"opened":     {"Opened", "Открыто", "Açıldı", "Açyldy"},
	"formatted":  {"Formatted", "Отформатировано", "Biçimlendirildi", "Formatlandy"},
	"cleared":    {"Console cleared", "Консоль очищена", "Konsol temizlendi", "Konsol arassalandy"},
	"notFound":   {"Not found: ", "Не найдено: ", "Bulunamadı: ", "Tapylmady: "},
	"matches":    {"matches", "совпад.", "eşleşme", "gabat gelme"},
	"replaced":   {"replaced", "заменено", "değiştirildi", "çalşyldy"},
	"badLine":    {"Invalid line", "Неверная строка", "Geçersiz satır", "Nädogry setir"},
	"unsaved":    {"Save changes to %s?", "Сохранить изменения в %s?", "%s dosyasındaki değişiklikler kaydedilsin mi?", "%s üýtgeşmeleri ýatda saklansynmy?"},
	"reload":     {"%s changed on disk. Reload? (your unsaved edits will be lost)", "%s изменён на диске. Перезагрузить? (несохранённое пропадёт)", "%s diskte değişti. Yeniden yüklensin mi? (kaydedilmemiş değişiklikler silinir)", "%s diskde üýtgedi. Täzeden ýüklensinmi? (saklanmadyk üýtgeşmeler ýiter)"},
	"noGo":       {"Go was not found in PATH. Install it from https://go.dev/dl/ and restart.", "Go не найден в PATH. Установите с https://go.dev/dl/ и перезапустите.", "PATH içinde Go bulunamadı. https://go.dev/dl/ adresinden kurup yeniden başlatın.", "PATH-da Go tapylmady. https://go.dev/dl/ salgysyndan gurnap, täzeden açyň."},
	"notText":    {"Not a text file or larger than 4 MB", "Не текстовый файл или больше 4 МБ", "Metin dosyası değil veya 4 MB'den büyük", "Tekst faýly däl ýa-da 4 MB-dan uly"},
	"notMain":    {"This is not a runnable 'package main' file. Use Test.", "Это не запускаемый 'package main'. Используйте Тест.", "Bu çalıştırılabilir bir 'package main' dosyası değil. Test kullanın.", "Bu işledilýän 'package main' faýly däl. Synag ulanyň."},
	"needMod":    {"Save the file and create go.mod first (menu: go mod init)", "Сохраните файл и создайте go.mod (меню: go mod init)", "Önce dosyayı kaydedip go.mod oluşturun (menü: go mod init)", "Ilki faýly saklap, go.mod dörediň (menýu: go mod init)"},
	"badOut":     {"Output name must not be a .go or go.mod file", "Имя вывода не может быть .go или go.mod", "Çıktı adı .go veya go.mod olamaz", "Çykyş ady .go ýa-da go.mod bolup bilmez"},
	"noSymbols":  {"No symbols", "Нет символов", "Sembol yok", "Simwol ýok"},
	"noError":    {"No errors", "Нет ошибок", "Hata yok", "Ýalňyşlyk ýok"},
	"created":    {"Created: ", "Создано: ", "Oluşturuldu: ", "Döredildi: "},
	"mFile":      {"File", "Файл", "Dosya", "Faýl"},
	"mEdit":      {"Edit", "Правка", "Düzen", "Üýtget"},
	"mGo":        {"Go tools", "Инструменты Go", "Go araçları", "Go gurallary"},
	"mView":      {"View", "Вид", "Görünüm", "Görnüş"},
	"openFolder": {"Open folder...", "Открыть папку...", "Klasör aç (bir dosya seç)...", "Bukja aç (faýl saýla)..."},
	"saveAs":     {"Save as...", "Сохранить как...", "Farklı kaydet...", "Başga at bilen sakla..."},
	"saveAll":    {"Save all", "Сохранить всё", "Tümünü kaydet", "Hemmesini sakla"},
	"closeTab":   {"Close tab", "Закрыть вкладку", "Sekmeyi kapat", "Tagtajygy ýap"},
	"explorer":   {"Show in Explorer", "Показать в Проводнике", "Gezginde göster", "Explorer-de görkez"},
	"saveLog":    {"Save output log...", "Сохранить лог...", "Çıktıyı kaydet...", "Netijäni sakla..."},
	"undo":       {"Undo", "Отменить", "Geri al", "Yza al"},
	"redo":       {"Redo", "Повторить", "Yinele", "Gaýtala"},
	"cut":        {"Cut", "Вырезать", "Kes", "Kes"},
	"copy":       {"Copy", "Копировать", "Kopyala", "Göçür"},
	"paste":      {"Paste", "Вставить", "Yapıştır", "Goý"},
	"selectAll":  {"Select all", "Выделить всё", "Tümünü seç", "Hemmesini saýla"},
	"comment":    {"Toggle comment", "Комментарий", "Yorum aç/kapat", "Teswir aç/ýap"},
	"duplicate":  {"Duplicate line", "Дублировать строку", "Satırı çoğalt", "Setiri köpelt"},
	"delLine":    {"Delete line", "Удалить строку", "Satırı sil", "Setiri poz"},
	"moveUp":     {"Move line up", "Строку вверх", "Satırı yukarı taşı", "Setiri ýokary"},
	"moveDown":   {"Move line down", "Строку вниз", "Satırı aşağı taşı", "Setiri aşak"},
	"find":       {"Find / Replace", "Найти / Заменить", "Bul / Değiştir", "Tap / Çalyş"},
	"gotoLine":   {"Go to line", "Перейти к строке", "Satıra git", "Setire git"},
	"symbols":    {"Go to symbol", "Перейти к символу", "Sembole git", "Simwola git"},
	"complete":   {"Complete word", "Дополнить слово", "Kelime tamamla", "Sözi doldur"},
	"fmt":        {"Format (gofmt)", "Форматировать (gofmt)", "Biçimlendir (gofmt)", "Formatla (gofmt)"},
	"vet":        {"Vet", "Vet", "Vet", "Vet"},
	"testAll":    {"Test all", "Все тесты", "Tüm testler", "Ähli synaglar"},
	"bench":      {"Benchmark", "Бенчмарк", "Benchmark", "Benchmark"},
	"cover":      {"Test coverage", "Покрытие тестами", "Test kapsamı", "Synag gurşawy"},
	"tidy":       {"go mod tidy", "go mod tidy", "go mod tidy", "go mod tidy"},
	"modInit":    {"go mod init", "go mod init", "go mod init", "go mod init"},
	"doc":        {"Documentation (go doc)", "Документация (go doc)", "Belge (go doc)", "Resminama (go doc)"},
	"nextErr":    {"Next error", "Следующая ошибка", "Sonraki hata", "Indiki ýalňyşlyk"},
	"clear":      {"Clear output", "Очистить вывод", "Çıktıyı temizle", "Netijäni arassala"},
	"theme":      {"Dark / Light theme", "Тёмная / светлая тема", "Koyu / açık tema", "Garaňky / ýagty tema"},
	"sidebar":    {"File panel", "Панель файлов", "Dosya paneli", "Faýl paneli"},
	"fullscreen": {"Fullscreen", "Полный экран", "Tam ekran", "Doly ekran"},
	"zoomIn":     {"Zoom in", "Увеличить", "Yakınlaştır", "Ulalt"},
	"zoomOut":    {"Zoom out", "Уменьшить", "Uzaklaştır", "Kiçelt"},
	"fmtOnSave":  {"Format on save", "Форматировать при сохранении", "Kaydederken biçimlendir", "Saklanda formatla"},
}

func tr(key string) string {
	v, ok := texts[key]
	if !ok {
		return key
	}
	return v[app.lang]
}

// ---------------------------------------------------------------------------
// Tema (renkler COLORREF: 0xBBGGRR)
// ---------------------------------------------------------------------------

type palette struct {
	bar, header, edit, gutter, out, status, split, sel uintptr
	text, muted, gutterText, outText, errText          uintptr
	btn, btnDown, run, stop, build, fmtBtn, vet, dis   uintptr
	disText                                            uintptr
	kw, typ, str, num, comment, fn                     uint32
}

var darkPal = palette{
	bar: 0x262525, header: 0x222020, edit: 0x1E1E1E, gutter: 0x1D1B1B, out: 0x161414, status: 0xCC7A00, split: 0x423E3E, sel: 0x3A3332,
	text: 0xD4D4D4, muted: 0x969696, gutterText: 0x81766E, outText: 0xC8D8C8, errText: 0x6B6BF4,
	btn: 0x3C3C3C, btnDown: 0x505050, run: 0x2E8A38, stop: 0x3333C4, build: 0x9A5A6E, fmtBtn: 0x8C5E22, vet: 0x73731C, dis: 0x2D2D2D, disText: 0x666666,
	kw: 0xD69C56, typ: 0xB0C94E, str: 0x7891CE, num: 0xA8CEB5, comment: 0x55996A, fn: 0xAADCDC,
}

var lightPal = palette{
	bar: 0xE7E7E7, header: 0xDDDDDD, edit: 0xFFFFFF, gutter: 0xF5F5F5, out: 0xFAFAFA, status: 0xB86200, split: 0xC8C8C8, sel: 0xE8E0D8,
	text: 0x1E1E1E, muted: 0x555555, gutterText: 0x7A7A7A, outText: 0x205E1B, errText: 0x1C1CC6,
	btn: 0xD0D0D0, btnDown: 0xBDBDBD, run: 0x327D2E, stop: 0x2828C6, build: 0x603F9B, fmtBtn: 0x8C5E22, vet: 0x20737A, dis: 0xE2E2E2, disText: 0x999999,
	kw: 0xFF0000, typ: 0x997F26, str: 0x1515A3, num: 0x588609, comment: 0x008000, fn: 0x265E79,
}

// ---------------------------------------------------------------------------
// Win32 yapilari ve fonksiyonlari
// ---------------------------------------------------------------------------

type point struct{ X, Y int32 }
type rect struct{ Left, Top, Right, Bottom int32 }
type charRange struct{ Min, Max int32 }

type minMaxInfo struct {
	Reserved, MaxSize, MaxPosition, MinTrackSize, MaxTrackSize point
}

type winMsg struct {
	HWND    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
}

type drawItemStruct struct {
	CtlType, CtlID, ItemID, ItemAction, ItemState uint32
	HwndItem, HDC                                 uintptr
	RcItem                                        rect
	ItemData                                      uintptr
}

type wndClassExW struct {
	CbSize, Style                            uint32
	LpfnWndProc                              uintptr
	CbClsExtra, CbWndExtra                   int32
	HInstance, HIcon, HCursor, HbrBackground uintptr
	LpszMenuName, LpszClassName              *uint16
	HIconSm                                  uintptr
}

type openFileNameW struct {
	LStructSize       uint32
	HwndOwner         uintptr
	HInstance         uintptr
	LpstrFilter       *uint16
	LpstrCustomFilter *uint16
	NMaxCustFilter    uint32
	NFilterIndex      uint32
	LpstrFile         *uint16
	NMaxFile          uint32
	LpstrFileTitle    *uint16
	NMaxFileTitle     uint32
	LpstrInitialDir   *uint16
	LpstrTitle        *uint16
	Flags             uint32
	NFileOffset       uint16
	NFileExtension    uint16
	LpstrDefExt       *uint16
	LCustData         uintptr
	LpfnHook          uintptr
	LpTemplateName    *uint16
	PvReserved        uintptr
	DwReserved        uint32
	FlagsEx           uint32
}

type charFormat struct {
	Size, Mask, Effects uint32
	Height, Offset      int32
	Color               uint32
	CharSet, Pitch      byte
	Face                [32]uint16
}

type paraFormat struct {
	Size, Mask                           uint32
	Numbering, Effects                   uint16
	StartIndent, RightIndent, LineOffset int32
	Alignment                            uint16
	TabCount                             int16
	Tabs                                 [32]int32
}

type getTextEx struct {
	Cb, Flags, CodePage     uint32
	DefaultChar, UsedDefChr uintptr
}

type getTextLengthEx struct{ Flags, CodePage uint32 }

type jobLimits struct {
	PerProcessUserTimeLimit, PerJobUserTimeLimit int64
	LimitFlags                                   uint32
	MinimumWorkingSetSize, MaximumWorkingSetSize uintptr
	ActiveProcessLimit                           uint32
	Affinity                                     uintptr
	PriorityClass, SchedulingClass               uint32
	IoInfo                                       [6]uint64
	ProcessMemoryLimit, JobMemoryLimit           uintptr
	PeakProcessMemoryUsed, PeakJobMemoryUsed     uintptr
}

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	comdlg32 = syscall.NewLazyDLL("comdlg32.dll")
	dwmapi   = syscall.NewLazyDLL("dwmapi.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")
	uxtheme  = syscall.NewLazyDLL("uxtheme.dll")

	pRegisterClassExW      = user32.NewProc("RegisterClassExW")
	pCreateWindowExW       = user32.NewProc("CreateWindowExW")
	pDefWindowProcW        = user32.NewProc("DefWindowProcW")
	pGetMessageW           = user32.NewProc("GetMessageW")
	pTranslateMessage      = user32.NewProc("TranslateMessage")
	pDispatchMessageW      = user32.NewProc("DispatchMessageW")
	pPostQuitMessage       = user32.NewProc("PostQuitMessage")
	pPostMessageW          = user32.NewProc("PostMessageW")
	pSendMessageW          = user32.NewProc("SendMessageW")
	pShowWindow            = user32.NewProc("ShowWindow")
	pMoveWindow            = user32.NewProc("MoveWindow")
	pLoadCursorW           = user32.NewProc("LoadCursorW")
	pLoadIconW             = user32.NewProc("LoadIconW")
	pSetCursor             = user32.NewProc("SetCursor")
	pMessageBoxW           = user32.NewProc("MessageBoxW")
	pEnableWindow          = user32.NewProc("EnableWindow")
	pSetWindowTextW        = user32.NewProc("SetWindowTextW")
	pGetKeyState           = user32.NewProc("GetKeyState")
	pSetTimer              = user32.NewProc("SetTimer")
	pKillTimer             = user32.NewProc("KillTimer")
	pDrawTextW             = user32.NewProc("DrawTextW")
	pFillRect              = user32.NewProc("FillRect")
	pInvalidateRect        = user32.NewProc("InvalidateRect")
	pRedrawWindow          = user32.NewProc("RedrawWindow")
	pGetWindowLongPtrW     = user32.NewProc("GetWindowLongPtrW")
	pSetWindowLongPtrW     = user32.NewProc("SetWindowLongPtrW")
	pGetWindowRect         = user32.NewProc("GetWindowRect")
	pGetClientRect         = user32.NewProc("GetClientRect")
	pSetWindowPos          = user32.NewProc("SetWindowPos")
	pGetSystemMetrics      = user32.NewProc("GetSystemMetrics")
	pSetCapture            = user32.NewProc("SetCapture")
	pReleaseCapture        = user32.NewProc("ReleaseCapture")
	pSetFocus              = user32.NewProc("SetFocus")
	pGetFocus              = user32.NewProc("GetFocus")
	pDestroyWindow         = user32.NewProc("DestroyWindow")
	pCreatePopupMenu       = user32.NewProc("CreatePopupMenu")
	pAppendMenuW           = user32.NewProc("AppendMenuW")
	pTrackPopupMenu        = user32.NewProc("TrackPopupMenu")
	pDestroyMenu           = user32.NewProc("DestroyMenu")
	pClientToScreen        = user32.NewProc("ClientToScreen")
	pGetCursorPos          = user32.NewProc("GetCursorPos")
	pSetProcessDPIAware    = user32.NewProc("SetProcessDPIAware")
	pGetDC                 = user32.NewProc("GetDC")
	pReleaseDC             = user32.NewProc("ReleaseDC")
	pCreateFontW           = gdi32.NewProc("CreateFontW")
	pCreateSolidBrush      = gdi32.NewProc("CreateSolidBrush")
	pCreatePen             = gdi32.NewProc("CreatePen")
	pSelectObject          = gdi32.NewProc("SelectObject")
	pDeleteObject          = gdi32.NewProc("DeleteObject")
	pRoundRect             = gdi32.NewProc("RoundRect")
	pSetTextColor          = gdi32.NewProc("SetTextColor")
	pSetBkColor            = gdi32.NewProc("SetBkColor")
	pSetBkMode             = gdi32.NewProc("SetBkMode")
	pGetDeviceCaps         = gdi32.NewProc("GetDeviceCaps")
	pCreateCompatibleDC    = gdi32.NewProc("CreateCompatibleDC")
	pCreateCompatibleBmp   = gdi32.NewProc("CreateCompatibleBitmap")
	pBitBlt                = gdi32.NewProc("BitBlt")
	pDeleteDC              = gdi32.NewProc("DeleteDC")
	pGetTextExtentPoint32W = gdi32.NewProc("GetTextExtentPoint32W")
	pGetModuleHandleW      = kernel32.NewProc("GetModuleHandleW")
	pCreateJobObjectW      = kernel32.NewProc("CreateJobObjectW")
	pSetInformationJob     = kernel32.NewProc("SetInformationJobObject")
	pAssignProcessToJob    = kernel32.NewProc("AssignProcessToJobObject")
	pTerminateJobObject    = kernel32.NewProc("TerminateJobObject")
	pGetOpenFileNameW      = comdlg32.NewProc("GetOpenFileNameW")
	pGetSaveFileNameW      = comdlg32.NewProc("GetSaveFileNameW")
	pDwmSetWindowAttribute = dwmapi.NewProc("DwmSetWindowAttribute")
	pDragQueryFileW        = shell32.NewProc("DragQueryFileW")
	pDragFinish            = shell32.NewProc("DragFinish")
	pDragAcceptFiles       = shell32.NewProc("DragAcceptFiles")
	pSetWindowTheme        = uxtheme.NewProc("SetWindowTheme")
)

// ---------------------------------------------------------------------------
// Uygulama durumu
// ---------------------------------------------------------------------------

// edit, geri alinabilir tek bir degisikliktir.
type edit struct {
	pos      int
	old, new []uint16
	at       time.Time
}

type document struct {
	path          string
	untitled      int
	text          []uint16 // satir sonu: '\r' (RichEdit ic duzeni)
	saved         []uint16
	undo, redo    []edit
	sel           charRange
	scroll        point
	crlf, bom     bool
	modTime       time.Time
	errLines      map[int]bool
	dirty, askedM bool
}

type errRef struct {
	file      string
	line, col int
}

type state struct {
	main, code, out, gutter, tabs, files, status, outHeader uintptr
	lang_, target, name, args, input, lblArgs, lblInput     uintptr
	find, repl, gotoE, lblFind, lblRepl, lblGoto            uintptr
	buttons                                                 map[int]uintptr

	docs       []*document
	cur        int
	untitledNo int
	tabRects   []rect
	tabClose   []rect

	lang       int
	isDark     bool
	pal        palette
	brushes    map[uintptr]uintptr
	fontUI     uintptr
	fontBold   uintptr
	fontCode   uintptr
	fontSize   int
	dpi        int
	fmtOnSave  bool
	sidebar    bool
	dir        string
	entries    []string
	quickBar   bool
	outRatio   float64
	dragging   bool
	splitY     int32
	fullscreen bool
	savedRect  rect
	savedStyle uintptr

	loading    bool // programatik degisiklik: undo kaydi tutma
	needHL     bool
	hlFirst    int
	gutterSig  string
	statusMsg  string
	lastStatus string

	errs   []errRef
	errIdx int

	busy    bool
	cancel  context.CancelFunc
	stdin   io.WriteCloser
	jobSeq  int
	mu      sync.Mutex
	pending []byte
	dropped bool
	calls   []func()
}

var app = &state{
	isDark: true, pal: darkPal, fontSize: 16, dpi: 96, fmtOnSave: true, sidebar: true,
	outRatio: 0.30, brushes: map[uintptr]uintptr{}, buttons: map[int]uintptr{}, errIdx: -1,
}

func doc() *document { return app.docs[app.cur] }

// ---------------------------------------------------------------------------
// Kucuk yardimcilar
// ---------------------------------------------------------------------------

func ptr[T any](p *T) uintptr { return uintptr(unsafe.Pointer(p)) }

// u16 metindeki NUL karakterlerini atar; aksi halde donusum tamamen basarisiz olur.
func u16(s string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(strings.ReplaceAll(s, "\x00", ""))
	return p
}

func send(h uintptr, m uint32, w, l uintptr) uintptr {
	r, _, _ := pSendMessageW.Call(h, uintptr(m), w, l)
	return r
}

func setText(h uintptr, s string) { send(h, wmSetText, 0, ptr(u16(s))) }

func getText(h uintptr) string {
	n := send(h, wmGetTextLength, 0, 0)
	if n == 0 {
		return ""
	}
	buf := make([]uint16, n+1)
	send(h, wmGetText, n+1, ptr(&buf[0]))
	return syscall.UTF16ToString(buf)
}

func s(v int) int32 { return int32(v * app.dpi / 96) }

func brush(color uintptr) uintptr {
	if b, ok := app.brushes[color]; ok {
		return b
	}
	b, _, _ := pCreateSolidBrush.Call(color)
	app.brushes[color] = b
	return b
}

func fill(hdc uintptr, r rect, color uintptr) { pFillRect.Call(hdc, ptr(&r), brush(color)) }

func drawText(hdc uintptr, text string, r rect, color uintptr, flags uintptr) {
	pSetBkMode.Call(hdc, 1)
	pSetTextColor.Call(hdc, color)
	pDrawTextW.Call(hdc, ptr(u16(text)), ^uintptr(0), ptr(&r), flags)
}

func makeFont(px, weight int, face string) uintptr {
	f, _, _ := pCreateFontW.Call(uintptr(int(-s(px))), 0, 0, 0, uintptr(weight), 0, 0, 0, 1, 0, 0, 5, 0, ptr(u16(face)))
	return f
}

func keyDown(vk uintptr) bool {
	r, _, _ := pGetKeyState.Call(vk)
	return r&0x8000 != 0
}

func messageBox(text string, flags uintptr) uintptr {
	r, _, _ := pMessageBoxW.Call(app.main, ptr(u16(text)), ptr(u16(appName)), flags)
	return r
}

func invalidate(h uintptr) { pInvalidateRect.Call(h, 0, 0) }

// post, fn'i arayuz (UI) is parcaciginda calistirir.
func post(fn func()) {
	app.mu.Lock()
	app.calls = append(app.calls, fn)
	app.mu.Unlock()
	pPostMessageW.Call(app.main, wmAppCall, 0, 0)
}

// ---------------------------------------------------------------------------
// Editor temelleri
// ---------------------------------------------------------------------------

func editorText() []uint16 {
	l := getTextLengthEx{Flags: 2 | 8, CodePage: 1200}
	n := int(send(app.code, emGetTextLengthEx, ptr(&l), 0))
	if n <= 0 {
		return []uint16{}
	}
	buf := make([]uint16, n+1)
	g := getTextEx{Cb: uint32((n + 1) * 2), CodePage: 1200}
	got := int(send(app.code, emGetTextEx, ptr(&g), ptr(&buf[0])))
	if got > n {
		got = n
	}
	return buf[:got]
}

func toU16(s string) []uint16 {
	s = strings.ReplaceAll(s, "\x00", "")
	s = strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\r", "\n")
	return utf16.Encode([]rune(strings.ReplaceAll(s, "\n", "\r")))
}

func fromU16(t []uint16) string {
	return strings.ReplaceAll(string(utf16.Decode(t)), "\r", "\n")
}

func getSel() charRange {
	var c charRange
	send(app.code, emExGetSel, 0, ptr(&c))
	return c
}

func setSel(a, b int) {
	c := charRange{int32(a), int32(b)}
	send(app.code, emExSetSel, 0, ptr(&c))
}

// replaceRange tum programatik duzenlemelerin gectigi yerdir (geri alinabilir).
func replaceRange(a, b int, text []uint16) {
	z := append(append([]uint16{}, text...), 0)
	setSel(a, b)
	send(app.code, emReplaceSel, 0, ptr(&z[0]))
}

func lineStart(t []uint16, pos int) int {
	pos = min(max(pos, 0), len(t))
	for pos > 0 && t[pos-1] != '\r' {
		pos--
	}
	return pos
}

func lineEnd(t []uint16, pos int) int {
	pos = min(max(pos, 0), len(t))
	for pos < len(t) && t[pos] != '\r' {
		pos++
	}
	return pos
}

func lineNumber(t []uint16, pos int) int {
	n := 1
	for i := 0; i < pos && i < len(t); i++ {
		if t[i] == '\r' {
			n++
		}
	}
	return n
}

func offsetOfLine(t []uint16, line int) int {
	n := 1
	for i := 0; i < len(t); i++ {
		if n >= line {
			return i
		}
		if t[i] == '\r' {
			n++
		}
	}
	return len(t)
}

// selectedLines secimi kapsayan tam satirlarin araligini dondurur.
func selectedLines() (t []uint16, a, b int, sel charRange) {
	t, sel = doc().text, getSel()
	a = lineStart(t, int(sel.Min))
	end := int(sel.Max)
	if end > int(sel.Min) && end > 0 && end <= len(t) && t[end-1] == '\r' {
		end--
	}
	b = lineEnd(t, end)
	return
}

func rewriteLines(f func([]string) []string) {
	t, a, b, sel := selectedLines()
	lines := f(strings.Split(string(utf16.Decode(t[a:b])), "\r"))
	nw := utf16.Encode([]rune(strings.Join(lines, "\r")))
	replaceRange(a, b, nw)
	if sel.Min == sel.Max {
		p := max(a, min(a+len(nw), int(sel.Min)+len(nw)-(b-a)))
		setSel(p, p)
	} else {
		setSel(a, a+len(nw))
	}
}

func toggleComment() {
	rewriteLines(func(lines []string) []string {
		all, indent := true, -1
		for _, l := range lines {
			rest := strings.TrimLeft(l, " \t")
			if rest == "" {
				continue
			}
			if n := len(l) - len(rest); indent < 0 || n < indent {
				indent = n
			}
			if !strings.HasPrefix(rest, "//") {
				all = false
			}
		}
		for i, l := range lines {
			rest := strings.TrimLeft(l, " \t")
			if rest == "" {
				continue
			}
			if all {
				rest = strings.TrimPrefix(strings.TrimPrefix(rest, "//"), " ")
				lines[i] = l[:len(l)-len(strings.TrimLeft(l, " \t"))] + rest
			} else {
				lines[i] = l[:indent] + "// " + l[indent:]
			}
		}
		return lines
	})
}

func indentSelection(out bool) {
	sel := getSel()
	t := doc().text
	multi := sel.Min != sel.Max && slices.Contains(t[sel.Min:min(int(sel.Max), len(t))], '\r')
	if !out && !multi {
		send(app.code, emReplaceSel, 0, ptr(u16("\t")))
		return
	}
	rewriteLines(func(lines []string) []string {
		for i, l := range lines {
			switch {
			case !out && l != "":
				lines[i] = "\t" + l
			case out && strings.HasPrefix(l, "\t"):
				lines[i] = l[1:]
			case out:
				n := 0
				for n < 4 && n < len(l) && l[n] == ' ' {
					n++
				}
				lines[i] = l[n:]
			}
		}
		return lines
	})
}

func duplicateLine() {
	t, a, b, sel := selectedLines()
	block := append([]uint16{'\r'}, t[a:b]...)
	replaceRange(b, b, block)
	setSel(int(sel.Min)+len(block), int(sel.Max)+len(block))
}

func deleteLine() {
	t, a, b, _ := selectedLines()
	if b < len(t) {
		b++
	} else if a > 0 {
		a--
	}
	replaceRange(a, b, nil)
}

func moveLine(up bool) {
	t, a, b, sel := selectedLines()
	block := slices.Clone(t[a:b])
	if up {
		if a == 0 {
			return
		}
		p := lineStart(t, a-1)
		other := slices.Clone(t[p : a-1])
		replaceRange(p, b, append(append(slices.Clone(block), '\r'), other...))
		d := a - p
		setSel(int(sel.Min)-d, int(sel.Max)-d)
	} else {
		if b >= len(t) {
			return
		}
		e := lineEnd(t, b+1)
		other := slices.Clone(t[b+1 : e])
		replaceRange(a, e, append(append(other, '\r'), block...))
		d := e - b
		setSel(int(sel.Min)+d, int(sel.Max)+d)
	}
}

func autoIndent() {
	t, sel := doc().text, getSel()
	p := min(int(sel.Min), len(t))
	cur := string(utf16.Decode(t[lineStart(t, p):p]))
	indent := cur[:len(cur)-len(strings.TrimLeft(cur, " \t"))]
	trimmed := strings.TrimRight(cur, " \t")
	ins := "\r" + indent
	opens := strings.HasSuffix(trimmed, "{") || strings.HasSuffix(trimmed, "(")
	if opens {
		ins += "\t"
	}
	caret := p + len(utf16.Encode([]rune(ins)))
	// imlec {} veya () arasindaysa kapanisi alt satira al
	e := int(sel.Max)
	if opens && e < len(t) && (t[e] == '}' || t[e] == ')') {
		ins += "\r" + indent
	}
	send(app.code, emReplaceSel, 0, ptr(u16(ins)))
	setSel(caret, caret)
}

// closeBrace: bos satirda } yazilinca bir girinti geri al.
func closeBrace() bool {
	t, sel := doc().text, getSel()
	p := int(sel.Min)
	if sel.Min != sel.Max || p > len(t) {
		return false
	}
	a := lineStart(t, p)
	if p == a || t[p-1] != '\t' || strings.TrimSpace(string(utf16.Decode(t[a:p]))) != "" {
		return false
	}
	replaceRange(p-1, p, []uint16{'}'})
	return true
}

// ---------------------------------------------------------------------------
// Geri al / yinele
// ---------------------------------------------------------------------------

func diff(a, b []uint16) (pos int, old, nw []uint16) {
	p := 0
	for p < len(a) && p < len(b) && a[p] == b[p] {
		p++
	}
	q := 0
	for q < len(a)-p && q < len(b)-p && a[len(a)-1-q] == b[len(b)-1-q] {
		q++
	}
	return p, slices.Clone(a[p : len(a)-q]), slices.Clone(b[p : len(b)-q])
}

// alignToLines, satir ekleme/silme farkini satir sinirina kaydirir; boylece
// geri al/yinele sonrasi imlec beklenen satirda kalir.
func alignToLines(a, b []uint16, pos int, old, nw []uint16) (int, []uint16, []uint16) {
	src, block := b, nw
	if len(nw) == 0 {
		src, block = a, old
	}
	if (len(old) > 0 && len(nw) > 0) || !slices.Contains(block, '\r') {
		return pos, old, nw
	}
	n := len(block)
	for p := pos; ; p-- {
		if src[p] == '\r' {
			if len(nw) == 0 {
				return p, slices.Clone(src[p : p+n]), nw
			}
			return p, old, slices.Clone(src[p : p+n])
		}
		if p == 0 || src[p-1] != src[p+n-1] {
			return pos, old, nw
		}
	}
}

func onTextChanged() {
	if app.loading {
		return
	}
	d := doc()
	t := editorText()
	pos, old, nw := diff(d.text, t)
	pos, old, nw = alignToLines(d.text, t, pos, old, nw)
	if len(old) == 0 && len(nw) == 0 {
		return
	}
	now := time.Now()
	merged := false
	if n := len(d.undo); n > 0 && len(old) == 0 && len(nw) == 1 && nw[0] != '\r' && nw[0] != ' ' {
		last := &d.undo[n-1]
		if len(last.old) == 0 && last.pos+len(last.new) == pos && now.Sub(last.at) < time.Second && len(last.new) < 40 {
			last.new = append(last.new, nw...)
			last.at = now
			merged = true
		}
	}
	if !merged {
		d.undo = append(d.undo, edit{pos, old, nw, now})
		if len(d.undo) > 1000 {
			d.undo = d.undo[len(d.undo)-1000:]
		}
	}
	d.redo = nil
	d.text = t
	d.errLines = nil
	app.needHL = true
	updateDirty()
}

func updateDirty() {
	d := doc()
	dirty := !slices.Equal(d.text, d.saved)
	if dirty != d.dirty {
		d.dirty = dirty
		updateTitle()
	}
}

func undoRedo(isUndo bool) {
	d := doc()
	from, to := &d.undo, &d.redo
	if !isUndo {
		from, to = &d.redo, &d.undo
	}
	if len(*from) == 0 {
		return
	}
	e := (*from)[len(*from)-1]
	*from = (*from)[:len(*from)-1]
	*to = append(*to, e)
	remove, insert := e.new, e.old
	if !isUndo {
		remove, insert = e.old, e.new
	}
	app.loading = true
	replaceRange(e.pos, e.pos+len(remove), insert)
	app.loading = false
	d.text = editorText()
	d.errLines = nil
	send(app.code, emScrollCaret, 0, 0)
	app.needHL = true
	updateDirty()
}

// ---------------------------------------------------------------------------
// Sozdizimi renklendirme
// ---------------------------------------------------------------------------

var goKeywords = strings.Fields("break case chan const continue default defer else fallthrough for func go goto if import interface map package range return select struct switch type var")
var goTypes = strings.Fields("any bool byte comparable complex64 complex128 error float32 float64 int int8 int16 int32 int64 rune string uint uint8 uint16 uint32 uint64 uintptr true false nil iota append cap clear close copy delete len make max min new panic print println recover")

var wordKind = func() map[string]int {
	m := map[string]int{}
	for _, w := range goKeywords {
		m[w] = 1
	}
	for _, w := range goTypes {
		m[w] = 2
	}
	return m
}()

type span struct {
	a, b  int
	color uint32
}

func isIdent(c uint16) bool {
	return c == '_' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c > 127 && unicode.IsLetter(rune(c))
}

// lex tum metni tarar ama yalnizca [from,to) ile kesisen parcalari dondurur.
func lex(t []uint16, from, to int) []span {
	p := &app.pal
	var out []span
	add := func(a, b int, c uint32) {
		if b > from && a < to {
			out = append(out, span{a, b, c})
		}
	}
	n := len(t)
	for i := 0; i < n && i < to; {
		c, start := t[i], i
		switch {
		case c == '/' && i+1 < n && t[i+1] == '/':
			i = lineEnd(t, i)
			add(start, i, p.comment)
		case c == '/' && i+1 < n && t[i+1] == '*':
			i += 2
			for i < n && !(t[i-1] == '*' && t[i] == '/' && i > start+2) {
				i++
			}
			i = min(i+1, n)
			add(start, i, p.comment)
		case c == '"' || c == '\'' || c == '`':
			i++
			for i < n && t[i] != c && (c == '`' || t[i] != '\r') {
				if t[i] == '\\' && c != '`' && i+1 < n {
					i++
				}
				i++
			}
			i = min(i+1, n)
			add(start, i, p.str)
		case c >= '0' && c <= '9':
			for i < n && (isIdent(t[i]) || t[i] == '.') {
				i++
			}
			add(start, i, p.num)
		case isIdent(c):
			for i < n && isIdent(t[i]) {
				i++
			}
			if i <= from {
				continue
			}
			switch wordKind[string(utf16.Decode(t[start:i]))] {
			case 1:
				add(start, i, p.kw)
			case 2:
				add(start, i, p.typ)
			default:
				if i < n && t[i] == '(' {
					add(start, i, p.fn)
				}
			}
		default:
			i++
		}
	}
	return out
}

func visibleRows() int {
	var r rect
	pGetClientRect.Call(app.code, ptr(&r))
	return int(r.Bottom)/max(int(s(app.fontSize)), 8) + 3
}

func setColor(a, b int, color uint32) {
	setSel(a, b)
	cf := charFormat{Mask: cfmColor, Color: color}
	cf.Size = uint32(unsafe.Sizeof(cf))
	send(app.code, emSetCharFormat, scfSelection, ptr(&cf))
}

func highlight() {
	app.needHL = false
	t := doc().text
	first := int(send(app.code, emGetFirstVisibleLine, 0, 0))
	app.hlFirst = first
	a := int(send(app.code, emLineIndex, uintptr(first), 0))
	b := int(send(app.code, emLineIndex, uintptr(first+visibleRows()), 0))
	if a < 0 {
		a = 0
	}
	if b < 0 || b > len(t) {
		b = len(t)
	}
	sel := getSel()
	var scroll point
	send(app.code, emGetScrollPos, 0, ptr(&scroll))
	app.loading = true
	send(app.code, emSetEventMask, 0, 0)
	send(app.code, wmSetRedraw, 0, 0)
	send(app.code, emHideSelection, 1, 0)
	setColor(a, b, uint32(app.pal.text))
	for _, sp := range lex(t, a, b) {
		setColor(sp.a, sp.b, sp.color)
	}
	send(app.code, emExSetSel, 0, ptr(&sel))
	send(app.code, emSetScrollPos, 0, ptr(&scroll))
	send(app.code, emHideSelection, 0, 0)
	send(app.code, wmSetRedraw, 1, 0)
	send(app.code, emSetEventMask, 0, enmChange)
	app.loading = false
	invalidate(app.code)
}

// styleEditor yazi tipi, renk ve sekme duraklarini tum metne uygular.
func styleEditor() {
	app.loading = true
	send(app.code, emSetEventMask, 0, 0)
	cf := charFormat{Mask: cfmColor | cfmFace | cfmSize | cfmBold, Color: uint32(app.pal.text), Height: int32(app.fontSize * 15)}
	cf.Size = uint32(unsafe.Sizeof(cf))
	copy(cf.Face[:31], utf16.Encode([]rune("Consolas")))
	send(app.code, emSetCharFormat, scfAll, ptr(&cf))
	send(app.code, emSetBkgndColor, 0, app.pal.edit)

	hdc, _, _ := pGetDC.Call(app.code)
	old, _, _ := pSelectObject.Call(hdc, app.fontCode)
	var size point
	pGetTextExtentPoint32W.Call(hdc, ptr(u16("    ")), 4, ptr(&size))
	pSelectObject.Call(hdc, old)
	pReleaseDC.Call(app.code, hdc)
	tab := int32(int(size.X) * 1440 / app.dpi)
	if tab > 0 {
		pf := paraFormat{Mask: pfmTabStops, TabCount: 32}
		pf.Size = uint32(unsafe.Sizeof(pf))
		for i := range pf.Tabs {
			pf.Tabs[i] = tab * int32(i+1)
		}
		sel := getSel()
		setSel(0, -1)
		send(app.code, emSetParaFormat, 0, ptr(&pf))
		send(app.code, emExSetSel, 0, ptr(&sel))
	}
	send(app.code, emSetEventMask, 0, enmChange)
	app.loading = false
	app.needHL = true
}

// ---------------------------------------------------------------------------
// Sekmeler ve dosyalar
// ---------------------------------------------------------------------------

func (d *document) title() string {
	if d.path != "" {
		return filepath.Base(d.path)
	}
	if d.untitled > 1 {
		return fmt.Sprintf("untitled%d.go", d.untitled)
	}
	return "untitled.go"
}

func updateTitle() {
	mark := ""
	if doc().dirty {
		mark = " *"
	}
	setText(app.main, appName+"  —  "+doc().title()+mark)
	invalidate(app.tabs)
}

func storeView() {
	d := doc()
	d.sel = getSel()
	send(app.code, emGetScrollPos, 0, ptr(&d.scroll))
}

func showDoc(i int) {
	app.cur = i
	d := doc()
	app.loading = true
	send(app.code, emSetEventMask, 0, 0)
	z := append(slices.Clone(d.text), 0)
	send(app.code, wmSetText, 0, ptr(&z[0]))
	send(app.code, emSetEventMask, 0, enmChange)
	app.loading = false
	styleEditor()
	send(app.code, emExSetSel, 0, ptr(&d.sel))
	send(app.code, emSetScrollPos, 0, ptr(&d.scroll))
	d.text = editorText()
	app.gutterSig = ""
	updateTitle()
	highlight()
	pSetFocus.Call(app.code)
}

func addDoc(d *document) {
	if len(app.docs) > 0 {
		storeView()
		// bos ve dokunulmamis untitled sekmesini yeniden kullan
		c := doc()
		if d.path != "" && c.path == "" && !c.dirty && len(c.undo) == 0 && len(app.docs) == 1 {
			app.docs[0] = d
			showDoc(0)
			return
		}
	}
	app.docs = append(app.docs, d)
	showDoc(len(app.docs) - 1)
}

func switchTo(i int) {
	if i == app.cur || i < 0 || i >= len(app.docs) {
		return
	}
	storeView()
	showDoc(i)
}

func newDoc() {
	app.untitledNo++
	text := toU16("package main\n\nimport \"fmt\"\n\nfunc main() {\n\tfmt.Println(\"Hello, GoIDE Studio!\")\n}\n")
	addDoc(&document{untitled: app.untitledNo, text: text, saved: text, crlf: false})
}

func readDoc(path string) (*document, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if info.IsDir() || info.Size() > 4<<20 {
		return nil, fmt.Errorf("%s", tr("notText"))
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	str := string(data)
	d := &document{path: path, modTime: info.ModTime()}
	if strings.HasPrefix(str, "\ufeff") {
		d.bom, str = true, str[3:]
	}
	if strings.ContainsRune(str, 0) || !utf8.ValidString(str) {
		return nil, fmt.Errorf("%s", tr("notText"))
	}
	d.crlf = strings.Contains(str, "\r\n")
	d.text = toU16(str)
	d.saved = d.text
	return d, nil
}

func openPath(path string) bool {
	if abs, err := filepath.Abs(path); err == nil {
		path = abs
	}
	for i, d := range app.docs {
		if strings.EqualFold(d.path, path) {
			switchTo(i)
			return true
		}
	}
	d, err := readDoc(path)
	if err != nil {
		logLine("OPEN: " + err.Error())
		setStatus(tr("failed"))
		return false
	}
	addDoc(d)
	setDir(filepath.Dir(path))
	setStatus(tr("opened"))
	return true
}

func fileDialog(save bool, name, filterName, pattern, ext string) string {
	buf := make([]uint16, 32768)
	copy(buf, utf16.Encode([]rune(name)))
	filter := utf16.Encode([]rune(filterName + "\x00" + pattern + "\x00All Files\x00*.*\x00\x00"))
	ofn := openFileNameW{
		HwndOwner: app.main, LpstrFilter: &filter[0], LpstrFile: &buf[0], NMaxFile: uint32(len(buf)),
		LpstrDefExt: u16(ext), Flags: ofnPathMustExist | ofnNoChangeDir,
	}
	ofn.LStructSize = uint32(unsafe.Sizeof(ofn))
	if app.dir != "" {
		ofn.LpstrInitialDir = u16(app.dir)
	}
	proc := pGetOpenFileNameW
	if save {
		ofn.Flags |= ofnOverwritePrompt
		proc = pGetSaveFileNameW
	} else {
		ofn.Flags |= ofnFileMustExist
	}
	if r, _, _ := proc.Call(ptr(&ofn)); r == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf)
}

func openDialog() {
	if p := fileDialog(false, "", "Go Files", "*.go;go.mod", "go"); p != "" {
		openPath(p)
	}
}

func gofmt(src string) (string, string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "gofmt")
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: createNoWindow}
	cmd.Stdin = strings.NewReader(src)
	var out, errb strings.Builder
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := cmd.Run()
	return out.String(), errb.String(), err
}

// formatDoc aktif sekmeyi bicimlendirir; tek bir geri alma adimi olusturur.
func formatDoc(jump bool) bool {
	d := doc()
	if d.path != "" && !strings.EqualFold(filepath.Ext(d.path), ".go") {
		return true
	}
	out, errs, err := gofmt(fromU16(d.text))
	if err != nil {
		msg := strings.ReplaceAll(errs, "<standard input>", d.title())
		if msg == "" {
			msg = err.Error()
		}
		logLine("GOFMT:\n" + strings.TrimRight(msg, "\r\n"))
		base := app.dir
		if d.path != "" {
			base = filepath.Dir(d.path)
		}
		setErrors(msg, base, nil)
		if jump {
			nextError()
		}
		return false
	}
	nw := toU16(out)
	pos, old, ins := diff(d.text, nw)
	if len(old) == 0 && len(ins) == 0 {
		return true
	}
	sel := getSel()
	line := lineNumber(d.text, int(sel.Min))
	var scroll point
	send(app.code, emGetScrollPos, 0, ptr(&scroll))
	replaceRange(pos, pos+len(old), ins)
	p := offsetOfLine(doc().text, line)
	setSel(p, p)
	send(app.code, emSetScrollPos, 0, ptr(&scroll))
	return true
}

func saveDoc(saveAs bool) bool {
	d := doc()
	path := d.path
	if path == "" || saveAs {
		path = fileDialog(true, d.title(), "Go Files", "*.go", "go")
		if path == "" {
			return false
		}
	}
	if app.fmtOnSave && strings.EqualFold(filepath.Ext(path), ".go") {
		formatDoc(false) // sozdizimi hatasi olsa da kaydet
	}
	str := fromU16(d.text)
	if d.crlf {
		str = strings.ReplaceAll(str, "\n", "\r\n")
	}
	if d.bom {
		str = "\ufeff" + str
	}
	if err := os.WriteFile(path, []byte(str), 0644); err != nil {
		logLine("SAVE: " + err.Error())
		setStatus(tr("failed"))
		return false
	}
	d.path, d.saved, d.askedM = path, d.text, false
	if info, err := os.Stat(path); err == nil {
		d.modTime = info.ModTime()
	}
	d.dirty = false
	updateTitle()
	setDir(filepath.Dir(path))
	setStatus(tr("saved"))
	return true
}

func saveAll() bool {
	back := app.cur
	for i, d := range app.docs {
		if d.dirty {
			switchTo(i)
			if !saveDoc(false) {
				return false
			}
		}
	}
	switchTo(back)
	return true
}

func confirmClose(i int) bool {
	if !app.docs[i].dirty {
		return true
	}
	switchTo(i)
	switch messageBox(fmt.Sprintf(tr("unsaved"), doc().title()), mbYesNoCancel|mbIconQuest) {
	case idYes:
		return saveDoc(false)
	case idCancel:
		return false
	}
	return true
}

func closeTab(i int) {
	if i < 0 || i >= len(app.docs) || !confirmClose(i) {
		return
	}
	storeView()
	next := app.cur
	app.docs = slices.Delete(app.docs, i, i+1)
	if next > i || next >= len(app.docs) {
		next--
	}
	if len(app.docs) == 0 {
		app.cur = 0
		app.untitledNo = 0
		newDoc()
		return
	}
	showDoc(max(next, 0))
}

func checkExternalChanges() {
	for i, d := range app.docs {
		if d.path == "" || d.askedM {
			continue
		}
		info, err := os.Stat(d.path)
		if err != nil || info.ModTime().Equal(d.modTime) {
			continue
		}
		d.askedM = true
		nd, err := readDoc(d.path)
		if err != nil || slices.Equal(nd.text, d.text) {
			d.modTime, d.askedM = info.ModTime(), false
			continue
		}
		if !d.dirty || messageBox(fmt.Sprintf(tr("reload"), d.title()), mbYesNo|mbIconWarn) == idYes {
			app.docs[i] = nd
			if i == app.cur {
				nd.sel, nd.scroll = d.sel, d.scroll
				showDoc(i)
			}
			invalidate(app.tabs)
		} else {
			d.modTime, d.askedM = info.ModTime(), false
		}
	}
}

// ---------------------------------------------------------------------------
// Dosya paneli
// ---------------------------------------------------------------------------

func setDir(dir string) {
	app.dir = dir
	send(app.files, lbResetContent, 0, 0)
	app.entries = app.entries[:0]
	add := func(label, path string) {
		app.entries = append(app.entries, path)
		send(app.files, lbAddString, 0, ptr(u16(label)))
	}
	if parent := filepath.Dir(dir); parent != dir {
		add("▲ ..", parent)
	}
	list, _ := os.ReadDir(dir)
	for _, isDir := range []bool{true, false} {
		for _, e := range list {
			if e.IsDir() != isDir || strings.HasPrefix(e.Name(), ".") {
				continue
			}
			label := "     " + e.Name()
			if isDir {
				label = "► " + e.Name()
			}
			add(label, filepath.Join(dir, e.Name()))
		}
	}
}

func openEntry() {
	i := int(int32(send(app.files, lbGetCurSel, 0, 0)))
	if i < 0 || i >= len(app.entries) {
		return
	}
	p := app.entries[i]
	if info, err := os.Stat(p); err == nil && info.IsDir() {
		setDir(p)
		return
	}
	openPath(p)
}

// ---------------------------------------------------------------------------
// Cikti konsolu
// ---------------------------------------------------------------------------

type consoleWriter struct{ seq int }

func (w consoleWriter) Write(p []byte) (int, error) {
	app.mu.Lock()
	defer app.mu.Unlock()
	app.pending = append(app.pending, p...)
	// sonsuz donguyle yazan programlar arayuzu kilitlemesin
	if len(app.pending) > 128<<10 {
		app.pending = app.pending[len(app.pending)-64<<10:]
		app.dropped = true
	}
	return len(p), nil
}

func logLine(str string) {
	consoleWriter{}.Write([]byte(str + "\n"))
}

func flushOutput() {
	app.mu.Lock()
	n := len(app.pending)
	// yarim kalmis UTF-8 karakterini sonraki tura birak
	for i := 1; i < utf8.UTFMax && i <= len(app.pending); i++ {
		if utf8.RuneStart(app.pending[len(app.pending)-i]) {
			if !utf8.FullRune(app.pending[len(app.pending)-i:]) {
				n = len(app.pending) - i
			}
			break
		}
	}
	chunk := string(app.pending[:n])
	app.pending = append([]byte{}, app.pending[n:]...)
	dropped := app.dropped
	app.dropped = false
	app.mu.Unlock()
	if chunk == "" {
		return
	}
	if dropped {
		chunk = "\n[... output truncated ...]\n" + chunk
	}
	chunk = strings.ReplaceAll(strings.ReplaceAll(chunk, "\r\n", "\n"), "\n", "\r\n")
	length := int(send(app.out, wmGetTextLength, 0, 0))
	if length > 200_000 {
		send(app.out, emSetSel, 0, uintptr(length-100_000))
		send(app.out, emReplaceSel, 0, ptr(u16("")))
	}
	send(app.out, emSetSel, ^uintptr(0)>>1, ^uintptr(0)>>1)
	send(app.out, emReplaceSel, 0, ptr(u16(chunk)))
	send(app.out, emScrollCaret, 0, 0)
}

func clearOutput() {
	app.mu.Lock()
	app.pending = nil
	app.mu.Unlock()
	setText(app.out, "")
	app.errs, app.errIdx = nil, -1
	for _, d := range app.docs {
		d.errLines = nil
	}
	app.gutterSig = ""
}

var errRe = regexp.MustCompile(`((?:[A-Za-z]:)?[^:\r\n\t]*\.go):(\d+)(?::(\d+))?`)

// parseRef hata satirini coz; goreli yollar base klasorune gore.
func parseRef(line, base string, remap map[string]string) (errRef, bool) {
	m := errRe.FindStringSubmatch(line)
	if m == nil {
		return errRef{}, false
	}
	file := strings.TrimPrefix(strings.TrimSpace(m[1]), "vet: ")
	if !filepath.IsAbs(file) {
		file = filepath.Join(base, file)
	}
	file = filepath.Clean(file) // go test "/" kullanir
	for tmp, real := range remap {
		if strings.EqualFold(tmp, file) {
			file = real
			break
		}
	}
	ln, _ := strconv.Atoi(m[2])
	col, _ := strconv.Atoi(m[3])
	return errRef{file, ln, col}, true
}

func docFor(file string) *document {
	for _, d := range app.docs {
		if d.path != "" && strings.EqualFold(d.path, file) || d.path == "" && d.title() == filepath.Base(file) {
			return d
		}
	}
	return nil
}

func setErrors(output, base string, remap map[string]string) {
	app.errs, app.errIdx = nil, -1
	for _, d := range app.docs {
		d.errLines = nil
	}
	for _, line := range strings.Split(output, "\n") {
		if r, ok := parseRef(line, base, remap); ok {
			app.errs = append(app.errs, r)
			if d := docFor(r.file); d != nil {
				if d.errLines == nil {
					d.errLines = map[int]bool{}
				}
				d.errLines[r.line] = true
			}
		}
	}
	app.gutterSig = ""
}

func jumpTo(r errRef) {
	if d := docFor(r.file); d != nil {
		switchTo(slices.Index(app.docs, d))
	} else if _, err := os.Stat(r.file); err != nil || !openPath(r.file) {
		return
	}
	t := doc().text
	p := offsetOfLine(t, r.line)
	if r.col > 1 {
		// Go sutunlari bayt cinsindendir: UTF-16 konumuna cevir
		line := string(utf16.Decode(t[p:lineEnd(t, p)]))
		p += len(utf16.Encode([]rune(line[:min(r.col-1, len(line))])))
	}
	setSel(p, p)
	send(app.code, emScrollCaret, 0, 0)
	pSetFocus.Call(app.code)
}

func nextError() {
	if len(app.errs) == 0 {
		setStatus(tr("noError"))
		return
	}
	app.errIdx = (app.errIdx + 1) % len(app.errs)
	jumpTo(app.errs[app.errIdx])
}

func jumpFromOutput() {
	var a, b uint32
	send(app.out, emGetSel, ptr(&a), ptr(&b))
	line := send(app.out, emLineFromChar, uintptr(a), 0)
	buf := make([]uint16, 2048)
	buf[0] = uint16(len(buf) - 1)
	n := send(app.out, emGetLine, line, ptr(&buf[0]))
	text := string(utf16.Decode(buf[:min(int(n), len(buf)-1)]))
	for _, r := range app.errs {
		if strings.Contains(text, filepath.Base(r.file)+":"+strconv.Itoa(r.line)) {
			jumpTo(r)
			return
		}
	}
	if r, ok := parseRef(text, app.dir, nil); ok { // or. panic izi
		jumpTo(r)
	}
}

// ---------------------------------------------------------------------------
// Go komutlari
// ---------------------------------------------------------------------------

func hasGo() bool {
	if _, err := exec.LookPath("go"); err != nil {
		messageBox(tr("noGo"), mbOK|mbIconError)
		return false
	}
	return true
}

func findModRoot(dir string) string {
	for dir != "" {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return ""
}

var packageRe = regexp.MustCompile(`(?m)^package\s+(\w+)`)
var mainRe = regexp.MustCompile(`(?m)^func\s+main\s*\(`)

// workspace, kaydedilmemis degisikliklerle derleme yapmak icin hazirlanir.
type workspace struct {
	tmp, dir string
	targets  []string // go build/vet hedefi
	flags    []string // -overlay
	remap    map[string]string
}

func prepare() (*workspace, error) {
	tmp, err := os.MkdirTemp("", "goide-*")
	if err != nil {
		return nil, err
	}
	w := &workspace{tmp: tmp, remap: map[string]string{}}
	d := doc()
	overlay := map[string]string{}
	for i, o := range app.docs {
		if o.path == "" || !o.dirty {
			continue
		}
		f := filepath.Join(tmp, fmt.Sprintf("o%d_%s", i, filepath.Base(o.path)))
		if err := os.WriteFile(f, []byte(fromU16(o.text)), 0644); err != nil {
			os.RemoveAll(tmp)
			return nil, err
		}
		overlay[o.path] = f
		w.remap[f] = o.path
	}
	if len(overlay) > 0 {
		data, _ := json.Marshal(map[string]any{"Replace": overlay})
		file := filepath.Join(tmp, "overlay.json")
		if err := os.WriteFile(file, data, 0644); err != nil {
			os.RemoveAll(tmp)
			return nil, err
		}
		w.flags = []string{"-overlay=" + file}
	}
	switch {
	case d.path == "":
		w.dir = app.dir
		src := filepath.Join(tmp, "main.go")
		if err := os.WriteFile(src, []byte(fromU16(d.text)), 0644); err != nil {
			os.RemoveAll(tmp)
			return nil, err
		}
		w.targets = []string{src}
		w.remap[src] = d.title()
	case findModRoot(filepath.Dir(d.path)) != "":
		w.dir = filepath.Dir(d.path)
		w.targets = []string{"."}
	default: // go.mod yok: bu dosya + main() icermeyen kardes dosyalar
		w.dir = filepath.Dir(d.path)
		w.targets = []string{filepath.Base(d.path)}
		siblings, _ := filepath.Glob(filepath.Join(w.dir, "*.go"))
		for _, f := range siblings {
			if strings.EqualFold(f, d.path) || strings.HasSuffix(f, "_test.go") {
				continue
			}
			b, err := os.ReadFile(f)
			if err != nil || mainRe.Match(b) {
				continue
			}
			if m := packageRe.FindSubmatch(b); m != nil && string(m[1]) == "main" {
				w.targets = append(w.targets, filepath.Base(f))
			}
		}
	}
	return w, nil
}

func (w *workspace) args(cmd string, extra ...string) []string {
	a := append([]string{cmd}, w.flags...)
	a = append(a, extra...)
	return append(a, w.targets...)
}

// runProc bir sureci kendi "job object"i icinde calistirir; durdurulunca
// alt surecler de (go run / test ikilileri dahil) kapanir.
func runProc(ctx context.Context, cmd *exec.Cmd, interactive bool) error {
	job, _, _ := pCreateJobObjectW.Call(0, 0)
	info := jobLimits{LimitFlags: 0x2000} // KILL_ON_JOB_CLOSE
	pSetInformationJob.Call(job, 9, ptr(&info), unsafe.Sizeof(info))
	defer syscall.CloseHandle(syscall.Handle(job))

	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: createNoWindow}
	cmd.Cancel = func() error {
		pTerminateJobObject.Call(job, 1)
		return cmd.Process.Kill()
	}
	cmd.WaitDelay = 2 * time.Second
	if interactive {
		in, err := cmd.StdinPipe()
		if err != nil {
			return err
		}
		app.mu.Lock()
		app.stdin = in
		app.mu.Unlock()
		defer func() {
			app.mu.Lock()
			app.stdin = nil
			app.mu.Unlock()
		}()
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	if h, err := syscall.OpenProcess(0x0101, false, uint32(cmd.Process.Pid)); err == nil {
		pAssignProcessToJob.Call(job, uintptr(h))
		syscall.CloseHandle(h)
	}
	return cmd.Wait()
}

func setBusy(b bool) {
	app.busy = b
	for _, id := range []int{cmdRun, cmdBuild, cmdVet, cmdTest} {
		en := uintptr(1)
		if b {
			en = 0
		}
		pEnableWindow.Call(app.buttons[id], en)
	}
	en := uintptr(0)
	if b {
		en = 1
	}
	pEnableWindow.Call(app.buttons[cmdStop], en)
}

type jobCtx struct {
	ctx  context.Context
	out  *strings.Builder // arac ciktisi (hata ayristirma icin)
	code consoleWriter
	show *strings.Replacer // gecici dosya yollarini gercek adlarla degistirir
}

// tool bir go komutunu calistirir ve ciktiyi hem konsola hem tampona yazar.
func (j *jobCtx) tool(dir string, env []string, args ...string) error {
	ctx, cancel := context.WithTimeout(j.ctx, 3*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "go", args...)
	cmd.Dir, cmd.Env = dir, env
	w := io.MultiWriter(renamingWriter{j}, &limitedBuilder{j.out})
	cmd.Stdout, cmd.Stderr = w, w
	return runProc(ctx, cmd, false)
}

type renamingWriter struct{ j *jobCtx }

func (r renamingWriter) Write(p []byte) (int, error) {
	r.j.code.Write([]byte(r.j.show.Replace(string(p))))
	return len(p), nil
}

type limitedBuilder struct{ b *strings.Builder }

func (l *limitedBuilder) Write(p []byte) (int, error) {
	if l.b.Len() < 256<<10 {
		l.b.Write(p)
	}
	return len(p), nil
}

// startJob fn'i arka planda calistirir; bitince hatalari isaretler.
func startJob(title, dir string, remap map[string]string, cleanup string, fn func(*jobCtx) error) {
	ctx, cancel := context.WithCancel(context.Background())
	app.cancel = cancel
	app.jobSeq++
	setBusy(true)
	setStatus(title + "...")
	logLine("── " + title + " ──")
	done, stopped, failed := tr("done"), tr("stopped"), tr("failed")
	go func() {
		var pairs []string
		for tmp, real := range remap {
			pairs = append(pairs, tmp, real)
		}
		j := &jobCtx{ctx: ctx, out: &strings.Builder{}, show: strings.NewReplacer(pairs...)}
		start := time.Now()
		err := fn(j)
		dur := time.Since(start).Round(time.Millisecond)
		result := done
		switch {
		case ctx.Err() != nil:
			result = stopped
		case err != nil:
			result = failed
			logLine(err.Error())
		}
		cancel()
		if cleanup != "" {
			os.RemoveAll(cleanup)
		}
		logLine(fmt.Sprintf("[%s: %s (%s)]\n", title, result, dur))
		post(func() {
			setBusy(false)
			setErrors(j.out.String(), dir, remap)
			setStatus(fmt.Sprintf("%s: %s (%s)", title, result, dur))
		})
	}()
}

func canStart() bool {
	if app.busy {
		setStatus(tr("busy"))
		return false
	}
	return hasGo()
}

func stopJob() {
	if app.cancel != nil && app.busy {
		app.cancel()
		setStatus(tr("stopped"))
	}
}

// splitArgs tirnakli argumanlari destekler.
func splitArgs(str string) []string {
	var out []string
	var cur strings.Builder
	quoted, has := false, false
	for _, r := range str {
		switch {
		case r == '"':
			quoted, has = !quoted, true
		case unicode.IsSpace(r) && !quoted:
			if has {
				out = append(out, cur.String())
				cur.Reset()
				has = false
			}
		default:
			cur.WriteRune(r)
			has = true
		}
	}
	if has {
		out = append(out, cur.String())
	}
	return out
}

func runCode() {
	if !canStart() {
		return
	}
	d := doc()
	text := fromU16(d.text)
	m := packageRe.FindStringSubmatch(text)
	if strings.HasSuffix(d.path, "_test.go") || m != nil && m[1] != "main" {
		logLine(tr("notMain"))
		setStatus(tr("failed"))
		return
	}
	w, err := prepare()
	if err != nil {
		logLine(err.Error())
		return
	}
	args := splitArgs(getText(app.args))
	exe := filepath.Join(w.tmp, "run.exe")
	runDir := w.dir
	clearOutput()
	startJob("RUN", w.dir, w.remap, w.tmp, func(j *jobCtx) error {
		if err := j.tool(w.dir, nil, w.args("build", "-o", exe)...); err != nil {
			return err
		}
		cmd := exec.CommandContext(j.ctx, exe, args...)
		cmd.Dir = runDir
		out := io.MultiWriter(j.code, &limitedBuilder{j.out})
		cmd.Stdout, cmd.Stderr = out, out
		return runProc(j.ctx, cmd, true)
	})
}

func vetCode() {
	if !canStart() {
		return
	}
	w, err := prepare()
	if err != nil {
		logLine(err.Error())
		return
	}
	clearOutput()
	startJob("VET", w.dir, w.remap, w.tmp, func(j *jobCtx) error {
		return j.tool(w.dir, nil, w.args("vet")...)
	})
}

func buildCode() {
	if !canStart() {
		return
	}
	name := filepath.Base(strings.TrimSpace(getText(app.name)))
	if name == "." || name == "" {
		name = "app"
	}
	lower := strings.ToLower(name)
	if strings.HasSuffix(lower, ".go") || lower == "go.mod" || lower == "go.sum" {
		logLine(tr("badOut"))
		return
	}
	env := os.Environ()
	ldflags, label := "-s -w", "Windows Console"
	sel := int(int32(send(app.target, cbGetCurSel, 0, 0)))
	switch sel {
	case 0, 1:
		env = append(env, "GOOS=windows")
		if sel == 1 {
			ldflags, label = "-H=windowsgui -s -w", "Windows GUI"
		}
		if !strings.HasSuffix(lower, ".exe") {
			name += ".exe"
		}
	default:
		goos, arch := "linux", "amd64"
		if sel == 3 {
			arch = "arm64"
		}
		label = goos + "/" + arch
		name = strings.TrimSuffix(name, ".exe")
		env = append(env, "GOOS="+goos, "GOARCH="+arch, "CGO_ENABLED=0")
	}
	w, err := prepare()
	if err != nil {
		logLine(err.Error())
		return
	}
	dir := w.dir
	if dir == "" {
		dir, _ = os.Getwd()
	}
	outPath := filepath.Join(dir, name)
	created := tr("created")
	clearOutput()
	startJob("BUILD "+label, w.dir, w.remap, w.tmp, func(j *jobCtx) error {
		err := j.tool(w.dir, env, w.args("build", "-trimpath", "-ldflags="+ldflags, "-o", outPath)...)
		if err == nil {
			if info, e := os.Stat(outPath); e == nil {
				logLine(fmt.Sprintf("%s%s (%.2f MB)", created, outPath, float64(info.Size())/(1<<20)))
			}
		}
		return err
	})
}

// moduleCmd go.mod gerektiren komutlar icindir (diske kaydeder).
func moduleCmd(title string, args ...string) {
	if !canStart() {
		return
	}
	d := doc()
	if d.path == "" || findModRoot(filepath.Dir(d.path)) == "" {
		logLine(tr("needMod"))
		setStatus(tr("failed"))
		return
	}
	if !saveAll() {
		return
	}
	root := findModRoot(filepath.Dir(doc().path))
	clearOutput()
	startJob(title, root, nil, "", func(j *jobCtx) error {
		return j.tool(root, nil, args...)
	})
}

func modInit() {
	if !canStart() {
		return
	}
	if doc().path == "" && !saveDoc(false) {
		return
	}
	dir := filepath.Dir(doc().path)
	if findModRoot(dir) != "" {
		logLine("go.mod: " + findModRoot(dir))
		return
	}
	name := regexp.MustCompile(`[^a-z0-9._-]+`).ReplaceAllString(strings.ToLower(filepath.Base(dir)), "-")
	name = strings.Trim(name, ".-")
	if name == "" {
		name = "app"
	}
	startJob("MOD INIT", dir, nil, "", func(j *jobCtx) error {
		err := j.tool(dir, nil, "mod", "init", name)
		post(func() { setDir(dir) })
		return err
	})
}

func wordAtCursor(dots bool) (string, int, int) {
	t, sel := doc().text, getSel()
	ok := func(c uint16) bool { return isIdent(c) || dots && (c == '.' || c == '/') }
	a, b := min(int(sel.Min), len(t)), min(int(sel.Min), len(t))
	for a > 0 && ok(t[a-1]) {
		a--
	}
	for b < len(t) && ok(t[b]) {
		b++
	}
	return string(utf16.Decode(t[a:b])), a, b
}

func goDoc() {
	word, _, _ := wordAtCursor(true)
	word = strings.Trim(word, "./")
	if word == "" || !canStart() {
		return
	}
	dir := app.dir
	clearOutput()
	startJob("DOC "+word, dir, nil, "", func(j *jobCtx) error {
		return j.tool(dir, nil, "doc", word)
	})
}

// ---------------------------------------------------------------------------
// Bul / degistir / git
// ---------------------------------------------------------------------------

func lowerU16(t []uint16) []uint16 {
	out := make([]uint16, len(t))
	for i, c := range t {
		out[i] = c
		if c < 0xD800 || c > 0xDFFF {
			out[i] = uint16(unicode.ToLower(rune(c)))
		}
	}
	return out
}

func matchesOf(t, q []uint16) []int {
	var out []int
	if len(q) == 0 {
		return out
	}
	lt, lq := lowerU16(t), lowerU16(q)
	for i := 0; i+len(lq) <= len(lt); {
		if slices.Equal(lt[i:i+len(lq)], lq) {
			out = append(out, i)
			i += len(lq)
		} else {
			i++
		}
	}
	return out
}

func findStep(back bool) {
	q := toU16(getText(app.find))
	if len(q) == 0 {
		return
	}
	m := matchesOf(doc().text, q)
	if len(m) == 0 {
		setStatus(tr("notFound") + getText(app.find))
		return
	}
	sel := getSel()
	i := -1
	if back {
		for k := len(m) - 1; k >= 0; k-- {
			if m[k] < int(sel.Min) {
				i = k
				break
			}
		}
		if i < 0 {
			i = len(m) - 1
		}
	} else {
		for k := range m {
			if m[k] >= int(sel.Max) {
				i = k
				break
			}
		}
		if i < 0 {
			i = 0
		}
	}
	setSel(m[i], m[i]+len(q))
	send(app.code, emScrollCaret, 0, 0)
	setStatus(fmt.Sprintf("%d / %d %s", i+1, len(m), tr("matches")))
}

func replaceOne() {
	q := toU16(getText(app.find))
	sel := getSel()
	t := doc().text
	if len(q) > 0 && int(sel.Max) <= len(t) && slices.Equal(lowerU16(t[sel.Min:sel.Max]), lowerU16(q)) {
		send(app.code, emReplaceSel, 0, ptr(u16(getText(app.repl))))
	}
	findStep(false)
}

func replaceAll() {
	q, r := toU16(getText(app.find)), toU16(getText(app.repl))
	t := doc().text
	m := matchesOf(t, q)
	if len(m) == 0 {
		setStatus(tr("notFound") + getText(app.find))
		return
	}
	var out []uint16
	prev := 0
	for _, i := range m {
		out = append(append(out, t[prev:i]...), r...)
		prev = i + len(q)
	}
	out = append(out, t[prev:]...)
	pos, old, ins := diff(t, out)
	replaceRange(pos, pos+len(old), ins)
	setStatus(fmt.Sprintf("%d %s", len(m), tr("replaced")))
}

func gotoLine() {
	n, err := strconv.Atoi(strings.TrimSpace(getText(app.gotoE)))
	t := doc().text
	if err != nil || n < 1 || n > lineNumber(t, len(t)) {
		setStatus(tr("badLine"))
		return
	}
	p := offsetOfLine(t, n)
	setSel(p, p)
	send(app.code, emScrollCaret, 0, 0)
	pSetFocus.Call(app.code)
}

func showQuickBar(show bool, focus uintptr) {
	app.quickBar = show
	sw := uintptr(0)
	if show {
		sw = 5
	}
	for _, h := range quickControls() {
		pShowWindow.Call(h, sw)
	}
	relayout()
	if show {
		pSetFocus.Call(focus)
		send(focus, emSetSel, 0, ^uintptr(0))
	} else {
		pSetFocus.Call(app.code)
	}
}

func quickControls() []uintptr {
	return []uintptr{app.lblFind, app.find, app.buttons[cmdFindPrev], app.buttons[cmdFindNext], app.lblRepl, app.repl,
		app.buttons[cmdReplaceOne], app.buttons[cmdReplaceAll], app.lblGoto, app.gotoE, app.buttons[cmdGotoGo], app.buttons[cmdBarClose]}
}

func openFind() {
	sel := getSel()
	if sel.Max > sel.Min && sel.Max-sel.Min < 200 {
		part := doc().text[sel.Min:min(int(sel.Max), len(doc().text))]
		if !slices.Contains(part, '\r') {
			setText(app.find, string(utf16.Decode(part)))
		}
	}
	showQuickBar(true, app.find)
}

// ---------------------------------------------------------------------------
// Acilir menuler: komutlar, semboller, tamamlama
// ---------------------------------------------------------------------------

type menuItem struct {
	id      int
	label   string
	checked bool
}

func popup(items []menuItem, x, y int32) int {
	menu, _, _ := pCreatePopupMenu.Call()
	defer pDestroyMenu.Call(menu)
	for _, it := range items {
		flags := uintptr(mfString)
		if it.id == 0 {
			flags = mfSeparator
		}
		if it.checked {
			flags |= mfChecked
		}
		pAppendMenuW.Call(menu, flags, uintptr(it.id), ptr(u16(it.label)))
	}
	r, _, _ := pTrackPopupMenu.Call(menu, tpmReturn, uintptr(x), uintptr(y), 0, app.main, 0)
	return int(r)
}

func item(id int, key, shortcut string) menuItem {
	label := tr(key)
	if shortcut != "" {
		label += "\t" + shortcut
	}
	return menuItem{id: id, label: label}
}

func mainMenu() {
	fos := item(cmdFormatOnSave, "fmtOnSave", "")
	fos.checked = app.fmtOnSave
	side := item(cmdSidebar, "sidebar", "Ctrl+E")
	side.checked = app.sidebar
	groups := []struct {
		key   string
		items []menuItem
	}{
		{"mFile", []menuItem{item(cmdNew, "new", "Ctrl+N"), item(cmdOpen, "open", "Ctrl+O"), item(cmdOpenFolder, "openFolder", ""), item(cmdSave, "save", "Ctrl+S"), item(cmdSaveAs, "saveAs", ""), item(cmdSaveAll, "saveAll", "Ctrl+Shift+S"), item(cmdCloseTab, "closeTab", "Ctrl+W"), {}, item(cmdExplorer, "explorer", ""), item(cmdSaveLog, "saveLog", "")}},
		{"mEdit", []menuItem{item(cmdUndo, "undo", "Ctrl+Z"), item(cmdRedo, "redo", "Ctrl+Y"), {}, item(cmdComment, "comment", "Ctrl+/"), item(cmdDuplicate, "duplicate", "Ctrl+D"), item(cmdDeleteLine, "delLine", "Ctrl+Shift+K"), item(cmdMoveUp, "moveUp", "Alt+↑"), item(cmdMoveDown, "moveDown", "Alt+↓"), {}, item(cmdFind, "find", "Ctrl+F"), item(cmdGotoLine, "gotoLine", "Ctrl+G"), item(cmdSymbols, "symbols", "Ctrl+R"), item(cmdComplete, "complete", "Ctrl+Space")}},
		{"mGo", []menuItem{item(cmdRun, "run", "F5"), item(cmdStop, "stop", "Shift+F5"), item(cmdBuild, "build", "Ctrl+B"), item(cmdFmt, "fmt", "Ctrl+Shift+F"), item(cmdVet, "vet", ""), {}, item(cmdTest, "testAll", "Ctrl+T"), item(cmdBench, "bench", ""), item(cmdCover, "cover", ""), {}, item(cmdModInit, "modInit", ""), item(cmdTidy, "tidy", ""), item(cmdDoc, "doc", "F1"), item(cmdNextError, "nextErr", "F4")}},
		{"mView", []menuItem{side, item(cmdTheme, "theme", ""), item(cmdZoomIn, "zoomIn", "Ctrl++"), item(cmdZoomOut, "zoomOut", "Ctrl+-"), item(cmdFullscreen, "fullscreen", "F11"), item(cmdClear, "clear", "Ctrl+L"), {}, fos}},
	}
	menu, _, _ := pCreatePopupMenu.Call()
	defer pDestroyMenu.Call(menu) // alt menuler de birlikte yok edilir
	for _, g := range groups {
		sub, _, _ := pCreatePopupMenu.Call()
		for _, it := range g.items {
			flags := uintptr(mfString)
			if it.id == 0 {
				flags = mfSeparator
			}
			if it.checked {
				flags |= mfChecked
			}
			pAppendMenuW.Call(sub, flags, uintptr(it.id), ptr(u16(it.label)))
		}
		pAppendMenuW.Call(menu, mfPopup, sub, ptr(u16(tr(g.key))))
	}
	var r rect
	pGetWindowRect.Call(app.buttons[cmdMenu], ptr(&r))
	id, _, _ := pTrackPopupMenu.Call(menu, tpmReturn, uintptr(r.Left), uintptr(r.Bottom), 0, app.main, 0)
	if id != 0 {
		command(int(id))
	}
}

func contextMenu() {
	var p point
	pGetCursorPos.Call(ptr(&p))
	id := popup([]menuItem{item(cmdUndo, "undo", "Ctrl+Z"), item(cmdRedo, "redo", "Ctrl+Y"), {}, item(cmdCut, "cut", "Ctrl+X"), item(cmdCopy, "copy", "Ctrl+C"), item(cmdPaste, "paste", "Ctrl+V"), item(cmdSelectAll, "selectAll", "Ctrl+A"), {}, item(cmdComment, "comment", "Ctrl+/"), item(cmdFmt, "fmt", ""), item(cmdDoc, "doc", "F1")}, p.X, p.Y)
	if id != 0 {
		command(id)
	}
}

func caretScreenPos() point {
	var p point
	send(app.code, emPosFromChar, ptr(&p), uintptr(getSel().Min))
	p.Y += s(app.fontSize + 4)
	pClientToScreen.Call(app.code, ptr(&p))
	return p
}

var symbolRe = regexp.MustCompile(`^(func\s+(\([^)]*\)\s*)?[\p{L}_][\p{L}\p{N}_]*|type\s+[\p{L}_][\p{L}\p{N}_]*)`)

func symbolMenu() {
	var items []menuItem
	var lines []int
	for i, l := range strings.Split(fromU16(doc().text), "\n") {
		if m := symbolRe.FindString(l); m != "" && len(items) < 300 {
			lines = append(lines, i+1)
			items = append(items, menuItem{id: len(lines), label: fmt.Sprintf("%s\t:%d", strings.ReplaceAll(m, "&", "&&"), i+1)})
		}
	}
	if len(items) == 0 {
		setStatus(tr("noSymbols"))
		return
	}
	var r rect
	pGetWindowRect.Call(app.code, ptr(&r))
	if id := popup(items, r.Left+s(20), r.Top+s(10)); id > 0 {
		p := offsetOfLine(doc().text, lines[id-1])
		setSel(p, p)
		send(app.code, emScrollCaret, 0, 0)
	}
}

var pkgMembers = map[string]string{
	"fmt":     "Println Printf Sprintf Errorf Print Sprint Fprintf Fprintln Scan Scanln Sscanf",
	"strings": "Contains Split Join TrimSpace Replace ReplaceAll HasPrefix HasSuffix Index ToLower ToUpper Fields Repeat Builder Trim",
	"strconv": "Atoi Itoa ParseInt ParseFloat ParseBool FormatInt Quote",
	"os":      "Args Exit Open Create ReadFile WriteFile Getenv MkdirAll Remove Stat Stdin Stdout Stderr ReadDir",
	"time":    "Now Since Sleep Duration Second Millisecond Minute Time NewTimer NewTicker After",
	"errors":  "New Is As Join Unwrap",
	"slices":  "Sort SortFunc Contains Index Reverse Max Min BinarySearch Clone",
	"math":    "Sqrt Pow Abs Floor Ceil Round Max Min Pi MaxInt Inf",
	"sync":    "Mutex RWMutex WaitGroup Once Map Pool",
	"bufio":   "NewScanner NewReader NewWriter Scanner",
}

func completeWord() {
	t, sel := doc().text, getSel()
	p := min(int(sel.Min), len(t))
	a := p
	for a > 0 && isIdent(t[a-1]) {
		a--
	}
	prefix := string(utf16.Decode(t[a:p]))
	seen := map[string]bool{prefix: true}
	var words []string
	add := func(w string) {
		if !seen[w] && strings.HasPrefix(strings.ToLower(w), strings.ToLower(prefix)) {
			seen[w] = true
			words = append(words, w)
		}
	}
	if a > 0 && t[a-1] == '.' {
		b := a - 1
		for b > 0 && isIdent(t[b-1]) {
			b--
		}
		for _, w := range strings.Fields(pkgMembers[string(utf16.Decode(t[b:a-1]))]) {
			add(w)
		}
	}
	if len(words) == 0 {
		for _, w := range strings.FieldsFunc(fromU16(t), func(r rune) bool { return r != '_' && !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
			if len(w) > 1 && !unicode.IsDigit([]rune(w)[0]) {
				add(w)
			}
		}
		for _, w := range append(append([]string{}, goKeywords...), goTypes...) {
			add(w)
		}
	}
	if len(words) == 0 {
		return
	}
	slices.Sort(words)
	words = words[:min(len(words), 30)]
	choice := 1
	if len(words) > 1 {
		items := make([]menuItem, len(words))
		for i, w := range words {
			items[i] = menuItem{id: i + 1, label: w}
		}
		pos := caretScreenPos()
		choice = popup(items, pos.X, pos.Y)
	}
	if choice > 0 {
		replaceRange(a, p, utf16.Encode([]rune(words[choice-1])))
	}
}

// ---------------------------------------------------------------------------
// Komut dagitici
// ---------------------------------------------------------------------------

func command(id int) {
	switch id {
	case cmdNew:
		newDoc()
	case cmdOpen:
		openDialog()
	case cmdOpenFolder:
		if p := fileDialog(false, "", "All Files", "*.*", "go"); p != "" {
			setDir(filepath.Dir(p))
			app.sidebar = true
			relayout()
		}
	case cmdSave:
		saveDoc(false)
	case cmdSaveAs:
		saveDoc(true)
	case cmdSaveAll:
		saveAll()
	case cmdCloseTab:
		closeTab(app.cur)
	case cmdExplorer:
		dir := app.dir
		if dir != "" {
			_ = exec.Command("explorer", dir).Start()
		}
	case cmdSaveLog:
		if p := fileDialog(true, "goide-output.txt", "Text Files", "*.txt", "txt"); p != "" {
			if err := os.WriteFile(p, []byte(getText(app.out)), 0644); err != nil {
				logLine(err.Error())
			}
		}
	case cmdUndo:
		undoRedo(true)
	case cmdRedo:
		undoRedo(false)
	case cmdCut:
		send(app.code, wmCut, 0, 0)
	case cmdCopy:
		send(app.code, wmCopy, 0, 0)
	case cmdPaste: // yalnizca duz metin
		send(app.code, emPasteSpecial, cfUnicodeText, 0)
	case cmdSelectAll:
		setSel(0, -1)
	case cmdComment:
		toggleComment()
	case cmdDuplicate:
		duplicateLine()
	case cmdDeleteLine:
		deleteLine()
	case cmdMoveUp:
		moveLine(true)
	case cmdMoveDown:
		moveLine(false)
	case cmdFind, cmdReplaceBar:
		openFind()
	case cmdGotoLine:
		showQuickBar(true, app.gotoE)
	case cmdSymbols:
		symbolMenu()
	case cmdComplete:
		completeWord()
	case cmdRun:
		runCode()
	case cmdStop:
		stopJob()
	case cmdBuild:
		buildCode()
	case cmdFmt:
		if hasGo() && formatDoc(true) {
			setStatus(tr("formatted"))
		}
	case cmdVet:
		vetCode()
	case cmdTest:
		moduleCmd("TEST", "test", "-fullpath", "./...")
	case cmdBench:
		moduleCmd("BENCH", "test", "-run=^$", "-bench=.", "-benchmem", "./...")
	case cmdCover:
		moduleCmd("COVER", "test", "-fullpath", "-cover", "./...")
	case cmdTidy:
		moduleCmd("TIDY", "mod", "tidy")
	case cmdModInit:
		modInit()
	case cmdDoc:
		goDoc()
	case cmdNextError:
		nextError()
	case cmdClear:
		clearOutput()
		setStatus(tr("cleared"))
	case cmdTheme:
		app.isDark = !app.isDark
		applyTheme()
	case cmdSidebar:
		app.sidebar = !app.sidebar
		relayout()
	case cmdFullscreen:
		toggleFullscreen()
	case cmdZoomIn:
		zoom(1)
	case cmdZoomOut:
		zoom(-1)
	case cmdFormatOnSave:
		app.fmtOnSave = !app.fmtOnSave
	case cmdMenu:
		mainMenu()
	case cmdFindNext:
		findStep(false)
	case cmdFindPrev:
		findStep(true)
	case cmdReplaceOne:
		replaceOne()
	case cmdReplaceAll:
		replaceAll()
	case cmdGotoGo:
		gotoLine()
	case cmdBarClose:
		showQuickBar(false, 0)
	}
}

// preMessage klavye kisayollarini ve alt kontrol fare olaylarini yakalar.
func preMessage(m *winMsg) bool {
	focus, _, _ := pGetFocus.Call()
	inCode := focus == app.code
	ctrl, shift, alt := keyDown(vkControl), keyDown(vkShift), keyDown(vkMenu)
	x, y := int32(int16(m.LParam)), int32(int16(m.LParam>>16))

	switch m.Message {
	case wmDropFiles:
		dropFiles(m.WParam)
		return true
	case wmMouseWheel:
		if ctrl {
			if int16(m.WParam>>16) > 0 {
				zoom(1)
			} else {
				zoom(-1)
			}
			return true
		}
	case wmLButtonDown:
		if m.HWND == app.tabs {
			tabClick(x, y, false)
			return true
		}
		if m.HWND == app.gutter {
			return true
		}
	case wmLButtonDblClk:
		if m.HWND == app.tabs {
			if tabAt(x, y) < 0 {
				newDoc()
			}
			return true
		}
		if m.HWND == app.out {
			jumpFromOutput()
			return true
		}
	case wmMButtonUp:
		if m.HWND == app.tabs {
			tabClick(x, y, true)
			return true
		}
	case wmRButtonUp:
		if m.HWND == app.code {
			pSetFocus.Call(app.code)
			contextMenu()
			return true
		}
	case wmChar:
		if m.HWND == app.code {
			// Tab, Enter, Esc ve Ctrl kisayollarinin urettigi karakterleri yut
			c := m.WParam
			if c == '\t' || c == '\r' || c == 27 || c < 32 && c != 8 || c == 127 || c == ' ' && ctrl {
				return true
			}
			if c == '}' && closeBrace() {
				return true
			}
		} else if m.WParam == '\r' || m.WParam == 27 {
			return true
		}
	case wmSysKeyDown:
		if inCode && alt && (m.WParam == vkUp || m.WParam == vkDown) {
			moveLine(m.WParam == vkUp)
			return true
		}
	case wmKeyDown:
		return keyShortcut(m, focus, ctrl && !alt, shift, alt) // AltGr = Ctrl+Alt: kisayol degil
	}
	return false
}

func keyShortcut(m *winMsg, focus uintptr, ctrl, shift, alt bool) bool {
	vk := m.WParam
	inCode := focus == app.code
	run := func(id int) bool { command(id); return true }
	switch vk {
	case vkF1:
		return run(cmdDoc)
	case vkF3:
		if shift {
			return run(cmdFindPrev)
		}
		return run(cmdFindNext)
	case vkF4:
		return run(cmdNextError)
	case vkF5:
		if shift {
			return run(cmdStop)
		}
		return run(cmdRun)
	case vkF11:
		return run(cmdFullscreen)
	case vkEscape:
		if app.quickBar {
			return run(cmdBarClose)
		}
	case vkReturn:
		switch focus {
		case app.code:
			if !ctrl && !alt {
				autoIndent()
				return true
			}
		case app.find:
			if shift {
				return run(cmdFindPrev)
			}
			return run(cmdFindNext)
		case app.repl:
			return run(cmdReplaceOne)
		case app.gotoE:
			return run(cmdGotoGo)
		case app.files:
			openEntry()
			return true
		case app.input:
			sendInput()
			return true
		}
	case vkTab:
		if ctrl {
			step := 1
			if shift {
				step = len(app.docs) - 1
			}
			switchTo((app.cur + step) % len(app.docs))
			return true
		}
		if inCode {
			indentSelection(shift)
			return true
		}
	case vkInsert:
		if inCode && shift {
			return run(cmdPaste)
		}
	}
	if !ctrl {
		return false
	}
	switch vk {
	case 'N':
		return run(cmdNew)
	case 'O':
		return run(cmdOpen)
	case 'S':
		if shift {
			return run(cmdSaveAll)
		}
		return run(cmdSave)
	case 'W':
		return run(cmdCloseTab)
	case 'B':
		return run(cmdBuild)
	case 'T':
		return run(cmdTest)
	case 'L':
		return run(cmdClear)
	case 'E':
		return run(cmdSidebar)
	case 'G':
		return run(cmdGotoLine)
	case 'P':
		return run(cmdMenu)
	case 'F':
		if shift {
			return run(cmdFmt)
		}
		return run(cmdFind)
	case 'H':
		return run(cmdReplaceBar)
	case vkAdd, vkOemPlus:
		return run(cmdZoomIn)
	case vkSubtr, vkOemMin:
		return run(cmdZoomOut)
	}
	if !inCode {
		if vk == 'A' {
			send(focus, emSetSel, 0, ^uintptr(0))
			return true
		}
		return false
	}
	switch vk {
	case 'Z':
		if shift {
			return run(cmdRedo)
		}
		return run(cmdUndo)
	case 'Y':
		return run(cmdRedo)
	case 'V':
		return run(cmdPaste)
	case 'A':
		return run(cmdSelectAll)
	case 'D':
		return run(cmdDuplicate)
	case 'K':
		if shift {
			return run(cmdDeleteLine)
		}
		return true
	case 'R':
		return run(cmdSymbols)
	case vkSpace:
		return run(cmdComplete)
	case vkOem2:
		return run(cmdComment)
	case 'J', '1', '2', '5': // RichEdit'in istenmeyen bicim kisayollari
		return true
	}
	return false
}

func sendInput() {
	line := getText(app.input)
	app.mu.Lock()
	in := app.stdin
	app.mu.Unlock()
	if in == nil {
		return
	}
	setText(app.input, "")
	logLine("> " + line)
	go io.WriteString(in, line+"\n")
}

func dropFiles(hDrop uintptr) {
	count, _, _ := pDragQueryFileW.Call(hDrop, 0xFFFFFFFF, 0, 0)
	var paths []string
	for i := uintptr(0); i < count; i++ {
		buf := make([]uint16, 32768)
		pDragQueryFileW.Call(hDrop, i, ptr(&buf[0]), uintptr(len(buf)))
		paths = append(paths, syscall.UTF16ToString(buf))
	}
	pDragFinish.Call(hDrop)
	for _, p := range paths {
		if info, err := os.Stat(p); err == nil && info.IsDir() {
			setDir(p)
			continue
		}
		openPath(p)
	}
}

// ---------------------------------------------------------------------------
// Cizim: dugmeler, sekmeler, satir numaralari
// ---------------------------------------------------------------------------

func buttonLabel(id int) string {
	switch id {
	case cmdNew:
		return tr("new")
	case cmdOpen:
		return tr("open")
	case cmdSave:
		return tr("save")
	case cmdRun:
		return tr("run")
	case cmdStop:
		return tr("stop")
	case cmdBuild:
		return tr("build")
	case cmdFmt:
		return "Fmt"
	case cmdVet:
		return "Vet"
	case cmdTest:
		return tr("test")
	case cmdMenu:
		return "≡"
	case cmdTheme:
		return "◐"
	case cmdFindNext:
		return tr("next")
	case cmdFindPrev:
		return tr("prev")
	case cmdReplaceOne:
		return tr("replace")
	case cmdReplaceAll:
		return tr("all")
	case cmdGotoGo:
		return tr("go")
	case cmdBarClose:
		return "×"
	}
	return ""
}

func drawButton(dis *drawItemStruct) {
	p := &app.pal
	id := int(dis.CtlID)
	bg, fg := p.btn, p.text
	colored := map[int]uintptr{cmdRun: p.run, cmdStop: p.stop, cmdBuild: p.build, cmdFmt: p.fmtBtn, cmdVet: p.vet}
	if c, ok := colored[id]; ok {
		bg, fg = c, 0xFFFFFF
	}
	if dis.ItemState&0x4 != 0 {
		bg, fg = p.dis, p.disText
	} else if dis.ItemState&0x1 != 0 {
		bg = p.btnDown
	}
	fill(dis.HDC, dis.RcItem, p.bar)
	pen, _, _ := pCreatePen.Call(0, 1, bg)
	oldB, _, _ := pSelectObject.Call(dis.HDC, brush(bg))
	oldP, _, _ := pSelectObject.Call(dis.HDC, pen)
	r := dis.RcItem
	pRoundRect.Call(dis.HDC, uintptr(r.Left), uintptr(r.Top), uintptr(r.Right), uintptr(r.Bottom), uintptr(s(6)), uintptr(s(6)))
	pSelectObject.Call(dis.HDC, oldB)
	pSelectObject.Call(dis.HDC, oldP)
	pDeleteObject.Call(pen)
	old, _, _ := pSelectObject.Call(dis.HDC, app.fontBold)
	drawText(dis.HDC, buttonLabel(id), r, fg, dtCenter|dtVCenter|dtSingleLine)
	pSelectObject.Call(dis.HDC, old)
}

// buffered titreme olmadan cizim icin bellek DC kullanir.
func buffered(dis *drawItemStruct, draw func(hdc uintptr, r rect)) {
	r := dis.RcItem
	w, h := uintptr(r.Right), uintptr(r.Bottom)
	mem, _, _ := pCreateCompatibleDC.Call(dis.HDC)
	bmp, _, _ := pCreateCompatibleBmp.Call(dis.HDC, w, h)
	old, _, _ := pSelectObject.Call(mem, bmp)
	draw(mem, r)
	pBitBlt.Call(dis.HDC, 0, 0, w, h, mem, 0, 0, 0x00CC0020)
	pSelectObject.Call(mem, old)
	pDeleteObject.Call(bmp)
	pDeleteDC.Call(mem)
}

func drawTabs(hdc uintptr, r rect) {
	p := &app.pal
	fill(hdc, r, p.header)
	old, _, _ := pSelectObject.Call(hdc, app.fontUI)
	defer pSelectObject.Call(hdc, old)
	app.tabRects, app.tabClose = app.tabRects[:0], app.tabClose[:0]
	width := min(s(180), r.Right/int32(max(len(app.docs), 1)))
	for i, d := range app.docs {
		x := int32(i) * width
		t := rect{x, 0, x + width - 1, r.Bottom}
		c := rect{t.Right - s(22), 0, t.Right - s(2), r.Bottom}
		fg := p.muted
		if i == app.cur {
			fill(hdc, t, p.edit)
			fill(hdc, rect{t.Left, 0, t.Right, s(2)}, p.status)
			fg = p.text
		}
		name := d.title()
		if d.dirty {
			name = "● " + name
		}
		drawText(hdc, name, rect{x + s(10), 0, c.Left, r.Bottom}, fg, dtLeft|dtVCenter|dtSingleLine|dtNoPrefix|dtEndEllipsis)
		drawText(hdc, "×", c, p.muted, dtCenter|dtVCenter|dtSingleLine)
		app.tabRects = append(app.tabRects, t)
		app.tabClose = append(app.tabClose, c)
	}
}

func tabAt(x, y int32) int {
	for i, r := range app.tabRects {
		if x >= r.Left && x < r.Right && y >= r.Top && y < r.Bottom {
			return i
		}
	}
	return -1
}

func tabClick(x, y int32, middle bool) {
	i := tabAt(x, y)
	if i < 0 {
		return
	}
	if middle || x >= app.tabClose[i].Left {
		closeTab(i)
		return
	}
	switchTo(i)
	pSetFocus.Call(app.code)
}

func drawGutter(hdc uintptr, r rect) {
	p := &app.pal
	fill(hdc, r, p.gutter)
	old, _, _ := pSelectObject.Call(hdc, app.fontCode)
	defer pSelectObject.Call(hdc, old)
	d := doc()
	current := lineNumber(d.text, int(getSel().Min))
	first := int(send(app.code, emGetFirstVisibleLine, 0, 0))
	count := int(send(app.code, emGetLineCount, 0, 0))
	for i := first; i < count; i++ {
		var pt point
		send(app.code, emPosFromChar, ptr(&pt), send(app.code, emLineIndex, uintptr(i), 0))
		if pt.Y > r.Bottom {
			break
		}
		row := rect{0, pt.Y, r.Right - s(8), pt.Y + s(app.fontSize+4)}
		fg := p.gutterText
		if i+1 == current {
			fg = p.text
		}
		if d.errLines[i+1] {
			fill(hdc, rect{0, row.Top + s(2), s(4), row.Bottom - s(2)}, p.errText)
			fg = p.errText
		}
		drawText(hdc, strconv.Itoa(i+1), row, fg, dtRight|dtSingleLine)
	}
}

// ---------------------------------------------------------------------------
// Yerlesim, tema, durum cubugu
// ---------------------------------------------------------------------------

func relayout() {
	var r rect
	pGetClientRect.Call(app.main, ptr(&r))
	layout(r.Right, r.Bottom)
}

func layout(w, h int32) {
	if app.code == 0 || w <= 0 || h <= 0 {
		return
	}
	move := func(hwnd uintptr, x, y, cw, ch int32) {
		pMoveWindow.Call(hwnd, uintptr(x), uintptr(y), uintptr(max(cw, 0)), uintptr(max(ch, 0)), 1)
	}
	pad, gap := s(8), s(4)
	barH, btnH := s(44), s(28)
	y := (barH - btnH) / 2
	x := pad
	for _, b := range []struct{ id, width, extra int }{
		{cmdMenu, 34, 4}, {cmdNew, 46, 0}, {cmdOpen, 46, 0}, {cmdSave, 56, 6},
		{cmdRun, 72, 0}, {cmdStop, 58, 0}, {cmdBuild, 54, 6},
		{cmdFmt, 40, 0}, {cmdVet, 40, 0}, {cmdTest, 48, 6}, {cmdTheme, 30, 0},
	} {
		move(app.buttons[b.id], x, y, s(b.width), btnH)
		x += s(b.width) + gap + s(b.extra)
	}
	move(app.lang_, x, y+s(2), s(52), s(200))
	x += s(52) + s(8)
	targetW := s(112)
	nameW := min(max(w-x-targetW-pad-s(6), s(60)), s(220))
	move(app.name, w-pad-targetW-s(6)-nameW, y+s(4), nameW, btnH-s(8))
	move(app.target, w-pad-targetW, y+s(2), targetW, s(200))

	cur := barH
	if app.quickBar {
		qx, qy, qh := pad, cur+s(4), s(24)
		put := func(hwnd uintptr, width int) {
			move(hwnd, qx, qy, s(width), qh)
			qx += s(width) + s(5)
		}
		put(app.lblFind, 48)
		put(app.find, 150)
		put(app.buttons[cmdFindPrev], 54)
		put(app.buttons[cmdFindNext], 58)
		put(app.lblRepl, 52)
		put(app.repl, 130)
		put(app.buttons[cmdReplaceOne], 66)
		put(app.buttons[cmdReplaceAll], 56)
		put(app.lblGoto, 42)
		put(app.gotoE, 50)
		put(app.buttons[cmdGotoGo], 36)
		move(app.buttons[cmdBarClose], w-s(34), qy, s(26), qh)
		cur += s(32)
	}

	side := int32(0)
	if app.sidebar {
		side = s(190)
		pShowWindow.Call(app.files, 5)
	} else {
		pShowWindow.Call(app.files, 0)
	}
	tabH, hdrH, statH, splitH := s(28), s(28), s(24), s(5)
	gutterW := s(app.fontSize*3 + 14)
	outH := max(int32(float64(h)*app.outRatio), s(120))
	outH = min(outH, h-cur-statH-tabH-s(120))
	editH := h - cur - tabH - splitH - outH - statH

	move(app.files, 0, cur, side, tabH+editH)
	move(app.tabs, side, cur, w-side, tabH)
	move(app.gutter, side, cur+tabH, gutterW, editH)
	move(app.code, side+gutterW, cur+tabH, w-side-gutterW, editH)

	app.splitY = cur + tabH + editH
	oy := app.splitY + splitH
	// cikti basligi: etiket | Args | Input
	argW, inW := min(s(200), w/5), min(s(240), w/4)
	right := w - pad
	move(app.input, right-inW, oy+s(3), inW, hdrH-s(6))
	move(app.lblInput, right-inW-s(66), oy, s(62), hdrH)
	right -= inW + s(74)
	move(app.args, right-argW, oy+s(3), argW, hdrH-s(6))
	move(app.lblArgs, right-argW-s(70), oy, s(66), hdrH)
	move(app.outHeader, 0, oy, right-argW-s(72), hdrH)
	move(app.out, 0, oy+hdrH, w, outH-hdrH)
	move(app.status, 0, h-statH, w, statH)
	app.needHL = true
	app.gutterSig = ""
	pInvalidateRect.Call(app.main, 0, 1)
}

func applyTheme() {
	if app.isDark {
		app.pal = darkPal
	} else {
		app.pal = lightPal
	}
	val := int32(0)
	theme := "Explorer"
	if app.isDark {
		val, theme = 1, "DarkMode_Explorer"
	}
	pDwmSetWindowAttribute.Call(app.main, 20, ptr(&val), 4)
	for _, h := range []uintptr{app.code, app.out, app.files} {
		pSetWindowTheme.Call(h, ptr(u16(theme)), 0)
	}
	styleEditor()
	app.gutterSig = ""
	pRedrawWindow.Call(app.main, 0, 0, 0x0001|0x0004|0x0080|0x0400)
}

func applyLanguage() {
	for h, key := range map[uintptr]string{app.lblFind: "lblFind", app.lblRepl: "lblRepl", app.lblGoto: "lblLine", app.lblArgs: "lblArgs", app.lblInput: "lblInput"} {
		setText(h, tr(key))
	}
	setText(app.outHeader, "  "+tr("output"))
	setStatus(tr("ready"))
	pRedrawWindow.Call(app.main, 0, 0, 0x0001|0x0004|0x0080)
}

func makeCodeFont() {
	if app.fontCode != 0 {
		pDeleteObject.Call(app.fontCode)
	}
	app.fontCode = makeFont(app.fontSize, 400, "Consolas")
}

func zoom(delta int) {
	app.fontSize = min(max(app.fontSize+delta, 11), 32)
	makeCodeFont()
	send(app.out, wmSetFont, app.fontCode, 1)
	styleEditor()
	relayout()
	setStatus(fmt.Sprintf("%dpx", app.fontSize))
}

func toggleFullscreen() {
	const gwlStyle = ^uintptr(15) // -16
	if !app.fullscreen {
		pGetWindowRect.Call(app.main, ptr(&app.savedRect))
		app.savedStyle, _, _ = pGetWindowLongPtrW.Call(app.main, gwlStyle)
		pSetWindowLongPtrW.Call(app.main, gwlStyle, app.savedStyle&^uintptr(wsCaption|wsThickFrame))
		w, _, _ := pGetSystemMetrics.Call(0)
		h, _, _ := pGetSystemMetrics.Call(1)
		pSetWindowPos.Call(app.main, 0, 0, 0, w, h, 0x0220)
	} else {
		pSetWindowLongPtrW.Call(app.main, gwlStyle, app.savedStyle)
		r := app.savedRect
		pSetWindowPos.Call(app.main, 0, uintptr(r.Left), uintptr(r.Top), uintptr(r.Right-r.Left), uintptr(r.Bottom-r.Top), 0x0220)
	}
	app.fullscreen = !app.fullscreen
}

func setStatus(msg string) {
	app.statusMsg = msg
	refreshStatus()
}

func refreshStatus() {
	if len(app.docs) == 0 {
		return
	}
	d := doc()
	sel := getSel()
	p := min(int(sel.Min), len(d.text))
	text := fmt.Sprintf("  %s   |   Ln %d, Col %d", app.statusMsg, lineNumber(d.text, p), p-lineStart(d.text, p)+1)
	if sel.Max > sel.Min {
		text += fmt.Sprintf("  (%d)", sel.Max-sel.Min)
	}
	eol := "LF"
	if d.crlf {
		eol = "CRLF"
	}
	text += "   |   UTF-8 " + eol
	if d.path != "" {
		text += "   |   " + d.path
	}
	text += "   |   F5: Run   Ctrl+P: Menu"
	if text != app.lastStatus {
		app.lastStatus = text
		setText(app.status, text)
	}
}

func tick() {
	flushOutput()
	if len(app.docs) == 0 {
		return
	}
	first := int(send(app.code, emGetFirstVisibleLine, 0, 0))
	if app.needHL || first != app.hlFirst {
		highlight()
	}
	var sc point
	send(app.code, emGetScrollPos, 0, ptr(&sc))
	sel := getSel()
	sig := fmt.Sprint(sc.Y, sel.Min, len(doc().text), app.cur)
	if sig != app.gutterSig {
		app.gutterSig = sig
		invalidate(app.gutter)
	}
	refreshStatus()
}

// ---------------------------------------------------------------------------
// Ayarlar (%AppData%\GoIDEStudio\settings.json)
// ---------------------------------------------------------------------------

type settings struct {
	Lang, FontSize, Target, Current int
	Light, NoFormatOnSave, NoSide   bool
	Dir, Name, Args                 string
	Files                           []string
}

func settingsPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "GoIDEStudio", "settings.json")
}

func loadSettings() (st settings) {
	if data, err := os.ReadFile(settingsPath()); err == nil {
		_ = json.Unmarshal(data, &st)
	}
	return
}

func saveSettings() {
	p := settingsPath()
	if p == "" {
		return
	}
	st := settings{Lang: app.lang, FontSize: app.fontSize, Light: !app.isDark, NoFormatOnSave: !app.fmtOnSave, NoSide: !app.sidebar,
		Dir: app.dir, Name: getText(app.name), Args: getText(app.args), Target: int(int32(send(app.target, cbGetCurSel, 0, 0)))}
	for i, d := range app.docs {
		if d.path != "" {
			if i == app.cur {
				st.Current = len(st.Files)
			}
			st.Files = append(st.Files, d.path)
		}
	}
	data, _ := json.MarshalIndent(st, "", "  ")
	if os.MkdirAll(filepath.Dir(p), 0755) == nil {
		_ = os.WriteFile(p, data, 0644)
	}
}

// ---------------------------------------------------------------------------
// Pencere
// ---------------------------------------------------------------------------

func wndProc(hwnd uintptr, m uint32, wParam, lParam uintptr) uintptr {
	p := &app.pal
	switch m {
	case wmGetMinMaxInfo:
		mmi := (*minMaxInfo)(unsafe.Pointer(lParam))
		mmi.MinTrackSize = point{s(940), s(520)}
		return 0
	case wmSize:
		layout(int32(lParam&0xFFFF), int32(lParam>>16&0xFFFF))
		return 0
	case wmActivateApp:
		if wParam != 0 && len(app.docs) > 0 {
			post(checkExternalChanges)
		}
	case wmClose:
		for i := range app.docs {
			if !confirmClose(i) {
				return 0
			}
		}
		saveSettings()
		if app.cancel != nil {
			app.cancel() // job object calisan programi da kapatir
		}
		pDestroyWindow.Call(hwnd)
		return 0
	case wmDestroy:
		pKillTimer.Call(hwnd, 1)
		pPostQuitMessage.Call(0)
		return 0
	case wmSetCursor:
		if app.dragging {
			return 1
		}
	case wmLButtonDown, wmMouseMove:
		y := int32(int16(lParam >> 16))
		near := y >= app.splitY-s(3) && y <= app.splitY+s(8)
		if near || app.dragging {
			cur, _, _ := pLoadCursorW.Call(0, idcSizeNS)
			pSetCursor.Call(cur)
		}
		if m == wmLButtonDown && near {
			app.dragging = true
			pSetCapture.Call(hwnd)
		} else if m == wmMouseMove && app.dragging {
			var r rect
			pGetClientRect.Call(hwnd, ptr(&r))
			if r.Bottom > 200 {
				app.outRatio = min(max(float64(r.Bottom-y)/float64(r.Bottom), 0.14), 0.72)
				layout(r.Right, r.Bottom)
			}
		}
	case wmLButtonUp:
		if app.dragging {
			app.dragging = false
			pReleaseCapture.Call()
		}
	case wmDrawItem:
		dis := (*drawItemStruct)(unsafe.Pointer(lParam))
		switch dis.CtlID {
		case idTabs:
			buffered(dis, drawTabs)
		case idGutter:
			if len(app.docs) > 0 {
				buffered(dis, drawGutter)
			}
		default:
			drawButton(dis)
		}
		return 1
	case wmTimer:
		tick()
		return 0
	case wmAppCall:
		app.mu.Lock()
		calls := app.calls
		app.calls = nil
		app.mu.Unlock()
		flushOutput()
		for _, fn := range calls {
			fn()
		}
		return 0
	case wmCommand:
		id, code := int(wParam&0xFFFF), int(wParam>>16&0xFFFF)
		switch {
		case id == idCode:
			if code == enChange {
				onTextChanged()
			}
		case id == idLang:
			if code == cbnSelChange {
				app.lang = max(int(int32(send(app.lang_, cbGetCurSel, 0, 0))), 0)
				applyLanguage()
			}
			if code == cbnCloseUp {
				pSetFocus.Call(app.code)
			}
		case id == idTarget:
			if code == cbnCloseUp {
				pSetFocus.Call(app.code)
			}
		case id == idFiles:
			if code == lbnDblClk {
				openEntry()
			}
		case id >= cmdNew && lParam != 0 && code == 0:
			command(id)
		}
		return 0
	case wmCtlColorEdit, wmCtlColorListBx:
		bg, fg := p.header, p.text
		switch lParam {
		case app.files:
			bg = p.gutter
		case app.find, app.repl, app.gotoE, app.name, app.args, app.input:
			bg = p.btn
		}
		pSetTextColor.Call(wParam, fg)
		pSetBkColor.Call(wParam, bg)
		return brush(bg)
	case wmCtlColorStatic:
		bg, fg := p.bar, p.text
		switch lParam {
		case app.status:
			bg, fg = p.status, 0xFFFFFF
		case app.outHeader, app.lblArgs, app.lblInput:
			bg, fg = p.header, p.muted
		case app.out: // salt okunur EDIT bu mesaji gonderir
			bg, fg = p.out, p.outText
		}
		pSetTextColor.Call(wParam, fg)
		pSetBkColor.Call(wParam, bg)
		return brush(bg)
	case 0x0014: // WM_ERASEBKGND
		var r rect
		pGetClientRect.Call(hwnd, ptr(&r))
		fill(wParam, r, p.bar)
		if app.code != 0 {
			fill(wParam, rect{0, app.splitY, r.Right, app.splitY + s(5)}, p.split)
			fill(wParam, rect{0, app.splitY + s(5), r.Right, app.splitY + s(33)}, p.header)
		}
		return 1
	}
	r, _, _ := pDefWindowProcW.Call(hwnd, uintptr(m), wParam, lParam)
	return r
}

func child(class, text string, style uint32, id int) uintptr {
	hInst, _, _ := pGetModuleHandleW.Call(0)
	h, _, _ := pCreateWindowExW.Call(0, ptr(u16(class)), ptr(u16(text)), uintptr(style|wsChild|wsVisible),
		0, 0, 10, 10, app.main, uintptr(id), hInst, 0)
	send(h, wmSetFont, app.fontUI, 1)
	return h
}

func combo(id int, options ...string) uintptr {
	h := child("COMBOBOX", "", wsTabStop|wsVScroll|cbsDropDownList|cbsHasStrings, id)
	for _, o := range options {
		send(h, cbAddString, 0, ptr(u16(o)))
	}
	send(h, cbSetCurSel, 0, 0)
	return h
}

func createControls(st settings) {
	for _, id := range []int{cmdMenu, cmdNew, cmdOpen, cmdSave, cmdRun, cmdStop, cmdBuild, cmdFmt, cmdVet, cmdTest, cmdTheme,
		cmdFindPrev, cmdFindNext, cmdReplaceOne, cmdReplaceAll, cmdGotoGo, cmdBarClose} {
		app.buttons[id] = child("BUTTON", "", wsTabStop|bsOwnerDraw, id)
	}
	app.lang_ = combo(idLang, "EN", "RU", "TR", "TK")
	send(app.lang_, cbSetCurSel, uintptr(app.lang), 0)
	app.target = combo(idTarget, "Win Console", "Win GUI", "Linux amd64", "Linux arm64")
	send(app.target, cbSetCurSel, uintptr(min(max(st.Target, 0), 3)), 0)
	name := st.Name
	if name == "" {
		name = "app.exe"
	}
	app.name = child("EDIT", name, wsTabStop|esAutoHScroll, idName)
	app.args = child("EDIT", st.Args, wsTabStop|esAutoHScroll, idArgs)
	app.input = child("EDIT", "", wsTabStop|esAutoHScroll, idInput)
	app.find = child("EDIT", "", wsTabStop|esAutoHScroll, idFind)
	app.repl = child("EDIT", "", wsTabStop|esAutoHScroll, idReplace)
	app.gotoE = child("EDIT", "", wsTabStop|esAutoHScroll, idGoto)
	app.lblArgs = child("STATIC", "", ssCenterImage, idLblArgs)
	app.lblInput = child("STATIC", "", ssCenterImage, idLblInput)
	app.lblFind = child("STATIC", "", ssCenterImage, idLblFind)
	app.lblRepl = child("STATIC", "", ssCenterImage, idLblReplace)
	app.lblGoto = child("STATIC", "", ssCenterImage, idLblGoto)
	app.outHeader = child("STATIC", "", ssCenterImage, idOutHeader)
	app.status = child("STATIC", "", ssCenterImage|0x0080 /* SS_NOPREFIX */, idStatus)
	app.files = child("LISTBOX", "", wsTabStop|wsVScroll|lbsNotify|lbsNoIntegralH, idFiles)
	app.tabs = child("STATIC", "", ssOwnerDraw|0x0100 /* SS_NOTIFY */, idTabs)
	app.gutter = child("STATIC", "", ssOwnerDraw, idGutter)
	app.code = child("RICHEDIT50W", "", wsTabStop|wsVScroll|wsHScroll|esMultiLine|esAutoVScroll|esAutoHScroll|esWantReturn|esNoHideSel|esDisableNoScroll, idCode)
	app.out = child("EDIT", "", wsTabStop|wsVScroll|esMultiLine|esAutoVScroll|esReadOnly, idOut)

	send(app.code, emExLimitText, 0, 8<<20)
	send(app.code, emSetUndoLimit, 0, 0) // kendi cok adimli geri alma yiginimiz var
	send(app.code, emSetTargetDevice, 0, 1)
	// RichEdit'in otomatik yazi tipi degistirmesini kapat
	send(app.code, emSetLangOptions, 0, send(app.code, emGetLangOptions, 0, 0)&^uintptr(0x0002))
	send(app.code, emSetMargins, 3, uintptr(s(6))|uintptr(s(6))<<16)
	send(app.out, emSetMargins, 3, uintptr(s(8))|uintptr(s(8))<<16)
	send(app.out, emLimitText, 1<<20, 0)
	send(app.out, wmSetFont, app.fontCode, 1)
	pDragAcceptFiles.Call(app.code, 1)
	for _, h := range quickControls() {
		pShowWindow.Call(h, 0)
	}
}

func main() {
	runtime.LockOSThread()
	pSetProcessDPIAware.Call()
	if err := syscall.NewLazyDLL("msftedit.dll").Load(); err != nil {
		pMessageBoxW.Call(0, ptr(u16(err.Error())), ptr(u16(appName)), mbIconError)
		return
	}
	hdc, _, _ := pGetDC.Call(0)
	if v, _, _ := pGetDeviceCaps.Call(hdc, 90); v != 0 {
		app.dpi = int(v)
	}
	pReleaseDC.Call(0, hdc)

	st := loadSettings()
	app.lang = min(max(st.Lang, 0), 3)
	if st.FontSize >= 11 && st.FontSize <= 32 {
		app.fontSize = st.FontSize
	}
	app.isDark, app.fmtOnSave, app.sidebar = !st.Light, !st.NoFormatOnSave, !st.NoSide
	app.fontUI = makeFont(13, 400, "Segoe UI")
	app.fontBold = makeFont(13, 600, "Segoe UI")
	makeCodeFont()

	hInst, _, _ := pGetModuleHandleW.Call(0)
	cursor, _, _ := pLoadCursorW.Call(0, idcArrow)
	icon, _, _ := pLoadIconW.Call(0, 32512)
	class := u16("GoIDEStudioClass")
	wc := wndClassExW{LpfnWndProc: syscall.NewCallback(wndProc), HInstance: hInst, HCursor: cursor, HIcon: icon, LpszClassName: class}
	wc.CbSize = uint32(unsafe.Sizeof(wc))
	pRegisterClassExW.Call(ptr(&wc))
	app.main, _, _ = pCreateWindowExW.Call(wsExAcceptFiles, ptr(class), ptr(u16(appName)),
		wsOverlappedWin|wsClipChildren, 60, 40, uintptr(s(1260)), uintptr(s(780)), 0, 0, hInst, 0)
	if app.main == 0 {
		return
	}
	createControls(st)
	setBusy(false)
	if !app.isDark {
		app.pal = lightPal
	}

	// calisma klasoru: kayitli klasor, yoksa baslatildigi klasor
	cwd, _ := os.Getwd()
	if info, err := os.Stat(st.Dir); err == nil && info.IsDir() {
		cwd = st.Dir
	}
	setDir(cwd)
	current := ""
	for i, f := range st.Files {
		if d, err := readDoc(f); err == nil {
			addDoc(d)
			if i == st.Current {
				current = f
			}
		}
	}
	if current != "" {
		openPath(current)
		setDir(cwd)
	}
	for _, f := range os.Args[1:] {
		openPath(f)
	}
	if len(app.docs) == 0 {
		newDoc()
	}
	applyTheme()
	applyLanguage()
	relayout()
	pShowWindow.Call(app.main, 5)
	pSetFocus.Call(app.code)
	pSetTimer.Call(app.main, 1, 40, 0)

	var m winMsg
	for {
		r, _, _ := pGetMessageW.Call(ptr(&m), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		if preMessage(&m) {
			continue
		}
		pTranslateMessage.Call(ptr(&m))
		pDispatchMessageW.Call(ptr(&m))
	}
}
