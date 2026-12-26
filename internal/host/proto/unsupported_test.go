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

package proto

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/os-artificer/AiT/internal/pkg/appinit"
	"github.com/os-artificer/AiT/internal/pkg/hoststats"
)

func TestCLI_ProtoUnsupportedHint(t *testing.T) {
	hoststats.UseHostMetrics(nil)
	t.Cleanup(appinit.BindForTest)

	cmd := New()
	var out, errBuf bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&errBuf)
	cmd.SetArgs(nil)
	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected error")
	}
	if !errors.Is(err, hoststats.ErrHostMetricsUnsupported) {
		t.Fatalf("err=%v", err)
	}
	msg := err.Error()
	if !strings.Contains(msg, "Try:") {
		t.Fatalf("missing Try: %s", msg)
	}
	if !strings.Contains(msg, "sources") {
		t.Fatalf("missing sources Try: %s", msg)
	}
	if !strings.Contains(msg, "not supported") {
		t.Fatalf("missing unsupported prose: %s", msg)
	}
}
