package httpapi

import (
	"bytes"
	"errors"
	"log"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestWriteInternalError_LogsAndRespondsGenerically(t *testing.T) {
	var logBuf bytes.Buffer
	prevOutput := log.Writer()
	prevFlags := log.Flags()
	log.SetOutput(&logBuf)
	log.SetFlags(0)
	t.Cleanup(func() {
		log.SetOutput(prevOutput)
		log.SetFlags(prevFlags)
	})

	rec := httptest.NewRecorder()
	underlying := errors.New("relation \"search_profiles\" does not exist")

	writeInternalError(rec, "search-profiles: list", underlying)

	if rec.Code != 500 {
		t.Fatalf("status = %d, want 500", rec.Code)
	}
	if strings.Contains(rec.Body.String(), underlying.Error()) {
		t.Fatalf("response body leaked the underlying error: %q", rec.Body.String())
	}

	logged := logBuf.String()
	if !strings.Contains(logged, "search-profiles: list") {
		t.Fatalf("log output missing context, got %q", logged)
	}
	if !strings.Contains(logged, underlying.Error()) {
		t.Fatalf("log output missing underlying error, got %q", logged)
	}
}
