package controller

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/echodev7/mikrozia/v3/internal/database"
	"github.com/echodev7/mikrozia/v3/internal/web/service"

	"github.com/gin-gonic/gin"
)

func TestServeSmartDnsMagicActivate_HTMLAndJSONAndInvalid404(t *testing.T) {
	gin.SetMode(gin.TestMode)
	dbPath := filepath.Join(t.TempDir(), "mikrozia_magic_http_test.db")
	if err := database.InitDB(dbPath); err != nil {
		t.Fatalf("InitDB failed: %v", err)
	}

	svc := service.DefaultSmartDnsService()
	tok, err := svc.CreateAuthToken("Console HTTP Test", 7)
	if err != nil {
		t.Fatalf("CreateAuthToken failed: %v", err)
	}
	defer func() {
		_ = svc.DeleteAuthToken(t.Context(), tok.ID)
	}()

	r := gin.New()
	r.GET("/dns-auth/:token", ServeSmartDnsMagicActivate)
	r.POST("/dns-auth/:token", ServeSmartDnsMagicActivate)

	// 1. Invalid token must return 404 (no enumeration).
	wBad := httptest.NewRecorder()
	reqBad := httptest.NewRequest(http.MethodGet, "/dns-auth/not-a-real-token-12345678", nil)
	reqBad.RemoteAddr = "5.120.44.55:50000"
	r.ServeHTTP(wBad, reqBad)
	if wBad.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for invalid token, got %d", wBad.Code)
	}

	// 2. Valid GET (browser) returns 200 HTML with label & IP.
	wHTML := httptest.NewRecorder()
	reqHTML := httptest.NewRequest(http.MethodGet, "/dns-auth/"+tok.Token, nil)
	reqHTML.RemoteAddr = "5.120.44.55:50000"
	r.ServeHTTP(wHTML, reqHTML)
	if wHTML.Code != http.StatusOK {
		t.Fatalf("expected 200 HTML, got %d: %s", wHTML.Code, wHTML.Body.String())
	}
	body := wHTML.Body.String()
	if !strings.Contains(body, "Console HTTP Test") || !strings.Contains(body, "5.120.44.55") {
		t.Fatalf("expected HTML to contain label and activated IP, got: %s", body)
	}

	// 3. Valid POST (API/script) with new IP returns 200 JSON with changed=true & previousIp.
	wJSON := httptest.NewRecorder()
	reqJSON := httptest.NewRequest(http.MethodPost, "/dns-auth/"+tok.Token, nil)
	reqJSON.RemoteAddr = "5.120.88.99:50000"
	r.ServeHTTP(wJSON, reqJSON)
	if wJSON.Code != http.StatusOK {
		t.Fatalf("expected 200 JSON, got %d: %s", wJSON.Code, wJSON.Body.String())
	}
	var payload struct {
		Success bool `json:"success"`
		Obj     struct {
			ActivatedIP string `json:"activatedIp"`
			PreviousIP  string `json:"previousIp"`
			Changed     bool   `json:"changed"`
		} `json:"obj"`
	}
	if err := json.Unmarshal(wJSON.Body.Bytes(), &payload); err != nil {
		t.Fatalf("invalid JSON response: %v", err)
	}
	if !payload.Success || !payload.Obj.Changed || payload.Obj.ActivatedIP != "5.120.88.99" || payload.Obj.PreviousIP != "5.120.44.55" {
		t.Fatalf("unexpected JSON activation payload: %+v", payload)
	}
}
