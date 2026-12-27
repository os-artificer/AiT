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

package server

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/os-artificer/AiT/internal/web/tool"
	"github.com/os-artificer/AiT/internal/web/webconst"
)

const stubToolID = "img"

type stubTool struct{}

func (stubTool) Spec() tool.Spec {
	return tool.Spec{
		ID:    stubToolID,
		Title: "aitimg",
		Kind:  tool.KindExternalAIT,
		Fields: []tool.Field{
			{Name: "args", Label: "Arguments", Type: tool.FieldTextarea},
		},
	}
}

func (stubTool) Run(_ context.Context, in tool.Input) (tool.Result, error) {
	return tool.Result{"stdout": in["args"], "stderr": "", "truncated": false, "ok": true}, nil
}

func testServer(t *testing.T) *Server {
	t.Helper()
	reg := tool.NewRegistry()
	if err := reg.Register(stubTool{}); err != nil {
		t.Fatal(err)
	}
	return New(reg)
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
		req.Header.Set(webconst.HeaderOrigin, origin)
	}
	if ctype != "" {
		req.Header.Set(webconst.HeaderContentType, ctype)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// TestGuard_HostAndOrigin covers WT2b and WT2d.
func TestGuard_HostAndOrigin(t *testing.T) {
	h := testServer(t).Handler()
	ok := doReq(t, h, http.MethodGet, webconst.HealthPath, "127.0.0.1:8765", "", "", "")
	if ok.Code != http.StatusOK || strings.TrimSpace(ok.Body.String()) != webconst.HealthBody {
		t.Fatalf("health=%d %q", ok.Code, ok.Body.String())
	}
	badHost := doReq(t, h, http.MethodGet, webconst.HealthPath, "evil.example:8765", "", "", "")
	if badHost.Code != http.StatusForbidden {
		t.Fatalf("bad host=%d", badHost.Code)
	}
	httpsOrigin := doReq(t, h, http.MethodGet, webconst.HealthPath, "127.0.0.1:8765", "https://127.0.0.1:8765", "", "")
	if httpsOrigin.Code != http.StatusForbidden {
		t.Fatalf("https origin=%d", httpsOrigin.Code)
	}
	nullOrigin := doReq(t, h, http.MethodGet, webconst.HealthPath, "localhost:8765", "null", "", "")
	if nullOrigin.Code != http.StatusForbidden {
		t.Fatalf("null origin=%d", nullOrigin.Code)
	}
	remoteOrigin := doReq(t, h, http.MethodGet, webconst.HealthPath, "127.0.0.1:8765", "http://example.com", "", "")
	if remoteOrigin.Code != http.StatusForbidden {
		t.Fatalf("remote origin=%d", remoteOrigin.Code)
	}
}

// TestRun_JSONContentType covers WT2c.
func TestRun_JSONContentType(t *testing.T) {
	h := testServer(t).Handler()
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
	h := testServer(t).Handler()
	list := doReq(t, h, http.MethodGet, webconst.APIToolsPath, "127.0.0.1:8765", "", "", "")
	if list.Code != http.StatusOK {
		t.Fatalf("list=%d", list.Code)
	}
	var specs []tool.Spec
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
	missingPage := doReq(t, h, http.MethodGet, "/tools/nope", "127.0.0.1:8765", "", "", "")
	if missingPage.Code != http.StatusNotFound {
		t.Fatalf("missing page=%d", missingPage.Code)
	}
}

// TestUI_CatalogAndToolPage covers WT9 HTML routes and JSON fetch contract in app.js.
func TestUI_CatalogAndToolPage(t *testing.T) {
	h := testServer(t).Handler()
	index := doReq(t, h, http.MethodGet, "/", "127.0.0.1:8765", "", "", "")
	if index.Code != http.StatusOK || !strings.Contains(index.Body.String(), `id="tool-nav"`) || !strings.Contains(index.Body.String(), `id="tool-select"`) || strings.Contains(index.Body.String(), `id="tool-filter"`) || strings.Contains(index.Body.String(), "Loopback") || !strings.Contains(index.Body.String(), "bootShell") {
		t.Fatalf("index=%d %s", index.Code, index.Body.String())
	}
	page := doReq(t, h, http.MethodGet, "/tools/img", "127.0.0.1:8765", "", "", "")
	if page.Code != http.StatusOK || !strings.Contains(page.Body.String(), `id="tool-nav"`) || !strings.Contains(page.Body.String(), "bootShell") {
		t.Fatalf("tool page=%d", page.Code)
	}
	js := doReq(t, h, http.MethodGet, "/static/app.js", "127.0.0.1:8765", "", "", "")
	if js.Code != http.StatusOK || !strings.Contains(js.Body.String(), "application/json") || !strings.Contains(js.Body.String(), "formatResult") {
		t.Fatalf("js=%d", js.Code)
	}
	if !strings.Contains(js.Body.String(), "tool-select") || !strings.Contains(js.Body.String(), "spec.tool") || strings.Contains(js.Body.String(), "spec.kind") {
		t.Fatalf("js catalog grouping=%s", js.Body.String())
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

// TestServe_PrintsBoundURL covers WT2e.
func TestServe_PrintsBoundURL(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	_ = ln.Close()
	addr := net.JoinHostPort(webconst.HostIPv4Loopback, strconv.Itoa(port))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var out bytes.Buffer
	done := make(chan error, 1)
	go func() { done <- testServer(t).ListenAndServe(ctx, addr, &out) }()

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
