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

package osport_test

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

func moduleRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("caller")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(file), "../../.."))
}

func TestOsport_NoNegativeGOOSTags(t *testing.T) {
	root := filepath.Join(moduleRoot(t), "internal/pkg/osport")
	neg := regexp.MustCompile(`(?m)^//go:build.*!(linux|darwin|windows|unix)`)
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if neg.Match(data) {
			t.Errorf("negative GOOS build tag in %s", path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	appinitRoot := filepath.Join(moduleRoot(t), "internal/pkg/appinit")
	err = filepath.Walk(appinitRoot, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if neg.Match(data) {
			t.Errorf("negative GOOS build tag in %s", path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestOsport_NoRemoteGuestPackages(t *testing.T) {
	root := filepath.Join(moduleRoot(t), "internal/pkg/osport")
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		s := string(data)
		for _, bad := range []string{
			`"github.com/os-artificer/AiT/internal/pkg/lrzsz"`,
			`"github.com/os-artificer/AiT/internal/pkg/tmux"`,
		} {
			if strings.Contains(s, bad) {
				t.Errorf("%s imports remote guest package %s", path, bad)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestOsport_ImportBoundaries(t *testing.T) {
	root := filepath.Join(moduleRoot(t), "internal/pkg/osport")
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		// Only the root package (not backends/ or os/) must avoid product imports.
		if strings.Contains(rel, string(filepath.Separator)) {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		s := string(data)
		for _, bad := range []string{
			`"github.com/os-artificer/AiT/internal/pkg/hostlogin"`,
			`"github.com/os-artificer/AiT/internal/pkg/logsrc"`,
			`"github.com/os-artificer/AiT/internal/pkg/hoststats"`,
			`"github.com/os-artificer/AiT/internal/pkg/keepalive"`,
			`"github.com/os-artificer/AiT/internal/pkg/appinit"`,
		} {
			if strings.Contains(s, bad) {
				t.Errorf("osport root %s must not import %s", path, bad)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
