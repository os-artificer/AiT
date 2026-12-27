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

package plugin

import (
	"context"
	"strings"
	"testing"

	"github.com/os-artificer/AiT/internal/pkg/aitplugin"
	"github.com/os-artificer/AiT/internal/web/tool"
)

func TestNew_SpecFromManifest(t *testing.T) {
	item := New(aitplugin.Plugin{Manifest: aitplugin.Manifest{
		Name:     "img",
		Binary:   "aitimg",
		Short:    "Extract image metadata",
		Usage:    "img [flags] <image-path>",
		Examples: []string{"img photo.jpg"},
	}})
	spec := item.Spec()
	if spec.ID != "img" || spec.Title != titleRun || spec.Tool != "img" || spec.Kind != tool.KindExternalAIT {
		t.Fatalf("spec=%v", spec)
	}
	if len(spec.Fields) != 2 || spec.Fields[0].Name != fieldArgs || spec.Fields[1].Name != fieldStdin {
		t.Fatalf("fields=%v", spec.Fields)
	}
	if !strings.Contains(spec.Description, "Extract image metadata") || !strings.Contains(spec.Description, "img photo.jpg") {
		t.Fatalf("description=%q", spec.Description)
	}
}

func TestParseArgLine_QuotedAndEmpty(t *testing.T) {
	got, err := parseArgLine(` --json "photo.jpg" `)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(got, " ") != "--json photo.jpg" {
		t.Fatalf("args=%v", got)
	}
	empty, err := parseArgLine("  ")
	if err != nil || empty != nil {
		t.Fatalf("empty=%v err=%v", empty, err)
	}
}

func TestRun_RejectsUnclosedQuote(t *testing.T) {
	item := New(aitplugin.Plugin{Manifest: aitplugin.Manifest{Name: "img", Binary: "aitimg"}})
	_, err := item.Run(context.Background(), tool.Input{fieldArgs: `"oops`})
	if err == nil || !strings.Contains(err.Error(), "unclosed quote") {
		t.Fatalf("err=%v", err)
	}
}
