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

package creds

import (
	"errors"
	"os"
	"testing"

	"github.com/os-artificer/AiT/internal/pkg/platform"
)

func TestSessionUnlock_RoundTrip(t *testing.T) {
	UseFileBackend(t)

	const id = "sess-1"
	const secret = "unlock-secret"
	if err := SetSessionUnlock(id, secret); err != nil {
		t.Fatal(err)
	}

	got, err := GetSessionUnlock(id)
	if err != nil || got != secret {
		t.Fatalf("got=%q err=%v", got, err)
	}

	path, err := platform.SessionUnlockPath()
	if err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("mode=%o want 0600", info.Mode().Perm())
	}

	if err := DeleteSessionUnlock(id); err != nil {
		t.Fatal(err)
	}
	if _, err := GetSessionUnlock(id); !errors.Is(err, ErrNotFound) {
		t.Fatalf("after delete want ErrNotFound, got %v", err)
	}
}

func TestSessionUnlock_Missing(t *testing.T) {
	UseFileBackend(t)

	if _, err := GetSessionUnlock("missing"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}
