//go:build linux

package main

import (
	"bytes"
	"fmt"
	"image"
	_ "image/png"
	"log"
	"os"
	"os/exec"
	"os/signal"
	"runtime/debug"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/godbus/dbus/v5/introspect"
	"github.com/godbus/dbus/v5/prop"
	linzoneapp "github.com/patyhank/linzone-hub/internal/app"
)

const (
	sniItemPath      = dbus.ObjectPath("/StatusNotifierItem")
	sniMenuPath      = dbus.ObjectPath("/StatusNotifierMenu")
	sniItemIface     = "org.kde.StatusNotifierItem"
	sniMenuIface     = "com.canonical.dbusmenu"
	sniWatcherName   = "org.kde.StatusNotifierWatcher"
	sniWatcherPath   = dbus.ObjectPath("/StatusNotifierWatcher")
	trayControlName  = "dev.patyhank.LinzoneHub.Tray"
	trayControlPath  = dbus.ObjectPath("/Control")
	trayControlIface = "dev.patyhank.LinzoneHub.Tray"
	trayPollInterval = 25 * time.Second
)

const (
	menuIDRoot       int32 = 0
	menuIDStatus     int32 = 1
	menuIDToggle     int32 = 2
	menuIDRefresh    int32 = 3
	menuIDSeparator1 int32 = 4
	menuIDSeparator2 int32 = 5
	menuIDQuit       int32 = 6
)

type sniPX struct {
	W   int32
	H   int32
	Pix []byte
}

type sniToolTip struct {
	V0 string
	V1 []sniPX
	V2 string
	V3 string
}

type dbusMenuLayout struct {
	V0 int32
	V1 map[string]dbus.Variant
	V2 []dbus.Variant
}

type dbusMenuGroupProp struct {
	V0 int32
	V1 map[string]dbus.Variant
}

type dbusMenuEvent struct {
	V0 int32
	V1 string
	V2 dbus.Variant
	V3 uint32
}

type trayStrings struct {
	readingStatus       string
	readingTooltip      string
	noDeviceTitle       string
	noDeviceDesc        string
	noDeviceMenu        string
	leftShort           string
	rightShort          string
	caseShort           string
	leftLabel           string
	rightLabel          string
	caseLabel           string
	batteryLabel        string
	sleepingDesc        string
	sleepingShort       string
	cachedNote          string
	noReadShort         string
	noHeadsetReplyDesc  string
	toggleWindowLabel   string
	refreshBatteryLabel string
	quitLabel           string
}

