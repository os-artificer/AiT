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
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/os-artificer/AiT/internal/pkg/hostlogin"
)

func TestCLI_UsersHelp(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteHelp(&buf); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	for _, want := range []string{"Usage:", "Flags:", "Examples:", "--kind", "--json", "--clear", "--force", "wtmp", "users --kind session"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in:\n%s", want, out)
		}
	}
}

func TestCLI_UsersSessionEmptyOK(t *testing.T) {
	cmd := New()
	var out, errBuf bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&errBuf)
	cmd.SetArgs([]string{"--kind", "session", "--limit", "5"})
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "KIND") {
		t.Fatalf("missing header: %s", out.String())
	}
}

func TestCLI_UsersJSON(t *testing.T) {
	cmd := New()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetArgs([]string{"--kind", "session", "--json", "--limit", "5"})
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	var got map[string]json.RawMessage
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("json: %v\n%s", err, out.String())
	}
	if _, ok := got["time"]; !ok {
		t.Fatal("missing time")
	}
	if _, ok := got["records"]; !ok {
		t.Fatal("missing records")
	}
}

func TestCLI_UsersBadKind(t *testing.T) {
	cmd := New()
	var out, errBuf bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&errBuf)
	cmd.SetArgs([]string{"--kind", "nope"})
	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected error")
	}
	if !errors.Is(err, hostlogin.ErrInvalidKind) {
		t.Fatalf("err=%v", err)
	}
	msg := err.Error()
	if !strings.Contains(msg, "Try:") {
		t.Fatalf("missing Try: %s", msg)
	}
}

func TestCLI_UsersBadSince(t *testing.T) {
	cmd := New()
	cmd.SetArgs([]string{"--since", "nope"})
	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "Try:") {
		t.Fatalf("missing Try: %s", err)
	}
}

func TestCLI_UsersLoginLimitUser(t *testing.T) {
	cmd := New()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetArgs([]string{"--kind", "login", "--limit", "3"})
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	// header + up to 3 data rows
	if len(lines) > 4 {
		t.Fatalf("too many lines: %d\n%s", len(lines), out.String())
	}
}
