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

package aiui

import (
	"bytes"
	"strings"
	"testing"

	"github.com/os-artificer/AiT/internal/pkg/aitplugin"
	"github.com/os-artificer/AiT/internal/pkg/toolname"
)

func TestCLI_NoArgsHelp(t *testing.T) {
	var out, errBuf bytes.Buffer
	if err := ExecuteWriters(nil, &out, &errBuf); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "Usage:") || !strings.Contains(out.String(), "serve") {
		t.Fatalf("help=%s", out.String())
	}
}

// TestCLI_HelpExamplesFooter covers WT13 for root and serve help.
func TestCLI_HelpExamplesFooter(t *testing.T) {
	for _, args := range [][]string{{"--help"}, {"serve", "--help"}} {
		var out, errBuf bytes.Buffer
		if err := ExecuteWriters(args, &out, &errBuf); err != nil {
			t.Fatal(err)
		}
		text := out.String()
		if !strings.Contains(text, "Usage:") || !strings.Contains(text, "Examples:") {
			t.Fatalf("args=%v help=%s", args, text)
		}
		if !strings.Contains(text, "-h, --help") {
			t.Fatalf("args=%v missing footer: %s", args, text)
		}
		wantStatic := len(args) == 2 && helpWantsStaticDir()
		if strings.Contains(text, "--static-dir") != wantStatic {
			t.Fatalf("args=%v static-dir help=%s", args, text)
		}
	}
}

func TestCLI_Manifest(t *testing.T) {
	var out, errBuf bytes.Buffer
	if err := ExecuteWriters([]string{aitplugin.ManifestArg}, &out, &errBuf); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), `"binary": "aitui"`) {
		t.Fatalf("manifest=%s", out.String())
	}
	if toolname.UI != "ui" || toolname.AITUI != "aitui" {
		t.Fatalf("names %s %s", toolname.UI, toolname.AITUI)
	}
}

// TestCLI_ServeRejectsNonLoopback covers WT2 from the serve command.
func TestCLI_ServeRejectsNonLoopback(t *testing.T) {
	var out, errBuf bytes.Buffer
	err := ExecuteWriters([]string{"serve", "--listen", "0.0.0.0:8765"}, &out, &errBuf)
	if err == nil {
		t.Fatal("expected listen rejection")
	}
	if !strings.Contains(err.Error(), "Try:") {
		t.Fatalf("err=%v", err)
	}
}

func TestCLI_UnknownCommand(t *testing.T) {
	var out, errBuf bytes.Buffer
	err := ExecuteWriters([]string{"nope"}, &out, &errBuf)
	if err == nil || !strings.Contains(err.Error(), "unknown command") {
		t.Fatalf("err=%v", err)
	}
	msg := err.Error()
	if !strings.Contains(msg, "Try:") || !strings.Contains(msg, toolname.UICLI("--help")) || !strings.Contains(msg, toolname.UICLI("serve")) {
		t.Fatalf("err=%v", err)
	}
}

func TestCLI_Version(t *testing.T) {
	var out, errBuf bytes.Buffer
	if err := ExecuteWriters([]string{"version"}, &out, &errBuf); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "Version:") {
		t.Fatalf("%q", out.String())
	}
}

func TestCLI_VersionFlag(t *testing.T) {
	var out, errBuf bytes.Buffer
	if err := ExecuteWriters([]string{"-V"}, &out, &errBuf); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "Version:") {
		t.Fatalf("%q", out.String())
	}
}
