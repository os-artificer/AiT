/**
 * Copyright 2026 AiT authors.
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
**/

package serve

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/os-artificer/AiT/internal/ui/assets"
	"github.com/os-artificer/AiT/internal/ui/tools"
	"github.com/os-artificer/AiT/internal/ui/uiconst"
)

const stubToolID = "img"
const stubToolName = "img"

type stubTool struct{}

func (stubTool) Spec() tools.Spec {
	return tools.Spec{
		ID:    stubToolID,
		Title: "aitimg",
		Kind:  tools.KindExternalAIT,
		Tool:  stubToolName,
		Fields: []tools.Field{
			{Name: "args", Label: "Arguments", Type: tools.FieldTextarea},
		},
	}
}

func (stubTool) Run(_ context.Context, in tools.Input) (tools.Result, error) {
	return tools.Result{"stdout": in["args"], "stderr": "", "truncated": false, "ok": true}, nil
}

func testApp(t *testing.T) *App {
	t.Helper()
	reg := tools.NewRegistry()
	if err := reg.Register(stubTool{}); err != nil {
		t.Fatal(err)
	}
	return newTestApp(t, reg)
}

func newTestApp(t *testing.T, reg *tools.Registry) *App {
	t.Helper()
	src, err := assets.Open(testStaticDir(t))
	if err != nil {
		t.Fatal(err)
	}
	return newApp(reg, src)
}

