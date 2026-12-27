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

package coder

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/os-artificer/AiT/internal/pkg/coderfail"
	"github.com/os-artificer/AiT/internal/ui/aitrun"
	"github.com/os-artificer/AiT/internal/ui/tool"
)

var errPluginFailed = errors.New("plugin \"coder\" failed: exit status 1")

func TestTools_CatalogShape(t *testing.T) {
	list := Tools()
	if len(list) != 22 {
		t.Fatalf("len=%d", len(list))
	}
	spec := list[0].Spec()
	if spec.Group == "" || spec.Tool != "coder" || spec.Kind != tool.KindExternalAIT {
		t.Fatalf("spec=%v", spec)
	}
	if len(spec.Fields) == 0 || spec.Fields[0].Name != fieldInput {
		t.Fatalf("fields=%v", spec.Fields)
	}
}

func TestBuildArgv_Flags(t *testing.T) {
	got := BuildArgvForTest("base64.encode", nil)
	if !reflect.DeepEqual(got, []string{"base64", "encode"}) {
		t.Fatalf("base64=%v", got)
	}
	got = BuildArgvForTest(idJSONFormat, map[string]string{fieldMinify: valueTrue})
	if !reflect.DeepEqual(got, []string{"json", "format", flagMinify}) {
		t.Fatalf("json=%v", got)
	}
	got = BuildArgvForTest(idURLEncode, map[string]string{fieldMode: modeForm})
	if !reflect.DeepEqual(got, []string{"url", "encode", flagForm}) {
		t.Fatalf("url=%v", got)
	}
}

func TestRun_PassesStdinAndShowsHex(t *testing.T) {
	ResetRunForTest()
	t.Cleanup(ResetRunForTest)
	var gotPlugin, gotStdin string
	var gotArgv []string
	SetRunForTest(func(_ context.Context, plugin string, args []string, stdin string) (aitrun.Result, error) {
		gotPlugin = plugin
		gotArgv = append([]string{}, args...)
		gotStdin = stdin
		return aitrun.Result{Stdout: string([]byte{0xff, 0xfe})}, nil
	})

	var target tool.Tool
	for _, item := range Tools() {
		if item.Spec().ID == "base64.decode" {
			target = item
			break
		}
	}
	if target == nil {
		t.Fatal("missing base64.decode")
	}
	result, err := target.Run(context.Background(), tool.Input{fieldInput: "////"})
	if err != nil {
		t.Fatal(err)
	}
	if gotPlugin != "coder" || gotStdin != "////" || !reflect.DeepEqual(gotArgv, []string{"base64", "decode"}) {
		t.Fatalf("plugin=%s argv=%v stdin=%q", gotPlugin, gotArgv, gotStdin)
	}
	if result[resultStdout] != "" || result[resultStdoutHex] != "ff fe" {
		t.Fatalf("result=%v", result)
	}
}

func TestRun_HidesCLIError(t *testing.T) {
	ResetRunForTest()
	t.Cleanup(ResetRunForTest)
	SetRunForTest(func(_ context.Context, _ string, _ []string, _ string) (aitrun.Result, error) {
		stderr := coderfail.InvalidBase2 + "\n\nPass Base2 text.\n\nTry:\n  aitcoder base2 decode '01101000'\n"
		return aitrun.Result{Stderr: stderr}, errPluginFailed
	})

	result, err := toolByID(t, "bin.decode").Run(context.Background(), tool.Input{fieldInput: "hello"})
	if err != nil {
		t.Fatal(err)
	}
	if result[resultOK] != false || result[resultError] != msgInvalidBin {
		t.Fatalf("result=%v", result)
	}
	if result[resultStderr] != "" {
		t.Fatalf("stderr=%v", result[resultStderr])
	}
	if strings.Contains(result[resultError].(string), "Try:") || strings.Contains(result[resultError].(string), "plugin") {
		t.Fatalf("cli error leaked: %v", result[resultError])
	}
}

func TestRun_DecodeCrashIsNotInvalidInput(t *testing.T) {
	ResetRunForTest()
	t.Cleanup(ResetRunForTest)
	SetRunForTest(func(_ context.Context, _ string, _ []string, _ string) (aitrun.Result, error) {
		return aitrun.Result{Stderr: "signal: killed"}, errPluginFailed
	})

	result, err := toolByID(t, "hex.decode").Run(context.Background(), tool.Input{fieldInput: "0xfa"})
	if err != nil {
		t.Fatal(err)
	}
	if result[resultError] != msgFailed {
		t.Fatalf("result=%v", result)
	}
}

func TestRun_EmptyInputMessage(t *testing.T) {
	ResetRunForTest()
	t.Cleanup(ResetRunForTest)
	SetRunForTest(func(_ context.Context, _ string, _ []string, _ string) (aitrun.Result, error) {
		return aitrun.Result{Stderr: coderfail.EmptyInput + "\n\nPass text as an argument, or from a pipe or redirect.\n"}, errPluginFailed
	})

	result, err := toolByID(t, "json.format").Run(context.Background(), tool.Input{fieldInput: ""})
	if err != nil {
		t.Fatal(err)
	}
	if result[resultError] != msgEmptyInput {
		t.Fatalf("result=%v", result)
	}
}

func toolByID(t *testing.T, id string) tool.Tool {
	t.Helper()
	for _, item := range Tools() {
		if item.Spec().ID == id {
			return item
		}
	}
	t.Fatalf("missing %s", id)
	return nil
}
