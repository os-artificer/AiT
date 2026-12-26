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

package users_test

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// HU12: guide mentions privilege / privacy for users.
func TestGuide_UsersPrivilege(t *testing.T) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("caller")
	}
	root := filepath.Clean(filepath.Join(filepath.Dir(file), "../../.."))
	body, err := os.ReadFile(filepath.Join(root, "docs/guide/aihost.md"))
	if err != nil {
		t.Fatal(err)
	}
	s := string(body)
	for _, want := range []string{"users", "提权", "口令", "btmp", "--kind", "--clear", "wtmpdb", "macOS"} {
		if !strings.Contains(s, want) {
			t.Fatalf("guide missing %q", want)
		}
	}
}