func doReq(t *testing.T, h http.Handler, method, path, host, origin, ctype, body string) *httptest.ResponseRecorder {
	t.Helper()
	var rdr io.Reader
	if body != "" {
		rdr = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, path, rdr)
	req.Host = host
	if origin != "" {
		req.Header.Set(uiconst.HeaderOrigin, origin)
	}
	if ctype != "" {
		req.Header.Set(uiconst.HeaderContentType, ctype)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// TestGuard_HostAndOrigin covers WT2b and WT2d.
func TestGuard_HostAndOrigin(t *testing.T) {
	h := testApp(t).Handler()
	ok := doReq(t, h, http.MethodGet, uiconst.HealthPath, "127.0.0.1:8765", "", "", "")
	if ok.Code != http.StatusOK || strings.TrimSpace(ok.Body.String()) != uiconst.HealthBody {
		t.Fatalf("health=%d %q", ok.Code, ok.Body.String())
	}
	badHost := doReq(t, h, http.MethodGet, uiconst.HealthPath, "evil.example:8765", "", "", "")
	if badHost.Code != http.StatusForbidden {
		t.Fatalf("bad host=%d", badHost.Code)
	}
	httpsOrigin := doReq(t, h, http.MethodGet, uiconst.HealthPath, "127.0.0.1:8765", "https://127.0.0.1:8765", "", "")
	if httpsOrigin.Code != http.StatusForbidden {
		t.Fatalf("https origin=%d", httpsOrigin.Code)
	}
	nullOrigin := doReq(t, h, http.MethodGet, uiconst.HealthPath, "localhost:8765", "null", "", "")
	if nullOrigin.Code != http.StatusForbidden {
		t.Fatalf("null origin=%d", nullOrigin.Code)
	}
	remoteOrigin := doReq(t, h, http.MethodGet, uiconst.HealthPath, "127.0.0.1:8765", "http://example.com", "", "")
	if remoteOrigin.Code != http.StatusForbidden {
		t.Fatalf("remote origin=%d", remoteOrigin.Code)
	}
}

// TestRun_JSONContentType covers WT2c.
func TestRun_JSONContentType(t *testing.T) {
	h := testApp(t).Handler()
	payload := `{"args":"--json photo.jpg"}`
	form := doReq(t, h, http.MethodPost, "/api/v1/tools/img/run", "127.0.0.1:8765", "", "application/x-www-form-urlencoded", payload)
	if form.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("form=%d %s", form.Code, form.Body.String())
	}
	ok := doReq(t, h, http.MethodPost, "/api/v1/tools/img/run", "127.0.0.1:8765", "", "application/json; charset=utf-8", payload)
	if ok.Code != http.StatusOK {
		t.Fatalf("json=%d %s", ok.Code, ok.Body.String())
	}
}

// TestAPI_ListAndUnknown covers WT3 and WT4.
func TestAPI_ListAndUnknown(t *testing.T) {
	h := testApp(t).Handler()
	list := doReq(t, h, http.MethodGet, uiconst.APIToolsPath, "127.0.0.1:8765", "", "", "")
	if list.Code != http.StatusOK {
		t.Fatalf("list=%d", list.Code)
	}
	var specs []tools.Spec
	if err := json.Unmarshal(list.Body.Bytes(), &specs); err != nil {
		t.Fatal(err)
	}
	if len(specs) != 1 || specs[0].ID != stubToolID {
		t.Fatalf("specs=%v", specs)
	}
	missing := doReq(t, h, http.MethodGet, "/api/v1/tools/nope", "127.0.0.1:8765", "", "", "")
	if missing.Code != http.StatusNotFound {
		t.Fatalf("missing=%d", missing.Code)
	}
	missingRun := doReq(t, h, http.MethodPost, "/api/v1/tools/nope/run", "127.0.0.1:8765", "", "application/json", `{"args":""}`)
	if missingRun.Code != http.StatusNotFound {
		t.Fatalf("missing run=%d", missingRun.Code)
	}
	missingPage := doReq(t, h, http.MethodGet, "/tools/"+stubToolName+"/nope", "127.0.0.1:8765", "", "", "")
	if missingPage.Code != http.StatusNotFound {
		t.Fatalf("missing page=%d", missingPage.Code)
	}
	legacyPage := doReq(t, h, http.MethodGet, "/tools/"+stubToolID, "127.0.0.1:8765", "", "", "")
	if legacyPage.Code != http.StatusNotFound {
		t.Fatalf("legacy page=%d", legacyPage.Code)
	}
	wrongToolPage := doReq(t, h, http.MethodGet, "/tools/nope/"+stubToolID, "127.0.0.1:8765", "", "", "")
	if wrongToolPage.Code != http.StatusNotFound {
		t.Fatalf("wrong tool page=%d", wrongToolPage.Code)
	}
}

// TestUI_CatalogAndToolPage covers WT9 HTML routes and JSON fetch contract in app.js.
func TestUI_CatalogAndToolPage(t *testing.T) {
	h := testApp(t).Handler()
	index := doReq(t, h, http.MethodGet, "/", "127.0.0.1:8765", "", "", "")
	body := index.Body.String()
	if index.Code != http.StatusOK || !strings.Contains(body, `id="tool-nav"`) || !strings.Contains(body, `id="tool-select"`) {
		t.Fatalf("index=%d %s", index.Code, body)
	}
	if strings.Contains(body, `id="tool-filter"`) || strings.Contains(body, "Loopback") || strings.Contains(body, "<script>bootShell") {
		t.Fatalf("index=%d %s", index.Code, body)
	}
	if !strings.Contains(body, `src="/static/app.js"`) {
		t.Fatalf("index missing app.js: %s", body)
	}
	if index.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("missing nosniff")
	}
	if !strings.Contains(index.Header().Get("Content-Security-Policy"), "script-src 'self'") {
		t.Fatalf("csp=%q", index.Header().Get("Content-Security-Policy"))
	}
	page := doReq(t, h, http.MethodGet, "/tools/"+stubToolName+"/"+stubToolID, "127.0.0.1:8765", "", "", "")
	pageBody := page.Body.String()
	if page.Code != http.StatusOK || !strings.Contains(pageBody, `id="tool-nav"`) {
		t.Fatalf("tool page=%d", page.Code)
	}
	if strings.Contains(pageBody, "<script>bootShell") {
		t.Fatalf("tool page still has inline bootShell")
	}
	css := doReq(t, h, http.MethodGet, "/static/app.css", "127.0.0.1:8765", "", "", "")
	cssBody := css.Body.String()
	if css.Code != http.StatusOK || !strings.Contains(cssBody, "white-space: pre-wrap") || !strings.Contains(cssBody, "overflow-wrap: anywhere") {
		t.Fatalf("css wrap=%d %s", css.Code, cssBody)
	}
	if !strings.Contains(cssBody, "padding: 0.38rem 0.6rem 0.38rem 0.7rem") {
		t.Fatalf("css missing compact capability row=%s", cssBody)
	}
	js := doReq(t, h, http.MethodGet, "/static/app.js", "127.0.0.1:8765", "", "", "")
	if js.Code != http.StatusOK || !strings.Contains(js.Body.String(), "application/json") || !strings.Contains(js.Body.String(), "formatResult") {
		t.Fatalf("js=%d", js.Code)
	}
	jsBody := js.Body.String()
	if !strings.Contains(jsBody, "tool-select") || !strings.Contains(jsBody, "spec.tool") || strings.Contains(jsBody, "spec.kind") {
		t.Fatalf("js catalog grouping=%s", jsBody)
	}
	if strings.Contains(jsBody, `readJSON("/api/v1/tools/" + encodeURIComponent(id));`) {
		t.Fatalf("js still GETs tool by id=%s", jsBody)
	}
	if !strings.Contains(jsBody, `"/run"`) {
		t.Fatalf("js missing run fetch=%s", jsBody)
	}
	if !strings.Contains(jsBody, `"/tools/" + encodeURIComponent(spec.tool) + "/" + encodeURIComponent(spec.id)`) {
		t.Fatalf("js missing tool page path=%s", jsBody)
	}
	if !strings.Contains(jsBody, `"/tools/" + encodeURIComponent(toolName) + "/" + encodeURIComponent(group)`) {
		t.Fatalf("js missing codec group path=%s", jsBody)
	}
	if !strings.Contains(jsBody, `"Format"`) || !strings.Contains(jsBody, `"Encode / Decode"`) {
		t.Fatalf("js missing action sections=%s", jsBody)
	}
	if err := codecNavOrder(jsBody); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(pageBody, `id="codec-panel"`) {
		t.Fatalf("tool page missing codec panel")
	}
	if !strings.Contains(pageBody, ">Plain Text</label>") || !strings.Contains(pageBody, ">Encoded</label>") {
		t.Fatalf("codec labels=%s", pageBody)
	}
	if !strings.Contains(pageBody, `id="codec-clear"`) || !strings.Contains(pageBody, ">Clear</button>") {
		t.Fatalf("codec page missing Clear=%s", pageBody)
	}
	if !strings.Contains(jsBody, "function clearCodec") {
		t.Fatalf("js missing clearCodec=%s", jsBody)
	}
	if !strings.Contains(jsBody, `"Encode Mode"`) || !strings.Contains(jsBody, `"Decode Mode"`) {
		t.Fatalf("js missing title-case mode labels=%s", jsBody)
	}
	if !strings.Contains(jsBody, "function formatDisplayName") {
		t.Fatalf("js missing format display names=%s", jsBody)
	}
	for _, name := range []string{`"JSON"`, `"YAML"`, `"Hex"`, `"Binary"`, `"Octal"`, `"URL"`, `"Base64"`, `"Base32"`, `"Base16"`, `"Base8"`, `"Base2"`, `"Base64URL"`} {
		if !strings.Contains(jsBody, name) {
			t.Fatalf("js missing display name %s", name)
		}
	}
	if strings.Contains(jsBody, `"BASE64"`) || strings.Contains(jsBody, `"HEX"`) || strings.Contains(jsBody, `"BIN"`) || strings.Contains(jsBody, `"OCT"`) {
		t.Fatalf("js still uses all-caps format names=%s", jsBody)
	}
	if strings.Contains(jsBody, `"/tools/" + encodeURIComponent(spec.id)`) {
		t.Fatalf("js still uses legacy tool page path=%s", jsBody)
	}
	if !strings.Contains(jsBody, "bootShell();") {
		t.Fatalf("js missing boot=%s", jsBody)
	}
	if strings.Contains(js.Body.String(), "body.stderr") {
		t.Fatalf("js still prints raw stderr=%s", js.Body.String())
	}
	payload := `{"args":"--json photo.jpg"}`
	run := doReq(t, h, http.MethodPost, "/api/v1/tools/img/run", "127.0.0.1:8765", "", "application/json", payload)
	if run.Code != http.StatusOK {
		t.Fatalf("run=%d %s", run.Code, run.Body.String())
	}
	var result map[string]any
	if err := json.Unmarshal(run.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result["stdout"] != "--json photo.jpg" {
		t.Fatalf("result=%v", result)
	}
}

func TestRun_RejectsTrailingJSONAndLargeBody(t *testing.T) {
	h := testApp(t).Handler()
	trail := doReq(t, h, http.MethodPost, "/api/v1/tools/img/run", "127.0.0.1:8765", "", "application/json", `{"args":"a"}{"args":"b"}`)
	if trail.Code != http.StatusBadRequest || !strings.Contains(trail.Body.String(), decodeMessage(http.StatusBadRequest)) {
		t.Fatalf("trail=%d %s", trail.Code, trail.Body.String())
	}
	large := `{"args":"` + strings.Repeat("a", uiconst.MaxBodyBytes) + `"}`
	tooBig := doReq(t, h, http.MethodPost, "/api/v1/tools/img/run", "127.0.0.1:8765", "", "application/json", large)
	if tooBig.Code != http.StatusRequestEntityTooLarge || !strings.Contains(tooBig.Body.String(), decodeMessage(http.StatusRequestEntityTooLarge)) {
		t.Fatalf("large=%d %s", tooBig.Code, tooBig.Body.String())
	}
}

func TestHTTPServer_Timeouts(t *testing.T) {
	srv := newHTTPServer(http.NotFoundHandler())
	if srv.ReadHeaderTimeout != uiconst.ReadHeaderTimeout || srv.ReadTimeout != uiconst.ReadTimeout {
		t.Fatalf("read timeouts=%v %v", srv.ReadHeaderTimeout, srv.ReadTimeout)
	}
	if srv.WriteTimeout != uiconst.WriteTimeout || srv.IdleTimeout != uiconst.IdleTimeout {
		t.Fatalf("write/idle=%v %v", srv.WriteTimeout, srv.IdleTimeout)
	}
}

// TestServe_PrintsBoundURL covers WT2e.
func TestServe_PrintsBoundURL(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	_ = ln.Close()
	addr := net.JoinHostPort(uiconst.HostIPv4Loopback, strconv.Itoa(port))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var out bytes.Buffer
	done := make(chan error, 1)
	go func() { done <- testApp(t).listenAndServe(ctx, addr, &out) }()

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if !strings.Contains(out.String(), "http://"+addr) {
			time.Sleep(20 * time.Millisecond)
			continue
		}
		cancel()
		err := <-done
		if err != nil {
			t.Fatal(err)
		}
		return
	}
	cancel()
	t.Fatalf("url log=%q", out.String())
}

func codecNavOrder(jsBody string) error {
	start := strings.Index(jsBody, "var groupOrder = [")
	if start < 0 {
		return fmt.Errorf("js missing groupOrder")
	}
	rest := jsBody[start:]
	end := strings.Index(rest, "];")
	if end < 0 {
		return fmt.Errorf("js groupOrder is unterminated")
	}
	block := rest[:end]
	want := []string{"json", "yaml", "hex", "bin", "oct", "url", "base64", "base32", "base16", "base8", "base2", "base64url"}
	prev := -1
	for _, name := range want {
		i := strings.Index(block, `"`+name+`"`)
		if i < 0 || i <= prev {
			return fmt.Errorf("js groupOrder=%s", block)
		}
		prev = i
	}
	return nil
}
