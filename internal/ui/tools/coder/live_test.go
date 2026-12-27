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
	"os"
	"path/filepath"
	"testing"

	"github.com/os-artificer/AiT/internal/pkg/aitplugin"
	"github.com/os-artificer/AiT/internal/ui/tool"
)

func TestRun_RealCoderJSONFormat(t *testing.T) {
	bin := lookCoder(t)
	dir := filepath.Dir(bin)
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	aitplugin.ResetDiscoverForTest()
	t.Cleanup(aitplugin.ResetDiscoverForTest)
	ResetRunForTest()

	result, err := toolByID(t, idJSONFormat).Run(context.Background(), tool.Input{fieldInput: `{"b":1,"a":2}`})
	if err != nil {
		t.Fatal(err)
	}
	if result[resultOK] != true {
		t.Fatalf("result=%v", result)
	}
	stdout, _ := result[resultStdout].(string)
	if stdout != "{\n  \"a\": 2,\n  \"b\": 1\n}\n" {
		t.Fatalf("stdout=%q", stdout)
	}
}

func TestRun_RealCoderInvalidBase64(t *testing.T) {
	bin := lookCoder(t)
	dir := filepath.Dir(bin)
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	aitplugin.ResetDiscoverForTest()
	t.Cleanup(aitplugin.ResetDiscoverForTest)
	ResetRunForTest()

	result, err := toolByID(t, "base64.decode").Run(context.Background(), tool.Input{fieldInput: "%%%%"})
	if err != nil {
		t.Fatal(err)
	}
	if result[resultOK] != false || result[resultError] != msgInvalidBase64 {
		t.Fatalf("result=%v", result)
	}
}
