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
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// TestUI_PageFailurePaths covers WT9 catalog failure, invalid JSON, and duplicate Run.
func TestUI_PageFailurePaths(t *testing.T) {
	node := lookNode(t)
	script := filepath.Join("testdata", "page_behavior.js")

	fail := httptest.NewServer(testServer(t).Handler())
	t.Cleanup(fail.Close)
	runPageScript(t, node, script, fail.URL, "catalog-fail")
	runPageScript(t, node, script, fail.URL, "catalog-bad-json")

	ok := httptest.NewServer(testServer(t).Handler())
	t.Cleanup(ok.Close)
	runPageScript(t, node, script, ok.URL, "run-once")
}

func TestCSP_AllowsOnlySelfScripts(t *testing.T) {
	h := testServer(t).Handler()
	index := doReq(t, h, http.MethodGet, "/", "127.0.0.1:8765", "", "", "")
	csp := index.Header().Get(headerCSP)
	if csp != valuePageCSP {
		t.Fatalf("csp=%q", csp)
	}
}

func runPageScript(t *testing.T, node, script, base, scenario string) {
	t.Helper()
	cmd := exec.Command(node, script, base, scenario)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("scenario=%s err=%v out=%s", scenario, err, out)
	}
}

func lookNode(t *testing.T) string {
	t.Helper()
	path, err := exec.LookPath("node")
	if err == nil {
		return path
	}
	if os.Getenv("CI") != "" {
		t.Fatal("node is required for page behavior tests")
	}
	t.Skip("node not found")
	return ""
}
