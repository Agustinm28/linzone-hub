package app

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	autostartDesktopFilename = "dev.patyhank.linzonehub.desktop"
	startupPrefsRelPath      = "linzone-hub/startup.json"
)

type AutostartSettings struct {
	Enabled     bool `json:"enabled"`
	StartInTray bool `json:"startInTray"`
}

func xdgConfigHome() (string, error) {
	if dir := strings.TrimSpace(os.Getenv("XDG_CONFIG_HOME")); dir != "" {
		return dir, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config"), nil
}

func autostartDesktopPath() (string, error) {
	cfg, err := xdgConfigHome()
	if err != nil {
		return "", err
	}
	return filepath.Join(cfg, "autostart", autostartDesktopFilename), nil
}

func startupPrefsPath() (string, error) {
	cfg, err := xdgConfigHome()
	if err != nil {
		return "", err
	}
	return filepath.Join(cfg, startupPrefsRelPath), nil
}

func parseAutostartDesktop(content string) AutostartSettings {
	settings := AutostartSettings{Enabled: true}
	for _, rawLine := range strings.Split(content, "\n") {
		line := strings.TrimSpace(rawLine)
		if strings.HasPrefix(line, "Hidden=") && strings.EqualFold(strings.TrimPrefix(line, "Hidden="), "true") {
			settings.Enabled = false
		}
		if strings.HasPrefix(line, "X-GNOME-Autostart-enabled=") && strings.EqualFold(strings.TrimPrefix(line, "X-GNOME-Autostart-enabled="), "false") {
			settings.Enabled = false
		}
		if strings.HasPrefix(line, "Exec=") {
			execVal := strings.TrimPrefix(line, "Exec=")
			for _, field := range strings.Fields(execVal) {
				if field == "--tray" {
					settings.StartInTray = true
					break
				}
			}
		}
	}
	return settings
}

func formatAutostartDesktop(exePath string, startInTray bool) string {
	execLine := exePath
	if strings.ContainsAny(execLine, " \t") {
		execLine = fmt.Sprintf("%q", execLine)
	}
	if startInTray {
		execLine += " --tray"
	}
	return strings.Join([]string{
		"[Desktop Entry]",
		"Type=Application",
		"Name=LINZONE Hub",
		"Comment=Linux controller for Sony INZONE devices",
		"Exec=" + execLine,
		"Icon=linzone-hub",
		"Terminal=false",
		"Categories=Settings;HardwareSettings;",
		"StartupWMClass=org.wails.linzone_hub",
		"X-GNOME-Autostart-enabled=true",
		"",
	}, "\n")
}

// GetAutostartSettings reads the current XDG autostart desktop entry and saved startup preferences.
func (s *Service) GetAutostartSettings() (AutostartSettings, error) {
	settings := AutostartSettings{}

	if prefsPath, err := startupPrefsPath(); err == nil {
		if data, err := os.ReadFile(prefsPath); err == nil {
			_ = json.Unmarshal(data, &settings)
		}
	}

	desktopPath, err := autostartDesktopPath()
	if err != nil {
		return settings, err
	}
	data, err := os.ReadFile(desktopPath)
	if err != nil {
		if os.IsNotExist(err) {
			settings.Enabled = false
			return settings, nil
		}
		return settings, err
	}

	parsed := parseAutostartDesktop(string(data))
	settings.Enabled = parsed.Enabled
	if parsed.Enabled {
		settings.StartInTray = parsed.StartInTray
	}
	return settings, nil
}

// SetAutostartSettings updates the XDG autostart entry and persists startup preferences.
func (s *Service) SetAutostartSettings(enabled bool, startInTray bool) (AutostartSettings, error) {
	settings := AutostartSettings{
		Enabled:     enabled,
		StartInTray: startInTray,
	}

	if prefsPath, err := startupPrefsPath(); err == nil {
		if err := os.MkdirAll(filepath.Dir(prefsPath), 0o755); err == nil {
			if data, err := json.MarshalIndent(settings, "", "  "); err == nil {
				_ = os.WriteFile(prefsPath, data, 0o644)
			}
		}
	}

	desktopPath, err := autostartDesktopPath()
	if err != nil {
		return settings, err
	}

	if !enabled {
		if err := os.Remove(desktopPath); err != nil && !os.IsNotExist(err) {
			return settings, err
		}
		return settings, nil
	}

	exePath, err := os.Executable()
	if err != nil {
		exePath = "linzone-hub"
	} else if resolved, err := filepath.EvalSymlinks(exePath); err == nil {
		exePath = resolved
	}

	if err := os.MkdirAll(filepath.Dir(desktopPath), 0o755); err != nil {
		return settings, err
	}
	content := formatAutostartDesktop(exePath, startInTray)
	if err := os.WriteFile(desktopPath, []byte(content), 0o644); err != nil {
		return settings, err
	}
	return settings, nil
}
