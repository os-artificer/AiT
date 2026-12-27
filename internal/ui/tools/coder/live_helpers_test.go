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

package coder

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/os-artificer/AiT/internal/pkg/toolname"
)

func lookCoder(t *testing.T) string {
	t.Helper()
	if path := findCoderBinary(t); path != "" {
		return path
	}
	return buildCoder(t)
}

func findCoderBinary(t *testing.T) string {
	t.Helper()
	if path, err := exec.LookPath(toolname.AITCoder); err == nil {
		return path
	}
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	name := coderBinaryName()
	for dir := wd; dir != filepath.Dir(dir); dir = filepath.Dir(dir) {
		candidate := filepath.Join(dir, "bin", name)
		if _, err := os.Stat(candidate); err == nil {
			return candidate
		}
	}
	return ""
}

func buildCoder(t *testing.T) string {
	t.Helper()
	out := filepath.Join(t.TempDir(), coderBinaryName())
	cmd := exec.Command("go", "build", "-o", out, "./cmd/coder")
	cmd.Dir = moduleRoot(t)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go build %s: %v\n%s", toolname.AITCoder, err, output)
	}
	return out
}

func moduleRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for dir := wd; dir != filepath.Dir(dir); dir = filepath.Dir(dir) {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
	}
	t.Fatal("go.mod not found")
	return ""
}

func coderBinaryName() string {
	if runtime.GOOS == "windows" {
		return toolname.AITCoder + ".exe"
	}
	return toolname.AITCoder
}