func detectTrayStrings() trayStrings {
	locale := ""
	for _, env := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if v := strings.TrimSpace(os.Getenv(env)); v != "" {
			locale = strings.ToLower(v)
			break
		}
	}
	switch {
	case strings.HasPrefix(locale, "es"):
		return trayStrings{
			readingStatus:       "Batería: leyendo...",
			readingTooltip:      "Leyendo estado de la batería...",
			noDeviceTitle:       "LINZONE Hub — sin dispositivo",
			noDeviceDesc:        "No se detectó ningún dispositivo Sony INZONE conectado.",
			noDeviceMenu:        "Sin dispositivo conectado",
			leftShort:           "Izq",
			rightShort:          "Der",
			caseShort:           "Estuche",
			leftLabel:           "Izquierdo",
			rightLabel:          "Derecho",
			caseLabel:           "Estuche",
			batteryLabel:        "Batería",
			sleepingDesc:        "Auriculares en suspensión o fuera de alcance del dongle.",
			sleepingShort:       "sin lectura (en suspensión)",
			cachedNote:          "\n(última lectura en caché del kernel)",
			noReadShort:         "sin lectura",
			noHeadsetReplyDesc:  "Sin respuesta de batería del dispositivo.",
			toggleWindowLabel:   "Mostrar / Ocultar ventana",
			refreshBatteryLabel: "Actualizar batería",
			quitLabel:           "Salir",
		}
	case strings.HasPrefix(locale, "pt"):
		return trayStrings{
			readingStatus:       "Bateria: lendo...",
			readingTooltip:      "Lendo status da bateria...",
			noDeviceTitle:       "LINZONE Hub — sem dispositivo",
			noDeviceDesc:        "Nenhum dispositivo Sony INZONE conectado detectado.",
			noDeviceMenu:        "Nenhum dispositivo conectado",
			leftShort:           "Esq",
			rightShort:          "Dir",
			caseShort:           "Estojo",
			leftLabel:           "Esquerdo",
			rightLabel:          "Direito",
			caseLabel:           "Estojo",
			batteryLabel:        "Bateria",
			sleepingDesc:        "Fones em suspensão ou fora do alcance do dongle.",
			sleepingShort:       "sem leitura (em suspensão)",
			cachedNote:          "\n(última leitura em cache do kernel)",
			noReadShort:         "sem leitura",
			noHeadsetReplyDesc:  "Sem resposta de bateria do dispositivo.",
			toggleWindowLabel:   "Mostrar / Ocultar janela",
			refreshBatteryLabel: "Atualizar bateria",
			quitLabel:           "Sair",
		}
	case strings.HasPrefix(locale, "fr"):
		return trayStrings{
			readingStatus:       "Batterie : lecture...",
			readingTooltip:      "Lecture de l’état de la batterie...",
			noDeviceTitle:       "LINZONE Hub — aucun appareil",
			noDeviceDesc:        "Aucun appareil Sony INZONE connecté détecté.",
			noDeviceMenu:        "Aucun appareil connecté",
			leftShort:           "G",
			rightShort:          "D",
			caseShort:           "Boîtier",
			leftLabel:           "Gauche",
			rightLabel:          "Droite",
			caseLabel:           "Boîtier",
			batteryLabel:        "Batterie",
			sleepingDesc:        "Écouteurs en veille ou hors de portée du dongle.",
			sleepingShort:       "non lu (en veille)",
			cachedNote:          "\n(dernière lecture en cache du noyau)",
			noReadShort:         "non lu",
			noHeadsetReplyDesc:  "Aucune réponse de batterie de l’appareil.",
			toggleWindowLabel:   "Afficher / Masquer la fenêtre",
			refreshBatteryLabel: "Actualiser la batterie",
			quitLabel:           "Quitter",
		}
	case strings.HasPrefix(locale, "de"):
		return trayStrings{
			readingStatus:       "Akku: wird gelesen...",
			readingTooltip:      "Akkustatus wird gelesen...",
			noDeviceTitle:       "LINZONE Hub — kein Gerät",
			noDeviceDesc:        "Kein verbundenes Sony INZONE-Gerät erkannt.",
			noDeviceMenu:        "Kein Gerät verbunden",
			leftShort:           "L",
			rightShort:          "R",
			caseShort:           "Case",
			leftLabel:           "Links",
			rightLabel:          "Rechts",
			caseLabel:           "Case",
			batteryLabel:        "Akku",
			sleepingDesc:        "Ohrhörer im Ruhemodus oder außer Reichweite.",
			sleepingShort:       "keine Daten (Ruhemodus)",
			cachedNote:          "\n(letzter zwischengespeicherter Kernel-Wert)",
			noReadShort:         "keine Daten",
			noHeadsetReplyDesc:  "Keine Akku-Antwort vom Gerät.",
			toggleWindowLabel:   "Fenster anzeigen / ausblenden",
			refreshBatteryLabel: "Akku aktualisieren",
			quitLabel:           "Beenden",
		}
	case strings.HasPrefix(locale, "ja"):
		return trayStrings{
			readingStatus:       "バッテリー: 読み込み中...",
			readingTooltip:      "バッテリー状態を読み込み中...",
			noDeviceTitle:       "LINZONE Hub — デバイスなし",
			noDeviceDesc:        "接続された Sony INZONE デバイスが見つかりません。",
			noDeviceMenu:        "接続されたデバイスなし",
			leftShort:           "左",
			rightShort:          "右",
			caseShort:           "ケース",
			leftLabel:           "左",
			rightLabel:          "右",
			caseLabel:           "ケース",
			batteryLabel:        "バッテリー",
			sleepingDesc:        "イヤホンはスリープ中または範囲外です。",
			sleepingShort:       "取得不可（スリープ中）",
			cachedNote:          "\n（カーネルキャッシュの最終値）",
			noReadShort:         "取得不可",
			noHeadsetReplyDesc:  "デバイスからバッテリー応答がありません。",
			toggleWindowLabel:   "ウィンドウを表示 / 非表示",
			refreshBatteryLabel: "バッテリーを更新",
			quitLabel:           "終了",
		}
	case strings.HasPrefix(locale, "pl"):
		return trayStrings{
			readingStatus:       "Bateria: odczytywanie...",
			readingTooltip:      "Odczytywanie stanu baterii...",
			noDeviceTitle:       "LINZONE Hub — brak urządzenia",
			noDeviceDesc:        "Nie wykryto podłączonych słuchawek INZONE.",
			noDeviceMenu:        "Brak podłączonego urządzenia",
			leftShort:           "L",
			rightShort:          "P",
			caseShort:           "Etui",
			leftLabel:           "Lewa",
			rightLabel:          "Prawa",
			caseLabel:           "Etui",
			batteryLabel:        "Bateria",
			sleepingDesc:        "Słuchawki uśpione lub poza zasięgiem dongla.",
			sleepingShort:       "brak odczytu (uśpione)",
			cachedNote:          "\n(ostatni znany odczyt z jądra)",
			noReadShort:         "brak odczytu",
			noHeadsetReplyDesc:  "Brak odpowiedzi baterii z urządzenia.",
			toggleWindowLabel:   "Pokaż / Ukryj okno",
			refreshBatteryLabel: "Odśwież baterię",
			quitLabel:           "Zakończ",
		}
	case strings.HasPrefix(locale, "zh"):
		return trayStrings{
			readingStatus:       "電量：讀取中...",
			readingTooltip:      "正在讀取電池狀態...",
			noDeviceTitle:       "LINZONE Hub — 未連接裝置",
			noDeviceDesc:        "未偵測到支援的 INZONE 裝置。",
			noDeviceMenu:        "未連接裝置",
			leftShort:           "L",
			rightShort:          "R",
			caseShort:           "充電盒",
			leftLabel:           "左耳",
			rightLabel:          "右耳",
			caseLabel:           "充電盒",
			batteryLabel:        "電量",
			sleepingDesc:        "耳機已休眠或不在接收器範圍內。",
			sleepingShort:       "無法讀取（休眠中）",
			cachedNote:          "\n（核心快取的最後讀值）",
			noReadShort:         "無法讀取",
			noHeadsetReplyDesc:  "裝置未回傳電量資訊。",
			toggleWindowLabel:   "顯示 / 隱藏視窗",
			refreshBatteryLabel: "重新讀取電量",
			quitLabel:           "結束",
		}
	default:
		return trayStrings{
			readingStatus:       "Battery: reading...",
			readingTooltip:      "Reading battery status...",
			noDeviceTitle:       "LINZONE Hub — no device",
			noDeviceDesc:        "No connected Sony INZONE device detected.",
			noDeviceMenu:        "No connected device",
			leftShort:           "L",
			rightShort:          "R",
			caseShort:           "Case",
			leftLabel:           "Left",
			rightLabel:          "Right",
			caseLabel:           "Case",
			batteryLabel:        "Battery",
			sleepingDesc:        "Earbuds are sleeping or out of dongle range.",
			sleepingShort:       "unavailable (sleeping)",
			cachedNote:          "\n(last known kernel reading)",
			noReadShort:         "unavailable",
			noHeadsetReplyDesc:  "No battery response from device.",
			toggleWindowLabel:   "Show / Hide window",
			refreshBatteryLabel: "Refresh battery",
			quitLabel:           "Quit",
		}
	}
}

