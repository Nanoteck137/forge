package output

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"testing"
)

type statusError struct {
	status int
}

func (e statusError) Error() string {
	return "status error"
}

func (e statusError) StatusCode() int {
	return e.status
}

func TestExitCode(t *testing.T) {
	tests := []struct {
		err  error
		want int
	}{
		{err: nil, want: 0},
		{err: Usagef("bad usage"), want: 2},
		{err: statusError{status: http.StatusUnauthorized}, want: 3},
		{err: statusError{status: http.StatusNotFound}, want: 4},
		{err: statusError{status: http.StatusConflict}, want: 5},
		{err: errors.New("generic"), want: 1},
	}

	for _, test := range tests {
		if got := ExitCode(test.err); got != test.want {
			t.Fatalf("ExitCode(%v) = %d, want %d", test.err, got, test.want)
		}
	}
}

func TestWriteErrorJSON(t *testing.T) {
	var buf bytes.Buffer
	WriteError(&buf, &Error{Message: "missing", Code: "not_found", Status: http.StatusNotFound}, true)

	var envelope errorEnvelope
	if err := json.Unmarshal(buf.Bytes(), &envelope); err != nil {
		t.Fatal(err)
	}
	if envelope.Error.Message != "missing" {
		t.Fatalf("message = %q", envelope.Error.Message)
	}
	if envelope.Error.Code != "not_found" {
		t.Fatalf("code = %q", envelope.Error.Code)
	}
	if envelope.Error.Status != http.StatusNotFound {
		t.Fatalf("status = %d", envelope.Error.Status)
	}
}

func TestWriteJSONL(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteJSONL(&buf, []map[string]any{{"number": 1}, {"number": 2}}); err != nil {
		t.Fatal(err)
	}

	lines := bytes.Split(bytes.TrimSpace(buf.Bytes()), []byte("\n"))
	if len(lines) != 2 {
		t.Fatalf("lines = %d", len(lines))
	}
	for i, line := range lines {
		var value map[string]any
		if err := json.Unmarshal(line, &value); err != nil {
			t.Fatal(err)
		}
		if value["number"] != float64(i+1) {
			t.Fatalf("line %d = %#v", i, value)
		}
	}
}

func TestWrapPreservesStatus(t *testing.T) {
	err := Wrap(statusError{status: http.StatusConflict}, "claiming issue")

	if got := ExitCode(err); got != 5 {
		t.Fatalf("ExitCode = %d, want 5", got)
	}

	var outputErr *Error
	if !errors.As(err, &outputErr) {
		t.Fatalf("error type = %T, want *Error", err)
	}
	if outputErr.Code != "conflict" {
		t.Fatalf("code = %q", outputErr.Code)
	}
}
