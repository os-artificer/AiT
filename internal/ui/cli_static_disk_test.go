//go:build uidisk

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

package aiui

import (
	"os"
	"path/filepath"
	"testing"
)

var helperStaticDir string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "aitui-static-")
	if err != nil {
		os.Exit(1)
	}
	srcDir := filepath.Join("assets", "static")
	for _, name := range []string{"index.html", "app.js", "app.css"} {
		data, readErr := os.ReadFile(filepath.Join(srcDir, name))
		if readErr != nil {
			_ = os.RemoveAll(dir)
			os.Exit(1)
		}
		if writeErr := os.WriteFile(filepath.Join(dir, name), data, 0o644); writeErr != nil {
			_ = os.RemoveAll(dir)
			os.Exit(1)
		}
	}
	helperStaticDir = dir
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

func helperServeArgs(addr string) []string {
	dir := helperStaticDir
	if dir == "" {
		dir = os.Getenv("AITUI_STATIC_DIR")
	}
	return []string{"serve", "--listen", addr, "--static-dir", dir}
}