type linuxTray struct {
	service  *linzoneapp.Service
	onToggle func()
	onQuit   func()
	strings  trayStrings

	conn      *dbus.Conn
	props     *prop.Properties
	menuProps *prop.Properties
	iconPix   []sniPX

	mu          sync.RWMutex
	title       string
	tooltip     sniToolTip
	statusLabel string
	menuRev     uint32

	refreshCh chan struct{}
	stopOnce  sync.Once
	stopCh    chan struct{}
	stopped   atomic.Bool
}

type trayControl struct {
	onShow   func()
	onToggle func()
	onQuit   func()
}

func (c *trayControl) ShowWindow() *dbus.Error {
	if c.onShow != nil {
		go c.onShow()
	}
	return nil
}

func (c *trayControl) ToggleWindow() *dbus.Error {
	if c.onToggle != nil {
		go c.onToggle()
	}
	return nil
}

func (c *trayControl) Quit() *dbus.Error {
	if c.onQuit != nil {
		go c.onQuit()
	}
	return nil
}

// runTrayHost runs a lightweight, pure-Go system tray host on Linux without
// initializing GTK4 or WebKitGTK. The GUI window is spawned on demand as a
// short-lived child process (--window-only), so closing the window reclaims
// 100% of WebKitGTK/GPU memory back to the OS.
func runTrayHost(startInTray bool, iconPNG []byte) bool {
	// Keep Go heap compact while sitting in the background.
	debug.SetGCPercent(25)
	debug.SetMemoryLimit(32 << 20)

	ctrlConn, err := dbus.ConnectSessionBus()
	if err != nil {
		log.Printf("session D-Bus unavailable, falling back to direct GUI: %v", err)
		return false
	}
	defer func() { _ = ctrlConn.Close() }()

	reply, err := ctrlConn.RequestName(trayControlName, dbus.NameFlagDoNotQueue)
	if err != nil {
		log.Printf("failed to claim %s, falling back to direct GUI: %v", trayControlName, err)
		return false
	}
	if reply == dbus.RequestNameReplyExists {
		if !startInTray {
			obj := ctrlConn.Object(trayControlName, trayControlPath)
			_ = obj.Call(trayControlIface+".ShowWindow", 0).Err
		}
		return true
	}

	exePath, err := os.Executable()
	if err != nil {
		log.Printf("os.Executable failed, falling back to direct GUI: %v", err)
		return false
	}

	var (
		guiMu  sync.Mutex
		guiCmd *exec.Cmd
		tray   *linuxTray
	)

	showGUI := func() {
		guiMu.Lock()
		if guiCmd != nil {
			guiMu.Unlock()
			return
		}
		cmd := exec.Command(exePath, "--window-only")
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Start(); err != nil {
			guiMu.Unlock()
			log.Printf("failed to launch GUI window: %v", err)
			return
		}
		guiCmd = cmd
		guiMu.Unlock()

		go func() {
			_ = cmd.Wait()
			guiMu.Lock()
			if guiCmd == cmd {
				guiCmd = nil
			}
			guiMu.Unlock()
			if tray != nil {
				tray.TriggerRefresh()
			}
		}()
	}

	closeGUI := func() {
		guiMu.Lock()
		cmd := guiCmd
		guiMu.Unlock()
		if cmd != nil && cmd.Process != nil {
			_ = cmd.Process.Signal(syscall.SIGTERM)
		}
	}

	toggleGUI := func() {
		guiMu.Lock()
		running := guiCmd != nil
		guiMu.Unlock()
		if running {
			closeGUI()
			return
		}
		showGUI()
	}

	doneCh := make(chan struct{})
	var quitOnce sync.Once
	quitHost := func() {
		quitOnce.Do(func() {
			closeGUI()
			close(doneCh)
		})
	}

	ctrl := &trayControl{
		onShow:   showGUI,
		onToggle: toggleGUI,
		onQuit:   quitHost,
	}
	if err := ctrlConn.Export(ctrl, trayControlPath, trayControlIface); err != nil {
		log.Printf("failed to export tray control: %v", err)
	}

	service := linzoneapp.NewService()
	tray = startTray(service, iconPNG, toggleGUI, quitHost)
	defer tray.Stop()

	sigCh := make(chan os.Signal, 2)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(sigCh)
	go func() {
		select {
		case <-sigCh:
			quitHost()
		case <-doneCh:
		}
	}()

	if !startInTray {
		showGUI()
	}

	<-doneCh
	return true
}

