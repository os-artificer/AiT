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
	"os"
	"strings"
	"testing"

	"github.com/os-artificer/AiT/internal/pkg/aitplugin"
	"github.com/os-artificer/AiT/internal/pkg/pluginbin"
	"github.com/os-artificer/AiT/internal/ui/uiconst"
)

const (
	captureHelperEnv = "AITUI_CAPTURE_HELPER"
	captureHelperOut = "coder-captured-ok"
)

func TestHelperCaptureProcess(t *testing.T) {
	if os.Getenv(captureHelperEnv) != "1" {
		return
	}
	_, _ = os.Stdout.WriteString(captureHelperOut)
	os.Exit(0)
}

// TestRun_RejectsUIAndMissing covers WT5b.
func TestRun_RejectsUIAndMissing(t *testing.T) {
	ResetForTest()
	t.Cleanup(ResetForTest)
	_, err := Run(context.Background(), "ui", nil, "")
	if err == nil || !strings.Contains(err.Error(), "not allowed") {
		t.Fatalf("ui err=%v", err)
	}
	_, err = Run(context.Background(), "img", nil, "")
	if err == nil || !strings.Contains(err.Error(), "not allowed") {
		t.Fatalf("img err=%v", err)
	}
	SetLookupForTest(func(string) (aitplugin.Plugin, bool) { return aitplugin.Plugin{}, false })
	_, err = Run(context.Background(), "coder", nil, "")
	if err == nil || !strings.Contains(err.Error(), "not installed") {
		t.Fatalf("missing err=%v", err)
	}
}

func TestRun_RejectsDisallowedBinary(t *testing.T) {
	ResetForTest()
	t.Cleanup(ResetForTest)
	SetLookupForTest(func(string) (aitplugin.Plugin, bool) {
		return aitplugin.Plugin{Path: "/unused", Manifest: aitplugin.Manifest{Name: "coder", Binary: "aitssh"}}, true
	})
	_, err := Run(context.Background(), "coder", nil, "")
	if err == nil || !strings.Contains(err.Error(), `plugin "coder" is not allowed`) {
		t.Fatalf("binary err=%v", err)
	}
}

// TestRun_PassesArgsAndStdin covers WT5d for aitrun.
func TestRun_PassesArgsAndStdin(t *testing.T) {
	ResetForTest()
	t.Cleanup(ResetForTest)
	SetLookupForTest(func(string) (aitplugin.Plugin, bool) {
		return aitplugin.Plugin{Path: "/unused", Manifest: aitplugin.Manifest{Name: "coder", Binary: "aitcoder"}}, true
	})
	var gotArgv []string
	var gotStdin string
	SetExecForTest(func(_ context.Context, _ string, argv []string, pluginCMD string, in io.Reader, out, _ io.Writer) error {
		if pluginCMD != "coder" {
			t.Fatalf("pluginCMD=%q", pluginCMD)
		}
		gotArgv = append([]string{}, argv...)
		b, _ := io.ReadAll(in)
		gotStdin = string(b)
		_, _ = io.WriteString(out, "ok")
		return nil
	})
	got, err := Run(context.Background(), "coder", []string{"json", "format"}, "payload")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(gotArgv, " ") != "aitcoder json format" {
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
		return aitplugin.Plugin{Path: "/unused", Manifest: aitplugin.Manifest{Name: "coder", Binary: "aitcoder"}}, true
	})
	SetExecForTest(func(_ context.Context, _ string, _ []string, _ string, _ io.Reader, out, _ io.Writer) error {
		_, _ = out.Write([]byte(strings.Repeat("a", uiconst.MaxOutputBytes+8)))
		return nil
	})
	got, err := Run(context.Background(), "coder", nil, "")
	if err != nil {
		t.Fatal(err)
	}
	if !got.Truncated || len(got.Stdout) != uiconst.MaxOutputBytes {
		t.Fatalf("truncated=%v len=%d", got.Truncated, len(got.Stdout))
	}
}

func TestAllowed_CoderOnly(t *testing.T) {
	if Allowed("ui") || Allowed("aitui") || Allowed("") || Allowed("img") || Allowed("ssh") {
		t.Fatal("only coder must be allowed")
	}
	if !Allowed("coder") || !Allowed("aitcoder") {
		t.Fatal("coder must be allowed")
	}
}

// TestRun_CapturesDespiteTTYRunner covers WT15.
func TestRun_CapturesDespiteTTYRunner(t *testing.T) {
	ResetForTest()
	t.Cleanup(ResetForTest)
	t.Cleanup(func() { pluginbin.SetRunner(nil) })
	t.Setenv(captureHelperEnv, "1")
	pluginbin.SetRunner(func(context.Context, string, []string, string) error {
		t.Fatal("TTY runner must not run for UI capture")
		return nil
	})
	SetLookupForTest(func(string) (aitplugin.Plugin, bool) {
		return aitplugin.Plugin{Path: os.Args[0], Manifest: aitplugin.Manifest{Name: "coder", Binary: "aitcoder"}}, true
	})
	got, err := Run(context.Background(), "coder", []string{"-test.run=^TestHelperCaptureProcess$"}, "")
	if err != nil {
		t.Fatal(err)
	}
	if got.Stdout != captureHelperOut {
		t.Fatalf("stdout=%q", got.Stdout)
	}
}
