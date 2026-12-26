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

package aitrun

import (
	"context"
	"io"
	"strings"
	"testing"

	"github.com/os-artificer/AiT/internal/pkg/aitplugin"
	"github.com/os-artificer/AiT/internal/web/webconst"
)

// TestRun_RejectsWebAndMissing covers WT5b.
func TestRun_RejectsWebAndMissing(t *testing.T) {
	ResetForTest()
	t.Cleanup(ResetForTest)
	_, err := Run(context.Background(), "web", nil, "")
	if err == nil || !strings.Contains(err.Error(), "not allowed") {
		t.Fatalf("web err=%v", err)
	}
	SetLookupForTest(func(string) (aitplugin.Plugin, bool) { return aitplugin.Plugin{}, false })
	_, err = Run(context.Background(), "img", nil, "")
	if err == nil || !strings.Contains(err.Error(), "not installed") {
		t.Fatalf("missing err=%v", err)
	}
}

// TestRun_PassesArgsAndStdin covers WT5d for aitrun.
func TestRun_PassesArgsAndStdin(t *testing.T) {
	ResetForTest()
	t.Cleanup(ResetForTest)
	SetLookupForTest(func(string) (aitplugin.Plugin, bool) {
		return aitplugin.Plugin{Path: "/unused", Manifest: aitplugin.Manifest{Name: "img", Binary: "aitimg"}}, true
	})
	var gotArgv []string
	var gotStdin string
	SetExecForTest(func(_ context.Context, _ string, argv []string, pluginCMD string, in io.Reader, out, _ io.Writer) error {
		if pluginCMD != "img" {
			t.Fatalf("pluginCMD=%q", pluginCMD)
		}
		gotArgv = append([]string{}, argv...)
		b, _ := io.ReadAll(in)
		gotStdin = string(b)
		_, _ = io.WriteString(out, "ok")
		return nil
	})
	got, err := Run(context.Background(), "img", []string{"--json", "photo.jpg"}, "payload")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(gotArgv, " ") != "aitimg --json photo.jpg" {
		t.Fatalf("argv=%v", gotArgv)
	}
	if gotStdin != "payload" {
		t.Fatalf("stdin=%q", gotStdin)
	}
	if got.Stdout != "ok" {
		t.Fatalf("stdout=%q", got.Stdout)
	}
}

// TestRun_TruncatesOutput covers WT5e for aitrun.
func TestRun_TruncatesOutput(t *testing.T) {
	ResetForTest()
	t.Cleanup(ResetForTest)
	SetLookupForTest(func(string) (aitplugin.Plugin, bool) {
		return aitplugin.Plugin{Path: "/unused", Manifest: aitplugin.Manifest{Name: "img", Binary: "aitimg"}}, true
	})
	SetExecForTest(func(_ context.Context, _ string, _ []string, _ string, _ io.Reader, out, _ io.Writer) error {
		_, _ = out.Write([]byte(strings.Repeat("a", webconst.MaxOutputBytes+8)))
		return nil
	})
	got, err := Run(context.Background(), "img", nil, "")
	if err != nil {
		t.Fatal(err)
	}
	if !got.Truncated || len(got.Stdout) != webconst.MaxOutputBytes {
		t.Fatalf("truncated=%v len=%d", got.Truncated, len(got.Stdout))
	}
}

func TestAllowed_SkipsWebOnly(t *testing.T) {
	if Allowed("web") || Allowed("aitweb") || Allowed("") {
		t.Fatal("web must be excluded")
	}
	if !Allowed("img") || !Allowed("ssh") {
		t.Fatal("discovered ait plugins must be allowed")
	}
}
