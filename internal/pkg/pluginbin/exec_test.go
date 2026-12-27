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

package pluginbin_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"testing"

	"github.com/os-artificer/AiT/internal/pkg/pluginbin"
	"github.com/os-artificer/AiT/internal/pkg/toolname"
)

const (
	captureHelperEnv = "AITUI_PLUGINBIN_CAPTURE_HELPER"
	captureHelperOut = "pluginbin-captured-ok"
)

func TestHelperCaptureProcess(t *testing.T) {
	if os.Getenv(captureHelperEnv) != "1" {
		return
	}
	_, _ = os.Stdout.WriteString(captureHelperOut)
	os.Exit(0)
}

func TestExecPath_ForwardsPluginCMD(t *testing.T) {
	t.Cleanup(func() { pluginbin.SetRunner(nil) })

	var gotCMD string
	pluginbin.SetRunner(func(_ context.Context, _ string, _ []string, pluginCMD string) error {
		gotCMD = pluginCMD
		return nil
	})

	if err := pluginbin.ExecPath(context.Background(), "/bin/tool", []string{"tool"}, toolname.Log, nil, io.Discard, io.Discard); err != nil {
		t.Fatal(err)
	}
	if gotCMD != toolname.Log {
		t.Fatalf("pluginCMD=%q want %q", gotCMD, toolname.Log)
	}
}

func TestExecPath_UsesRunner(t *testing.T) {
	t.Cleanup(func() { pluginbin.SetRunner(nil) })

	called := false
	pluginbin.SetRunner(func(_ context.Context, path string, argv []string, _ string) error {
		called = true
		if path != "/bin/tool" || argv[0] != "tool" {
			t.Fatalf("path=%q argv=%v", path, argv)
		}
		return nil
	})

	err := pluginbin.ExecPath(context.Background(), "/bin/tool", []string{"tool", "--help"}, "", nil, io.Discard, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	if !called {
		t.Fatal("runner not called")
	}
}

func TestExecPath_RunnerError(t *testing.T) {
	t.Cleanup(func() { pluginbin.SetRunner(nil) })
	want := errors.New("boom")
	pluginbin.SetRunner(func(context.Context, string, []string, string) error { return want })
	if err := pluginbin.ExecPath(context.Background(), "p", []string{"p"}, "", nil, nil, nil); !errors.Is(err, want) {
		t.Fatalf("err = %v", err)
	}
}

func TestExecCaptured_IgnoresRunner(t *testing.T) {
	t.Cleanup(func() { pluginbin.SetRunner(nil) })
	t.Setenv(captureHelperEnv, "1")
	pluginbin.SetRunner(func(context.Context, string, []string, string) error {
		t.Fatal("runner must not be used")
		return nil
	})
	var stdout bytes.Buffer
	argv := []string{os.Args[0], "-test.run=^TestHelperCaptureProcess$"}
	err := pluginbin.ExecCaptured(context.Background(), os.Args[0], argv, "", nil, &stdout, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	if stdout.String() != captureHelperOut {
		t.Fatalf("stdout=%q", stdout.String())
	}
}

func TestSetRunner_ReturnsPrevious(t *testing.T) {
	t.Cleanup(func() { pluginbin.SetRunner(nil) })
	first := pluginbin.Runner(func(context.Context, string, []string, string) error { return nil })
	prev := pluginbin.SetRunner(first)
	if prev != nil {
		t.Fatal("expected nil previous")
	}
	second := pluginbin.Runner(func(context.Context, string, []string, string) error { return errors.New("x") })
	got := pluginbin.SetRunner(second)
	if got == nil {
		t.Fatal("expected previous runner")
	}
}