func startTray(service *linzoneapp.Service, iconPNG []byte, onToggle func(), onQuit func()) *linuxTray {
	strs := detectTrayStrings()
	t := &linuxTray{
		service:     service,
		onToggle:    onToggle,
		onQuit:      onQuit,
		strings:     strs,
		title:       "LINZONE Hub",
		statusLabel: strs.readingStatus,
		tooltip: sniToolTip{
			V1: []sniPX{},
			V2: "LINZONE Hub",
			V3: strs.readingTooltip,
		},
		menuRev:   1,
		refreshCh: make(chan struct{}, 1),
		stopCh:    make(chan struct{}),
	}

	if px, err := pngBytesToSNI(iconPNG); err == nil {
		t.iconPix = []sniPX{px}
	} else {
		t.iconPix = []sniPX{}
	}

	if err := t.initDBus(); err != nil {
		log.Printf("tray init failed: %v", err)
		return t
	}

	go t.pollLoop()
	return t
}

func (t *linuxTray) Stop() {
	t.stopOnce.Do(func() {
		t.stopped.Store(true)
		close(t.stopCh)
		if t.conn != nil {
			_ = t.conn.Close()
		}
	})
}

func (t *linuxTray) TriggerRefresh() {
	select {
	case t.refreshCh <- struct{}{}:
	default:
	}
}

