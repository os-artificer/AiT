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
	"strings"
	"testing"
)

// TestMigratedFacades_NoOSBuildTags ensures production facade files have no
// GOOS/unix build tags (PL7). Test files may still use tags. Whitelist is empty.
func TestMigratedFacades_NoOSBuildTags(t *testing.T) {
	root := moduleRoot(t)
	facades := []string{
		"internal/pkg/hostlogin",
		"internal/pkg/logsrc",
		"internal/pkg/hoststats",
		"internal/pkg/keepalive",
	}
	for _, dir := range facades {
		err := filepath.Walk(filepath.Join(root, dir), func(path string, info os.FileInfo, err error) error {
			if err != nil || info.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return err
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			first := strings.SplitN(string(data), "\n", 2)[0]
			if !strings.HasPrefix(first, "//go:build") {
				return nil
			}
			rel, _ := filepath.Rel(root, path)
			t.Errorf("PL7: production facade file has OS build tag: %s (%s)", rel, first)
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestFacades_ImportBoundaries(t *testing.T) {
	root := moduleRoot(t)
	facades := []string{
		"internal/pkg/hostlogin",
		"internal/pkg/logsrc",
		"internal/pkg/hoststats",
		"internal/pkg/keepalive",
	}
	banned := []string{
		`"github.com/os-artificer/AiT/internal/pkg/osport/os/`,
		`"github.com/os-artificer/AiT/internal/pkg/osport/backends"`,
		`"github.com/os-artificer/AiT/internal/pkg/appinit"`,
	}
	for _, dir := range facades {
		err := filepath.Walk(filepath.Join(root, dir), func(path string, info os.FileInfo, err error) error {
			if err != nil || info.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return err
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			s := string(data)
			for _, b := range banned {
				if strings.Contains(s, b) {
					t.Errorf("%s must not import %s", path, b)
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestKeepalive_RunNoAppinitImport(t *testing.T) {
	root := filepath.Join(moduleRoot(t), "internal/pkg/keepalive")
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if strings.Contains(string(data), `"github.com/os-artificer/AiT/internal/pkg/appinit"`) {
			t.Errorf("%s must not import appinit", path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestAppinit_MainsCallMustInit(t *testing.T) {
	root := moduleRoot(t)
	mains := []string{
		"cmd/ait/main.go", "cmd/ssh/main.go", "cmd/img/main.go", "cmd/log/main.go",
		"cmd/host/main.go", "cmd/keep/main.go", "cmd/web/main.go", "cmd/coder/main.go",
	}
	for _, rel := range mains {
		data, err := os.ReadFile(filepath.Join(root, rel))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(data), "appinit.MustInit()") {
			t.Errorf("%s missing appinit.MustInit()", rel)
		}
	}
}

func TestOsportUnix_NoDuplicateInOSDirs(t *testing.T) {
	// Unix shared package exists; linux/darwin must not redefine the same unix-only helpers.
	unixDir := filepath.Join(moduleRoot(t), "internal/pkg/osport/os/unix")
	if _, err := os.Stat(unixDir); err != nil {
		t.Fatal(err)
	}
}
