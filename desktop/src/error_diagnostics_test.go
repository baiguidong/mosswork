package main

import (
	"context"
	stderrors "errors"
	"fmt"
	"strings"
	"testing"

	"mosswork.desktop/internal/companyruntime"

	"github.com/pkg/errors"
)

func preparationFailure() error {
	return errors.Wrap(context.DeadlineExceeded, "runtime initialization failed")
}

func TestPreparationErrorsPreserveStackAndDeadlineCause(t *testing.T) {
	for _, err := range []error{
		errors.WithStack(&runtimePreparationError{cause: preparationFailure()}),
		errors.WithStack(&devicePreparationError{error: preparationFailure()}),
	} {
		if !stderrors.Is(err, context.DeadlineExceeded) {
			t.Fatal("preparation wrapper lost the deadline cause")
		}
		if strings.Contains(fmt.Sprintf("%v", err), "preparationFailure") {
			t.Fatal("normal error output exposed a private stack")
		}
		if !strings.Contains(formatDesktopError(err), "preparationFailure") {
			t.Fatal("private diagnostics lost the preparation origin stack")
		}
	}
}

func TestRuntimeCodesPreservePrivateTimeoutCause(t *testing.T) {
	for _, code := range []string{"task_result_unknown", "approval_result_unknown"} {
		err := errors.WithStack(&runtimeCodeError{code: code, cause: preparationFailure()})
		if err.Error() != code || fmt.Sprintf("%v", err) != code {
			t.Fatal("runtime mapping changed the public error code")
		}
		if !stderrors.Is(err, context.DeadlineExceeded) {
			t.Fatal("runtime mapping lost the timeout cause")
		}
		text := formatDesktopError(err)
		if !strings.Contains(text, "preparationFailure") || !strings.Contains(text, "context deadline exceeded") {
			t.Fatalf("runtime mapping lost the private timeout stack: %s", text)
		}
		got, _, retryable, _ := runtimeErrorMetadata(err)
		if got != code || retryable {
			t.Fatal("uncertain runtime result became retryable")
		}
	}
	remote := &companyruntime.RPCError{Reply: companyruntime.Message{
		ErrorCode: "device_rejected_before_task", DiagnosticID: "remote-1", Stage: "task_acquire",
	}}
	err := errors.WithStack(&devicePreparationError{&runtimeCodeError{code: "device_session_expired", cause: remote}})
	code, stage, retryable, _ := runtimeErrorMetadata(err)
	var rpc *companyruntime.RPCError
	if code != "device_session_expired" || stage != "device_preparing" || !retryable || !stderrors.As(err, &rpc) {
		t.Fatal("device preparation mapping lost its behavior or remote diagnostic")
	}
}
