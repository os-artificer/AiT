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
	"errors"
	"strings"
	"testing"

	"github.com/os-artificer/AiT/internal/pkg/appinit"
	"github.com/os-artificer/AiT/internal/pkg/hostlogin"
)

func TestCLI_UsersListUnsupportedHint(t *testing.T) {
	hostlogin.UseLoginList(nil)
	t.Cleanup(appinit.BindForTest)

	cmd := New()
	var out, errBuf bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&errBuf)
	cmd.SetArgs([]string{"--kind", "session"})
	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected error")
	}
	if !errors.Is(err, hostlogin.ErrListUnsupported) {
		t.Fatalf("err=%v", err)
	}
	msg := err.Error()
	if !strings.Contains(msg, "Try:") {
		t.Fatalf("missing Try: %s", msg)
	}
	if !strings.Contains(msg, "users --help") {
		t.Fatalf("missing users --help Try: %s", msg)
	}
	if strings.Contains(msg, "permission") {
		t.Fatalf("must not use permission hint: %s", msg)
	}
}
