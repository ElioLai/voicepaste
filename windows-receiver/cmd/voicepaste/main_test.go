package main

import (
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestApplySuffix(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name   string
		text   string
		suffix string
		want   string
	}{
		{name: "none", text: "hello", suffix: "none", want: "hello"},
		{name: "space", text: "hello", suffix: "space", want: "hello "},
		{name: "newline", text: "hello", suffix: "newline", want: "hello\r\n"},
		{name: "enter alias", text: "hello", suffix: "enter", want: "hello\r\n"},
		{name: "unknown", text: "hello", suffix: "other", want: "hello"},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := applySuffix(tc.text, tc.suffix); got != tc.want {
				t.Fatalf("applySuffix() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestHealth(t *testing.T) {
	t.Parallel()

	handler := newHTTPHandler(serverOptions{Token: "secret", AutoPaste: true, DryRun: true})
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("/health status = %d, want %d", rec.Code, http.StatusOK)
	}
	if !strings.Contains(rec.Body.String(), `"ok":true`) {
		t.Fatalf("/health body = %q, want ok true", rec.Body.String())
	}
}

func TestInfo(t *testing.T) {
	t.Parallel()

	handler := newHTTPHandler(serverOptions{Token: "secret", AutoPaste: true, DryRun: true})
	req := httptest.NewRequest(http.MethodGet, "/info", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("/info status = %d, want %d", rec.Code, http.StatusOK)
	}
	if !strings.Contains(rec.Body.String(), appVersion) {
		t.Fatalf("/info body = %q, want version %q", rec.Body.String(), appVersion)
	}
}

func TestPasteRequiresToken(t *testing.T) {
	t.Parallel()

	handler := newHTTPHandler(serverOptions{Token: "secret", AutoPaste: true, DryRun: true})
	req := httptest.NewRequest(http.MethodPost, "/paste", strings.NewReader(`{"text":"hello"}`))
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("/paste status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

func TestAuthCheckRequiresToken(t *testing.T) {
	t.Parallel()

	handler := newHTTPHandler(serverOptions{Token: "secret", AutoPaste: true, DryRun: true})
	req := httptest.NewRequest(http.MethodGet, "/auth-check", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("/auth-check status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

func TestAuthCheckAcceptsBearerToken(t *testing.T) {
	t.Parallel()

	handler := newHTTPHandler(serverOptions{Token: "secret", AutoPaste: true, DryRun: true})
	req := httptest.NewRequest(http.MethodGet, "/auth-check", nil)
	req.Header.Set("Authorization", "Bearer secret")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("/auth-check status = %d, want %d, body %q", rec.Code, http.StatusOK, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"authorized"`) {
		t.Fatalf("/auth-check body = %q, want authorized message", rec.Body.String())
	}
}

func TestPasteAcceptsBearerToken(t *testing.T) {
	t.Parallel()

	handler := newHTTPHandler(serverOptions{Token: "secret", AutoPaste: true, DryRun: true})
	req := httptest.NewRequest(http.MethodPost, "/paste", strings.NewReader(`{"text":"hello","suffix":"space","paste":true}`))
	req.Header.Set("Authorization", "Bearer secret")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("/paste status = %d, want %d, body %q", rec.Code, http.StatusOK, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"ok":true`) {
		t.Fatalf("/paste body = %q, want ok true", rec.Body.String())
	}
}

func TestPasteRejectsEmptyText(t *testing.T) {
	t.Parallel()

	handler := newHTTPHandler(serverOptions{Token: "secret", AutoPaste: true, DryRun: true})
	req := httptest.NewRequest(http.MethodPost, "/paste", strings.NewReader(`{"text":"   "}`))
	req.Header.Set("Authorization", "Bearer secret")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("/paste status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestSelfTestRejectsEmptyText(t *testing.T) {
	t.Parallel()

	if err := runSelfTest(0, "   "); err == nil {
		t.Fatal("runSelfTest() succeeded with empty text")
	}
}

func TestSelfTestNonWindowsReportsUnsupported(t *testing.T) {
	t.Parallel()

	if runtime.GOOS == "windows" {
		t.Skip("non-Windows behavior only")
	}
	err := runSelfTest(0*time.Second, "hello")
	if err == nil {
		t.Fatal("runSelfTest() succeeded on non-Windows")
	}
	if !strings.Contains(err.Error(), "only supported on Windows") {
		t.Fatalf("runSelfTest() error = %q, want unsupported message", err.Error())
	}
}
