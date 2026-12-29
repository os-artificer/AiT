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

package assets

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDirBeside_ResolvesPluginSymlink(t *testing.T) {
	root := t.TempDir()
	binDir := filepath.Join(root, "bin")
	pluginDir := filepath.Join(binDir, "plugins", "ui")
	if err := os.MkdirAll(pluginDir, 0o755); err != nil {
		t.Fatal(err)
	}
	realExe := filepath.Join(binDir, "aitui")
	if err := os.WriteFile(realExe, []byte("exe"), 0o755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(pluginDir, "aitui")
	if err := os.Symlink(filepath.Join("..", "..", "aitui"), link); err != nil {
		t.Skip("symlink not available")
	}

	fromBin, err := DirBeside(realExe)
	if err != nil {
		t.Fatal(err)
	}
	fromPlugin, err := DirBeside(link)
	if err != nil {
		t.Fatal(err)
	}
	realBin, err := filepath.EvalSymlinks(binDir)
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(realBin, staticDirName)
	if fromBin != want || fromPlugin != want {
		t.Fatalf("bin=%q plugin=%q want=%q", fromBin, fromPlugin, want)
	}
}

func TestOpen_RejectsMissingAndEscapedNames(t *testing.T) {
	dir := t.TempDir()
	if _, err := Open(dir); err == nil {
		t.Fatal("missing files must fail")
	}
	writeStatic(t, dir)
	src, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	disk, ok := src.(diskSource)
	if !ok {
		t.Fatalf("source=%T", src)
	}
	if _, err := disk.read("../index.html"); err == nil {
		t.Fatal("escaped name must fail")
	}
	if _, err := disk.read("secret.txt"); err == nil {
		t.Fatal("unknown name must fail")
	}
}

func writeStatic(t *testing.T, dir string) {
	t.Helper()
	for _, name := range []string{IndexName, ScriptName, StyleName} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(name), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}
