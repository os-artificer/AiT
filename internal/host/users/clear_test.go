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

package users

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/os-artificer/AiT/internal/pkg/hostlogin"
)

func TestCLI_UsersClearRequiresKind(t *testing.T) {
	cmd := New()
	cmd.SetArgs([]string{"--clear", "--force"})
	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "Try:") {
		t.Fatalf("%v", err)
	}
}

func TestCLI_UsersClearSessionRejected(t *testing.T) {
	cmd := New()
	cmd.SetArgs([]string{"--clear", "--kind", "session", "--force"})
	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected error")
	}
	if !errors.Is(err, hostlogin.ErrClearSession) {
		t.Fatalf("err=%v", err)
	}
}

func TestCLI_UsersClearRejectsJSON(t *testing.T) {
	cmd := New()
	cmd.SetArgs([]string{"--clear", "--kind", "failed", "--json", "--force"})
	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "Try:") {
		t.Fatalf("%v", err)
	}
}

func TestCLI_UsersClearForceMock(t *testing.T) {
	dir := t.TempDir()
	wtmp := filepath.Join(dir, "wtmp")
	btmp := filepath.Join(dir, "btmp")
	_ = os.WriteFile(wtmp, []byte("x"), 0o600)
	_ = os.WriteFile(btmp, []byte("y"), 0o600)

	oldClear, oldTargets := clearFn, clearTargetsFn
	t.Cleanup(func() {
		clearFn, clearTargetsFn = oldClear, oldTargets
	})
	clearTargetsFn = func(kind string) ([]hostlogin.ClearedTarget, error) {
		return hostlogin.ResolveClearTargets(kind, wtmp, btmp)
	}
	clearFn = func(ctx context.Context, kind string) (hostlogin.ClearResult, error) {
		return hostlogin.ClearWith(ctx, kind, func(k string) ([]hostlogin.ClearedTarget, error) {
			return hostlogin.ResolveClearTargets(k, wtmp, btmp)
		})
	}

	cmd := New()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetArgs([]string{"--clear", "--kind", "failed", "--force"})
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "cleared failed:") {
		t.Fatalf("%s", out.String())
	}
	st, err := os.Stat(btmp)
	if err != nil || st.Size() != 0 {
		t.Fatalf("btmp size=%v err=%v", st.Size(), err)
	}
}