func (t *linuxTray) initDBus() error {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return err
	}
	t.conn = conn

	if err := conn.Export(t, sniItemPath, sniItemIface); err != nil {
		return err
	}
	if err := conn.Export(t, sniMenuPath, sniMenuIface); err != nil {
		return err
	}

	t.mu.RLock()
	titleCopy := t.title
	tooltipCopy := t.tooltip
	menuRevCopy := t.menuRev
	t.mu.RUnlock()

	itemPropsSpec := map[string]map[string]*prop.Prop{
		sniItemIface: {
			"Category":      {Value: "ApplicationStatus", Writable: false, Emit: prop.EmitTrue},
			"Id":            {Value: "linzone-hub", Writable: false, Emit: prop.EmitTrue},
			"Title":         {Value: &titleCopy, Writable: true, Emit: prop.EmitTrue},
			"Status":        {Value: "Active", Writable: false, Emit: prop.EmitTrue},
			"IconName":      {Value: "", Writable: false, Emit: prop.EmitTrue},
			"IconThemePath": {Value: "", Writable: false, Emit: prop.EmitTrue},
			"IconPixmap":    {Value: t.iconPix, Writable: false, Emit: prop.EmitTrue},
			"ItemIsMenu":    {Value: false, Writable: false, Emit: prop.EmitTrue},
			"Menu":          {Value: sniMenuPath, Writable: false, Emit: prop.EmitTrue},
			"ToolTip":       {Value: &tooltipCopy, Writable: true, Emit: prop.EmitTrue},
		},
	}
	props, err := prop.Export(conn, sniItemPath, itemPropsSpec)
	if err != nil {
		return err
	}
	t.props = props

	menuPropsSpec := map[string]map[string]*prop.Prop{
		sniMenuIface: {
			"Version":       {Value: &menuRevCopy, Writable: true, Emit: prop.EmitTrue},
			"TextDirection": {Value: "ltr", Writable: false, Emit: prop.EmitTrue},
			"Status":        {Value: "normal", Writable: false, Emit: prop.EmitTrue},
			"IconThemePath": {Value: []string{}, Writable: false, Emit: prop.EmitTrue},
		},
	}
	menuProps, err := prop.Export(conn, sniMenuPath, menuPropsSpec)
	if err != nil {
		return err
	}
	t.menuProps = menuProps

	itemIntrospect := &introspect.Node{
		Name: string(sniItemPath),
		Interfaces: []introspect.Interface{
			introspect.IntrospectData,
			prop.IntrospectData,
			{
				Name: sniItemIface,
				Methods: []introspect.Method{
					{Name: "Activate", Args: []introspect.Arg{{Name: "x", Type: "i", Direction: "in"}, {Name: "y", Type: "i", Direction: "in"}}},
					{Name: "SecondaryActivate", Args: []introspect.Arg{{Name: "x", Type: "i", Direction: "in"}, {Name: "y", Type: "i", Direction: "in"}}},
					{Name: "ContextMenu", Args: []introspect.Arg{{Name: "x", Type: "i", Direction: "in"}, {Name: "y", Type: "i", Direction: "in"}}},
					{Name: "Scroll", Args: []introspect.Arg{{Name: "delta", Type: "i", Direction: "in"}, {Name: "orientation", Type: "s", Direction: "in"}}},
				},
				Signals: []introspect.Signal{
					{Name: "NewTitle"},
					{Name: "NewToolTip"},
					{Name: "NewIcon"},
					{Name: "NewStatus", Args: []introspect.Arg{{Name: "status", Type: "s"}}},
				},
				Properties: []introspect.Property{
					{Name: "Category", Type: "s", Access: "read"},
					{Name: "Id", Type: "s", Access: "read"},
					{Name: "Title", Type: "s", Access: "read"},
					{Name: "Status", Type: "s", Access: "read"},
					{Name: "IconName", Type: "s", Access: "read"},
					{Name: "IconThemePath", Type: "s", Access: "read"},
					{Name: "IconPixmap", Type: "a(iiay)", Access: "read"},
					{Name: "ItemIsMenu", Type: "b", Access: "read"},
					{Name: "Menu", Type: "o", Access: "read"},
					{Name: "ToolTip", Type: "(sa(iiay)ss)", Access: "read"},
				},
			},
		},
	}
	if err := conn.Export(introspect.NewIntrospectable(itemIntrospect), sniItemPath, "org.freedesktop.DBus.Introspectable"); err != nil {
		return err
	}

	menuIntrospect := &introspect.Node{
		Name: string(sniMenuPath),
		Interfaces: []introspect.Interface{
			introspect.IntrospectData,
			prop.IntrospectData,
			{
				Name: sniMenuIface,
				Methods: []introspect.Method{
					{Name: "GetLayout", Args: []introspect.Arg{
						{Name: "parentId", Type: "i", Direction: "in"},
						{Name: "recursionDepth", Type: "i", Direction: "in"},
						{Name: "propertyNames", Type: "as", Direction: "in"},
						{Name: "revision", Type: "u", Direction: "out"},
						{Name: "layout", Type: "(ia{sv}av)", Direction: "out"},
					}},
					{Name: "GetGroupProperties", Args: []introspect.Arg{
						{Name: "ids", Type: "ai", Direction: "in"},
						{Name: "propertyNames", Type: "as", Direction: "in"},
						{Name: "properties", Type: "a(ia{sv})", Direction: "out"},
					}},
					{Name: "GetProperty", Args: []introspect.Arg{
						{Name: "id", Type: "i", Direction: "in"},
						{Name: "name", Type: "s", Direction: "in"},
						{Name: "value", Type: "v", Direction: "out"},
					}},
					{Name: "Event", Args: []introspect.Arg{
						{Name: "id", Type: "i", Direction: "in"},
						{Name: "eventId", Type: "s", Direction: "in"},
						{Name: "data", Type: "v", Direction: "in"},
						{Name: "timestamp", Type: "u", Direction: "in"},
					}},
					{Name: "EventGroup", Args: []introspect.Arg{
						{Name: "events", Type: "a(isvu)", Direction: "in"},
						{Name: "idErrors", Type: "ai", Direction: "out"},
					}},
					{Name: "AboutToShow", Args: []introspect.Arg{
						{Name: "id", Type: "i", Direction: "in"},
						{Name: "needUpdate", Type: "b", Direction: "out"},
					}},
					{Name: "AboutToShowGroup", Args: []introspect.Arg{
						{Name: "ids", Type: "ai", Direction: "in"},
						{Name: "updatesNeeded", Type: "ai", Direction: "out"},
						{Name: "idErrors", Type: "ai", Direction: "out"},
					}},
				},
				Signals: []introspect.Signal{
					{Name: "LayoutUpdated", Args: []introspect.Arg{{Name: "revision", Type: "u"}, {Name: "parent", Type: "i"}}},
					{Name: "ItemsPropertiesUpdated", Args: []introspect.Arg{{Name: "updatedProps", Type: "a(ia{sv})"}, {Name: "removedProps", Type: "a(ias)"}}},
				},
				Properties: []introspect.Property{
					{Name: "Version", Type: "u", Access: "read"},
					{Name: "TextDirection", Type: "s", Access: "read"},
					{Name: "Status", Type: "s", Access: "read"},
					{Name: "IconThemePath", Type: "as", Access: "read"},
				},
			},
		},
	}
	if err := conn.Export(introspect.NewIntrospectable(menuIntrospect), sniMenuPath, "org.freedesktop.DBus.Introspectable"); err != nil {
		return err
	}

	busName := fmt.Sprintf("org.kde.StatusNotifierItem-%d-1", os.Getpid())
	_, _ = conn.RequestName(busName, dbus.NameFlagDoNotQueue)
	t.registerWatcher()
	go t.watchWatcher()
	go t.watchSleepResume()
	return nil
}

