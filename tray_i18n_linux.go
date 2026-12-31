//go:build linux

package main

import (
	"os"
	"strings"
)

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
	githubRepoLabel     string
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
			noDeviceTitle:       "OpenINZONE — sin dispositivo",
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
			githubRepoLabel:     "Repositorio en GitHub",
			quitLabel:           "Salir",
		}
	case strings.HasPrefix(locale, "pt"):
		return trayStrings{
			readingStatus:       "Bateria: lendo...",
			readingTooltip:      "Lendo status da bateria...",
			noDeviceTitle:       "OpenINZONE — sem dispositivo",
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
			githubRepoLabel:     "Repositório no GitHub",
			quitLabel:           "Sair",
		}
	case strings.HasPrefix(locale, "fr"):
		return trayStrings{
			readingStatus:       "Batterie : lecture...",
			readingTooltip:      "Lecture de l’état de la batterie...",
			noDeviceTitle:       "OpenINZONE — aucun appareil",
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
			githubRepoLabel:     "Dépôt GitHub",
			quitLabel:           "Quitter",
		}
	case strings.HasPrefix(locale, "de"):
		return trayStrings{
			readingStatus:       "Akku: wird gelesen...",
			readingTooltip:      "Akkustatus wird gelesen...",
			noDeviceTitle:       "OpenINZONE — kein Gerät",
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
			githubRepoLabel:     "GitHub-Repository",
			quitLabel:           "Beenden",
		}
	case strings.HasPrefix(locale, "ja"):
		return trayStrings{
			readingStatus:       "バッテリー: 読み込み中...",
			readingTooltip:      "バッテリー状態を読み込み中...",
			noDeviceTitle:       "OpenINZONE — デバイスなし",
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
			githubRepoLabel:     "GitHub リポジトリ",
			quitLabel:           "終了",
		}
	case strings.HasPrefix(locale, "pl"):
		return trayStrings{
			readingStatus:       "Bateria: odczytywanie...",
			readingTooltip:      "Odczytywanie stanu baterii...",
			noDeviceTitle:       "OpenINZONE — brak urządzenia",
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
			githubRepoLabel:     "Repozytorium GitHub",
			quitLabel:           "Zakończ",
		}
	case strings.HasPrefix(locale, "zh"):
		return trayStrings{
			readingStatus:       "電量：讀取中...",
			readingTooltip:      "正在讀取電池狀態...",
			noDeviceTitle:       "OpenINZONE — 未連接裝置",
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
			githubRepoLabel:     "GitHub 儲存庫",
			quitLabel:           "結束",
		}
	default:
		return trayStrings{
			readingStatus:       "Battery: reading...",
			readingTooltip:      "Reading battery status...",
			noDeviceTitle:       "OpenINZONE — no device",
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
			githubRepoLabel:     "GitHub Repository",
			quitLabel:           "Quit",
		}
	}
}
