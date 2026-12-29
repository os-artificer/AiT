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

package cmdkit

import (
	"reflect"
	"testing"
)

func TestParseLeafArgv_KeepsDashText(t *testing.T) {
	got, err := ParseLeafArgv([]string{"- a"})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, []string{"- a"}) {
		t.Fatalf("got=%q", got)
	}
}

func TestParseLeafArgv_KeepsYAMLMarker(t *testing.T) {
	got, err := ParseLeafArgv([]string{"---"})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, []string{"---"}) {
		t.Fatalf("got=%q", got)
	}
}

func TestParseLeafArgv_RejectsUnknownLongFlag(t *testing.T) {
	_, err := ParseLeafArgv([]string{"--nope"})
	if err == nil {
		t.Fatal("expected unknown flag")
	}
	if err.Error() != "unknown flag: --nope" {
		t.Fatalf("err=%v", err)
	}
}

func TestParseLeafArgv_KeepsLiteralDashDash(t *testing.T) {
	got, err := ParseLeafArgv([]string{"--", "--"})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, []string{"--"}) {
		t.Fatalf("got=%q", got)
	}
}

func TestParseLeafArgv_KeepsFlagTextAfterSeparator(t *testing.T) {
	got, err := ParseLeafArgv([]string{"--", "--nope"})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, []string{"--nope"}) {
		t.Fatalf("got=%q", got)
	}
}

func TestLeafHelpRequested_StopsAtSeparator(t *testing.T) {
	if !LeafHelpRequested([]string{"--minify", "--help"}) {
		t.Fatal("expected help before separator")
	}
	if LeafHelpRequested([]string{"--", "--help"}) {
		t.Fatal("help after separator should stay positional")
	}
}
