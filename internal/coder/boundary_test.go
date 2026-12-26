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

package aicoder

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCoder_NoProductAppImports(t *testing.T) {
	root := moduleRoot(t)
	banned := []string{
		`"github.com/os-artificer/AiT/internal/ssh"`,
		`"github.com/os-artificer/AiT/internal/img"`,
		`"github.com/os-artificer/AiT/internal/log"`,
		`"github.com/os-artificer/AiT/internal/host"`,
		`"github.com/os-artificer/AiT/internal/ait"`,
		`"github.com/os-artificer/AiT/internal/web"`,
	}
	err := filepath.Walk(filepath.Join(root, "internal/coder"), func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		text := string(data)
		for _, b := range banned {
			if strings.Contains(text, b) {
				t.Errorf("%s imports %s", path, b)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func moduleRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found")
		}
		dir = parent
	}
}
