package main

import (
	"encoding/json"
	"os"
	"testing"
)

func TestWindowsInstallerOrigin(t *testing.T) {
	for name, want := range map[string]string{
		"mosswork-default (2).exe":                                     "",
		"mosswork-company-windows-amd64-" + desktopVersion + ".exe":    "",
		"mosswork-aHR0cHM6Ly9haXdvcmsuc2hhbmhhaW9wYy5jb20.company.exe": "https://aiwork.shanhaiopc.com",
		"mosswork-aHR0cHM6Ly_kuIAuZXhhbXBsZQ.company (12).exe":         "https://一.example",
		"mosswork-aHR0cHM6Ly9hYuS-gGEuZXhhbXBsZQ.company-2.EXE":        "https://ab侀a.example",
	} {
		got, err := windowsInstallerOrigin(name)
		if err != nil || got != want {
			t.Errorf("%s: %q, %v", name, got, err)
		}
	}
	for _, name := range []string{"unknown.exe", "mosswork-Q+.company.exe", "mosswork-Lw==.company.exe", "mosswork-YQ.company.exe"} {
		if _, err := windowsInstallerOrigin(name); err == nil {
			t.Errorf("accepted %q", name)
		}
	}
}

func TestWindowsInstallerPreferences(t *testing.T) {
	t.Setenv("MOSSWORK_HOME", t.TempDir())
	original := []byte(`{"companyUrl":"https://old.example","companyRemember":true,"companyAccountLogin":true,"extra":7}`)
	if err := os.WriteFile(settingsPath(), original, 0600); err != nil {
		t.Fatal(err)
	}
	for _, origin := range []string{"", "https://old.example", "https://new.example"} {
		if err := writeInstallerOrigin(origin); err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(settingsPath())
		if err != nil {
			t.Fatal(err)
		}
		var prefs map[string]any
		if err = json.Unmarshal(b, &prefs); err != nil {
			t.Fatal(err)
		}
		if origin == "" {
			if string(b) != string(original) {
				t.Fatal("default changed preferences")
			}
			continue
		}
		same := origin == "https://old.example"
		if prefs["companyUrl"] != origin || prefs["connectionMode"] != "company" || prefs["companyAccountLogin"] != same || prefs["companyRemember"] != same || prefs["extra"] != float64(7) {
			t.Errorf("preferences: %s", b)
		}
	}
}
