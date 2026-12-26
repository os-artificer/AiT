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

package hostlogin

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestClearWith_LoginFailed(t *testing.T) {
	dir := t.TempDir()
	wtmp := filepath.Join(dir, "wtmp")
	btmp := filepath.Join(dir, "btmp")
	if err := os.WriteFile(wtmp, []byte("xxxx"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(btmp, []byte("yyyyyyyy"), 0o600); err != nil {
		t.Fatal(err)
	}
	targets := func(kind string) ([]ClearedTarget, error) {
		return ClearTargetsForKind(kind, wtmp, btmp)
	}

	res, err := ClearWith(context.Background(), KindFailed, targets)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Cleared) != 1 || res.Cleared[0].Kind != KindFailed {
		t.Fatalf("%+v", res)
	}
	if st, err := os.Stat(btmp); err != nil || st.Size() != 0 {
		t.Fatalf("btmp size=%v err=%v", st.Size(), err)
	}
	if st, _ := os.Stat(wtmp); st.Size() == 0 {
		t.Fatal("wtmp should be unchanged")
	}

	res, err = ClearWith(context.Background(), KindLogin, targets)
	if err != nil {
		t.Fatal(err)
	}
	if st, err := os.Stat(wtmp); err != nil || st.Size() != 0 {
		t.Fatalf("wtmp size=%v err=%v", st.Size(), err)
	}
	_ = res
}

func TestClearWith_AllPreflightNoPartial(t *testing.T) {
	dir := t.TempDir()
	wtmp := filepath.Join(dir, "wtmp")
	btmp := filepath.Join(dir, "missing-btmp")
	if err := os.WriteFile(wtmp, []byte("payload"), 0o600); err != nil {
		t.Fatal(err)
	}
	targets := func(kind string) ([]ClearedTarget, error) {
		return ClearTargetsForKind(kind, wtmp, btmp)
	}
	_, err := ClearWith(context.Background(), KindAll, targets)
	if !errors.Is(err, ErrClearTarget) {
		t.Fatalf("err=%v", err)
	}
	st, err := os.Stat(wtmp)
	if err != nil {
		t.Fatal(err)
	}
	if st.Size() == 0 {
		t.Fatal("wtmp must not be truncated when btmp preflight fails")
	}
}

func TestClearWith_AllOK(t *testing.T) {
	dir := t.TempDir()
	wtmp := filepath.Join(dir, "wtmp")
	btmp := filepath.Join(dir, "btmp")
	_ = os.WriteFile(wtmp, []byte("a"), 0o600)
	_ = os.WriteFile(btmp, []byte("b"), 0o600)
	targets := func(kind string) ([]ClearedTarget, error) {
		return ClearTargetsForKind(kind, wtmp, btmp)
	}
	res, err := ClearWith(context.Background(), KindAll, targets)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Cleared) != 2 {
		t.Fatalf("%+v", res)
	}
	for _, p := range []string{wtmp, btmp} {
		st, err := os.Stat(p)
		if err != nil || st.Size() != 0 {
			t.Fatalf("%s size=%v err=%v", p, st.Size(), err)
		}
	}
}

func TestClearWith_SessionRejected(t *testing.T) {
	_, err := ClearWith(context.Background(), KindSession, func(string) ([]ClearedTarget, error) {
		t.Fatal("targets must not be called")
		return nil, nil
	})
	if !errors.Is(err, ErrClearSession) {
		t.Fatalf("err=%v", err)
	}
}

func TestClearWith_ENOENT(t *testing.T) {
	dir := t.TempDir()
	missing := filepath.Join(dir, "nope")
	_, err := ClearWith(context.Background(), KindLogin, func(string) ([]ClearedTarget, error) {
		return []ClearedTarget{{Kind: KindLogin, Path: missing}}, nil
	})
	if !errors.Is(err, ErrClearTarget) {
		t.Fatalf("err=%v", err)
	}
}
