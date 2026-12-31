package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAutostartSettingsLifecycle(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", tmp)

	svc := NewService()

	got, err := svc.GetAutostartSettings()
	if err != nil {
		t.Fatalf("initial GetAutostartSettings: %v", err)
	}
	if got.Enabled || got.StartInTray {
		t.Fatalf("expected disabled defaults, got %+v", got)
	}

	got, err = svc.SetAutostartSettings(true, true)
	if err != nil {
		t.Fatalf("SetAutostartSettings(true, true): %v", err)
	}
	if !got.Enabled || !got.StartInTray {
		t.Fatalf("unexpected result: %+v", got)
	}

	desktopPath := filepath.Join(tmp, "autostart", autostartDesktopFilename)
	raw, err := os.ReadFile(desktopPath)
	if err != nil {
		t.Fatalf("autostart desktop file missing: %v", err)
	}
	if !strings.Contains(string(raw), "--tray") {
		t.Fatalf("expected --tray in Exec line, got:\n%s", string(raw))
	}

	got, err = svc.GetAutostartSettings()
	if err != nil {
		t.Fatalf("GetAutostartSettings after enable: %v", err)
	}
	if !got.Enabled || !got.StartInTray {
		t.Fatalf("expected enabled+tray, got %+v", got)
	}

	got, err = svc.SetAutostartSettings(true, false)
	if err != nil {
		t.Fatalf("SetAutostartSettings(true, false): %v", err)
	}
	raw, err = os.ReadFile(desktopPath)
	if err != nil {
		t.Fatalf("read desktop file: %v", err)
	}
	if strings.Contains(string(raw), "--tray") {
		t.Fatalf("did not expect --tray when startInTray=false, got:\n%s", string(raw))
	}

	got, err = svc.SetAutostartSettings(false, true)
	if err != nil {
		t.Fatalf("SetAutostartSettings(false, true): %v", err)
	}
	if _, err := os.Stat(desktopPath); !os.IsNotExist(err) {
		t.Fatalf("expected autostart desktop file removed, err=%v", err)
	}
	got, err = svc.GetAutostartSettings()
	if err != nil {
		t.Fatalf("GetAutostartSettings after disable: %v", err)
	}
	if got.Enabled || !got.StartInTray {
		t.Fatalf("expected disabled with remembered startInTray=true, got %+v", got)
	}
}