func (t *linuxTray) watchSleepResume() {
	sysConn, err := dbus.ConnectSystemBus()
	if err != nil {
		return
	}
	defer func() { _ = sysConn.Close() }()

	if err := sysConn.AddMatchSignal(
		dbus.WithMatchObjectPath("/org/freedesktop/login1"),
		dbus.WithMatchInterface("org.freedesktop.login1.Manager"),
		dbus.WithMatchMember("PrepareForSleep"),
	); err != nil {
		return
	}

	sc := make(chan *dbus.Signal, 4)
	sysConn.Signal(sc)
	for {
		select {
		case sig := <-sc:
			if sig == nil {
				return
			}
			if len(sig.Body) >= 1 {
				if goingToSleep, ok := sig.Body[0].(bool); ok && !goingToSleep {
					select {
					case <-time.After(1500 * time.Millisecond):
						t.registerWatcher()
						t.TriggerRefresh()
					case <-t.stopCh:
						return
					}
				}
			}
		case <-t.stopCh:
			return
		}
	}
}

func (t *linuxTray) registerWatcher() {
	if t.conn == nil || t.stopped.Load() {
		return
	}
	obj := t.conn.Object(sniWatcherName, sniWatcherPath)
	_ = obj.Call(sniWatcherName+".RegisterStatusNotifierItem", 0, string(sniItemPath)).Err
}

func (t *linuxTray) watchWatcher() {
	if t.conn == nil {
		return
	}
	_ = t.conn.AddMatchSignal(
		dbus.WithMatchObjectPath("/org/freedesktop/DBus"),
		dbus.WithMatchInterface("org.freedesktop.DBus"),
		dbus.WithMatchSender("org.freedesktop.DBus"),
		dbus.WithMatchMember("NameOwnerChanged"),
		dbus.WithMatchArg(0, sniWatcherName),
	)
	sc := make(chan *dbus.Signal, 8)
	t.conn.Signal(sc)
	for {
		select {
		case sig := <-sc:
			if sig == nil {
				return
			}
			if sig.Name == "org.freedesktop.DBus.NameOwnerChanged" && len(sig.Body) >= 3 {
				if newOwner, ok := sig.Body[2].(string); ok && newOwner != "" {
					t.registerWatcher()
				}
			}
		case <-t.stopCh:
			return
		}
	}
}

func (t *linuxTray) pollLoop() {
	t.refreshNow()
	ticker := time.NewTicker(trayPollInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			t.refreshNow()
		case <-t.refreshCh:
			t.refreshNow()
		case <-t.stopCh:
			return
		}
	}
}

