package desktopupdate

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

// The release build invokes this test with the native installer it just built.
func TestReleaseEnterpriseInstaller(t *testing.T) {
	installer := os.Getenv("MOSSWORK_TEST_ENTERPRISE_INSTALLER")
	if installer == "" {
		t.Skip("requires a built native release installer")
	}
	work, err := os.MkdirTemp(filepath.Dir(installer), ".update-test-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	stage := filepath.Join(work, "mosswork-install")
	payload := filepath.Join(stage, "payload")
	if err := os.MkdirAll(payload, 0700); err != nil {
		t.Fatal(err)
	}
	name := "mosswork" + filepath.Ext(installer)
	if err := os.Link(installer, filepath.Join(payload, name)); err != nil {
		t.Fatal(err)
	}
	if err := prepareEnterpriseUpdate(context.Background(), stage); err != nil {
		t.Fatal(err)
	}
	// Use the actual target basename, as the updater helper does on restart.
	target := filepath.Join(filepath.Dir(stage), "mosswork.exe")
	if runtime.GOOS == "darwin" {
		target = filepath.Join(filepath.Dir(stage), "mosswork.app")
	}
	if err := os.Rename(stage, target); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS == "darwin" {
		target = filepath.Join(target, "Contents", "MacOS", "mosswork")
	}
	cmd := exec.Command(target, "--verify-update-payload")
	cmd.Env = append(os.Environ(), "MOSSWORK_HOME="+t.TempDir())
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("verify staged client: %v: %s", err, output)
	}
}
