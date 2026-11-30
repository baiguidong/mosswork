package companyruntime

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
)

// DiagnosticError includes pkg/errors stacks only in private diagnostic output.
func DiagnosticError(err error) string {
	text := diagnosticSecret.ReplaceAllString(fmt.Sprintf("%+v", err), "${1}[redacted]")
	text = diagnosticBearer.ReplaceAllString(text, "Bearer [redacted]")
	return diagnosticDevice.ReplaceAllString(text, "mosswork-device.[redacted]")
}

// Keep only a bounded tail in memory and expose allowlisted exception classes.
// UI events expose only categories. Local stderr logs retain redacted stacks.
type runtimeDiagnostics struct {
	mu      sync.Mutex
	tail    []byte
	logPath string
	line    []byte
}

var diagnosticSecret = regexp.MustCompile(`(?i)(\b(?:authorization|api[_-]?key|access_token|refresh_token|password|client_secret|credential|corpsecret|token)\b["']?\s*[:=]\s*["']?)(?:Bearer\s+)?[^\s,"'}&]+`)
var diagnosticBearer = regexp.MustCompile(`(?i)\bBearer\s+[^\s,"']+`)
var diagnosticDevice = regexp.MustCompile(`mosswork-device\.[A-Za-z0-9._-]+`)

func newRuntimeDiagnostics(env []string) *runtimeDiagnostics {
	d := &runtimeDiagnostics{}
	for _, value := range env {
		if strings.HasPrefix(value, "MOSSWORK_HOME=") {
			dir := filepath.Join(strings.TrimPrefix(value, "MOSSWORK_HOME="), "logs")
			if err := os.MkdirAll(dir, 0700); err == nil {
				d.logPath = filepath.Join(dir, "runtime-stderr.log")
			}
			break
		}
	}
	return d
}

func (d *runtimeDiagnostics) writeLog(text []byte) {
	if d.logPath == "" {
		return
	}
	if info, err := os.Stat(d.logPath); err == nil && info.Size() >= 5*1024*1024 {
		_ = os.Remove(d.logPath + ".1")
		_ = os.Rename(d.logPath, d.logPath+".1")
	}
	file, err := os.OpenFile(d.logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return
	}
	defer file.Close()
	redacted := diagnosticSecret.ReplaceAllString(string(text), "${1}[redacted]")
	redacted = diagnosticBearer.ReplaceAllString(redacted, "Bearer [redacted]")
	redacted = diagnosticDevice.ReplaceAllString(redacted, "mosswork-device.[redacted]")
	_, _ = file.WriteString(redacted)
}

func (d *runtimeDiagnostics) flush() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.writeLog(d.line)
	d.line = nil
}

var exceptionClass = regexp.MustCompile(`(?m)^(ModuleNotFoundError|ImportError|PermissionError|FileNotFoundError|MemoryError|SyntaxError|OSError):`)

func (d *runtimeDiagnostics) Write(p []byte) (int, error) {
	n := len(p)
	d.mu.Lock()
	defer d.mu.Unlock()
	// Redact complete lines so credentials split across pipe writes stay hidden.
	d.line = append(d.line, p...)
	for {
		end := strings.IndexByte(string(d.line), '\n')
		if end < 0 {
			break
		}
		d.writeLog(d.line[:end+1])
		d.line = d.line[end+1:]
	}
	if len(d.line) > 256*1024 {
		d.writeLog([]byte("[stderr line exceeded diagnostic limit and was omitted]\n"))
		d.line = nil
	}
	const limit = 4096
	if len(p) > limit {
		p = p[len(p)-limit:]
	}
	d.tail = append(d.tail, p...)
	if len(d.tail) > limit {
		d.tail = d.tail[len(d.tail)-limit:]
	}
	return n, nil
}

func (d *runtimeDiagnostics) category() string {
	d.mu.Lock()
	defer d.mu.Unlock()
	matches := exceptionClass.FindAllSubmatch(d.tail, -1)
	if len(matches) == 0 {
		return "runtime_exit"
	}
	return string(matches[len(matches)-1][1])
}