func (t *linuxTray) refreshNow() {
	if t.stopped.Load() {
		return
	}
	snap := t.service.GetBatterySnapshot(0)
	title, desc, menuLine := formatTrayBattery(snap, t.strings)

	t.mu.Lock()
	changed := t.title != title || t.tooltip.V2 != title || t.tooltip.V3 != desc || t.statusLabel != menuLine
	t.title = title
	t.tooltip = sniToolTip{V1: []sniPX{}, V2: title, V3: desc}
	t.statusLabel = menuLine
	if changed {
		t.menuRev++
	}
	rev := t.menuRev
	t.mu.Unlock()

	if !changed || t.conn == nil || t.props == nil {
		return
	}

	t.props.SetMust(sniItemIface, "Title", title)
	t.props.SetMust(sniItemIface, "ToolTip", sniToolTip{V1: []sniPX{}, V2: title, V3: desc})
	_ = t.conn.Emit(sniItemPath, sniItemIface+".NewTitle")
	_ = t.conn.Emit(sniItemPath, sniItemIface+".NewToolTip")

	if t.menuProps != nil {
		t.menuProps.SetMust(sniMenuIface, "Version", rev)
		_ = t.conn.Emit(sniMenuPath, sniMenuIface+".ItemsPropertiesUpdated",
			[]dbusMenuGroupProp{{
				V0: menuIDStatus,
				V1: map[string]dbus.Variant{"label": dbus.MakeVariant(menuLine)},
			}},
			[]struct {
				V0 int32
				V1 []string
			}{},
		)
		_ = t.conn.Emit(sniMenuPath, sniMenuIface+".LayoutUpdated", rev, menuIDRoot)
	}
}

func formatTrayBattery(snap linzoneapp.BatterySnapshot, strs trayStrings) (title string, desc string, menuLine string) {
	if !snap.Connected {
		return strs.noDeviceTitle, strs.noDeviceDesc, strs.noDeviceMenu
	}

	formatCell := func(label string, cell *linzoneapp.BatteryCell) string {
		if cell == nil {
			return label + ": N/A"
		}
		if cell.Status == 1 {
			return fmt.Sprintf("%s: %d%% ⚡", label, cell.Percent)
		}
		return fmt.Sprintf("%s: %d%%", label, cell.Percent)
	}

	if snap.IsBuds {
		shortLine := fmt.Sprintf("%s %s · %s %s · %s %s",
			strs.leftShort, formatCompactCell(snap.Battery.Left),
			strs.rightShort, formatCompactCell(snap.Battery.Right),
			strs.caseShort, formatCompactCell(snap.Battery.Case),
		)
		detail := fmt.Sprintf("%s  |  %s  |  %s",
			formatCell(strs.leftLabel, snap.Battery.Left),
			formatCell(strs.rightLabel, snap.Battery.Right),
			formatCell(strs.caseLabel, snap.Battery.Case),
		)
		if snap.Battery.Left == nil && snap.Battery.Right == nil && snap.Battery.Case == nil {
			detail = strs.sleepingDesc
			shortLine = strs.sleepingShort
		} else if snap.Cached {
			detail += strs.cachedNote
		}
		return fmt.Sprintf("%s — %s", snap.Model, shortLine), detail, fmt.Sprintf("%s: %s", snap.Model, shortLine)
	}

	if snap.Battery.Headset == nil {
		return fmt.Sprintf("%s — %s", snap.Model, strs.noReadShort), strs.noHeadsetReplyDesc, fmt.Sprintf("%s: %s", snap.Model, strs.noReadShort)
	}
	shortLine := formatCompactCell(snap.Battery.Headset)
	return fmt.Sprintf("%s — %s", snap.Model, shortLine), formatCell(strs.batteryLabel, snap.Battery.Headset), fmt.Sprintf("%s: %s", snap.Model, shortLine)
}

func formatCompactCell(cell *linzoneapp.BatteryCell) string {
	if cell == nil {
		return "N/A"
	}
	if cell.Status == 1 {
		return fmt.Sprintf("%d%%⚡", cell.Percent)
	}
	return fmt.Sprintf("%d%%", cell.Percent)
}

func (t *linuxTray) toggleWindow() {
	if t.onToggle != nil {
		go t.onToggle()
	}
}

func (t *linuxTray) Activate(_, _ int32) *dbus.Error {
	t.toggleWindow()
	return nil
}

func (t *linuxTray) SecondaryActivate(_, _ int32) *dbus.Error {
	t.toggleWindow()
	return nil
}

func (t *linuxTray) ContextMenu(_, _ int32) *dbus.Error {
	return nil
}

func (t *linuxTray) Scroll(_ int32, _ string) *dbus.Error {
	return nil
}

