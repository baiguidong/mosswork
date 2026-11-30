package observability

import (
	"bytes"
	"encoding/json"
	stderrors "errors"
	"os"
	"strings"
	"testing"

	"github.com/pkg/errors"
)

func failedRead() error {
	return errors.WithStack(&os.PathError{Op: "read", Path: "api_key=secret-sentinel", Err: os.ErrDeadlineExceeded})
}

func TestLoggerRetainsOriginStackAndRedactsCredentials(t *testing.T) {
	var output bytes.Buffer
	err := errors.Wrap(failedRead(), "database unavailable")
	if !stderrors.Is(err, os.ErrDeadlineExceeded) {
		t.Fatal("wrapping lost the deadline cause")
	}
	var pathError *os.PathError
	if !stderrors.As(err, &pathError) {
		t.Fatal("wrapping lost the concrete error type")
	}
	NewLogger("info", &output).Error("operation failed", "error", err)
	var record map[string]any
	if err := json.Unmarshal(output.Bytes(), &record); err != nil {
		t.Fatal(err)
	}
	text := record["error"].(string)
	if !strings.Contains(text, "failedRead") || !strings.Contains(text, "log_test.go:") || !strings.Contains(text, "database unavailable") {
		t.Fatalf("origin stack missing: %s", text)
	}
	if strings.Contains(text, "secret-sentinel") {
		t.Fatal("credential exposed in error stack")
	}
}