func (t *linuxTray) menuItemsLocked() []dbusMenuLayout {
	return []dbusMenuLayout{
		{
			V0: menuIDStatus,
			V1: map[string]dbus.Variant{
				"label":   dbus.MakeVariant(t.statusLabel),
				"enabled": dbus.MakeVariant(false),
				"visible": dbus.MakeVariant(true),
			},
			V2: []dbus.Variant{},
		},
		{
			V0: menuIDSeparator1,
			V1: map[string]dbus.Variant{
				"type":    dbus.MakeVariant("separator"),
				"visible": dbus.MakeVariant(true),
			},
			V2: []dbus.Variant{},
		},
		{
			V0: menuIDToggle,
			V1: map[string]dbus.Variant{
				"label":   dbus.MakeVariant(t.strings.toggleWindowLabel),
				"enabled": dbus.MakeVariant(true),
				"visible": dbus.MakeVariant(true),
			},
			V2: []dbus.Variant{},
		},
		{
			V0: menuIDRefresh,
			V1: map[string]dbus.Variant{
				"label":   dbus.MakeVariant(t.strings.refreshBatteryLabel),
				"enabled": dbus.MakeVariant(true),
				"visible": dbus.MakeVariant(true),
			},
			V2: []dbus.Variant{},
		},
		{
			V0: menuIDSeparator2,
			V1: map[string]dbus.Variant{
				"type":    dbus.MakeVariant("separator"),
				"visible": dbus.MakeVariant(true),
			},
			V2: []dbus.Variant{},
		},
		{
			V0: menuIDQuit,
			V1: map[string]dbus.Variant{
				"label":   dbus.MakeVariant(t.strings.quitLabel),
				"enabled": dbus.MakeVariant(true),
				"visible": dbus.MakeVariant(true),
			},
			V2: []dbus.Variant{},
		},
	}
}

func (t *linuxTray) GetLayout(parentID int32, _ int32, _ []string) (uint32, dbusMenuLayout, *dbus.Error) {
	t.mu.RLock()
	defer t.mu.RUnlock()

	if parentID != menuIDRoot {
		for _, item := range t.menuItemsLocked() {
			if item.V0 == parentID {
				return t.menuRev, item, nil
			}
		}
		return t.menuRev, dbusMenuLayout{V0: parentID, V1: map[string]dbus.Variant{}, V2: []dbus.Variant{}}, nil
	}

	items := t.menuItemsLocked()
	children := make([]dbus.Variant, 0, len(items))
	for i := range items {
		itemCopy := items[i]
		children = append(children, dbus.MakeVariant(&itemCopy))
	}
	return t.menuRev, dbusMenuLayout{
		V0: menuIDRoot,
		V1: map[string]dbus.Variant{"children-display": dbus.MakeVariant("submenu")},
		V2: children,
	}, nil
}

func (t *linuxTray) GetGroupProperties(ids []int32, _ []string) ([]dbusMenuGroupProp, *dbus.Error) {
	t.mu.RLock()
	defer t.mu.RUnlock()

	items := t.menuItemsLocked()
	byID := make(map[int32]map[string]dbus.Variant, len(items))
	for _, it := range items {
		byID[it.V0] = it.V1
	}
	out := make([]dbusMenuGroupProp, 0, len(ids))
	for _, id := range ids {
		if props, ok := byID[id]; ok {
			out = append(out, dbusMenuGroupProp{V0: id, V1: props})
		}
	}
	return out, nil
}

func (t *linuxTray) GetProperty(id int32, name string) (dbus.Variant, *dbus.Error) {
	t.mu.RLock()
	defer t.mu.RUnlock()

	for _, it := range t.menuItemsLocked() {
		if it.V0 == id {
			if v, ok := it.V1[name]; ok {
				return v, nil
			}
		}
	}
	return dbus.Variant{}, nil
}

func (t *linuxTray) AboutToShow(id int32) (bool, *dbus.Error) {
	if id == menuIDRoot {
		t.TriggerRefresh()
	}
	return false, nil
}

func (t *linuxTray) AboutToShowGroup(_ []int32) ([]int32, []int32, *dbus.Error) {
	t.TriggerRefresh()
	return nil, nil, nil
}

func (t *linuxTray) handleMenuClick(id int32) {
	switch id {
	case menuIDToggle:
		t.toggleWindow()
	case menuIDRefresh:
		t.TriggerRefresh()
	case menuIDQuit:
		if t.onQuit != nil {
			t.onQuit()
		}
	}
}

func (t *linuxTray) Event(id int32, eventID string, _ dbus.Variant, _ uint32) *dbus.Error {
	if eventID == "clicked" {
		t.handleMenuClick(id)
	}
	return nil
}

func (t *linuxTray) EventGroup(events []dbusMenuEvent) ([]int32, *dbus.Error) {
	for _, ev := range events {
		if ev.V1 == "clicked" {
			t.handleMenuClick(ev.V0)
		}
	}
	return nil, nil
}

func pngBytesToSNI(data []byte) (sniPX, error) {
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return sniPX{}, err
	}
	b := img.Bounds()
	w := b.Dx()
	h := b.Dy()
	buf := make([]byte, w*h*4)
	off := 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, a := img.At(x, y).RGBA()
			buf[off+0] = byte(a >> 8)
			buf[off+1] = byte(r >> 8)
			buf[off+2] = byte(g >> 8)
			buf[off+3] = byte(bl >> 8)
			off += 4
		}
	}
	return sniPX{W: int32(w), H: int32(h), Pix: buf}, nil
}
