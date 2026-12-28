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

package tools

import (
	"context"
	"testing"

	"github.com/os-artificer/AiT/internal/pkg/aitplugin"
	"github.com/os-artificer/AiT/internal/ui/tool"
)

// TestRegisterAll_DiscoveredPlugins covers WT3 catalog membership and WT10 registration without route changes.
func TestRegisterAll_DiscoveredPlugins(t *testing.T) {
	ResetForTest()
	t.Cleanup(ResetForTest)
	SetLookupForTest(func(name string) (aitplugin.Plugin, bool) {
		if name != "coder" {
			return aitplugin.Plugin{}, false
		}
		return aitplugin.Plugin{Manifest: aitplugin.Manifest{Name: "coder", Binary: "aitcoder", Short: "encode"}}, true
	})

	reg := tool.NewRegistry()
	if err := RegisterAll(context.Background(), reg); err != nil {
		t.Fatal(err)
	}
	list := reg.List()
	if len(list) != 22 {
		t.Fatalf("len=%d list=%v", len(list), list)
	}
	foundEncode := false
	for _, spec := range list {
		if spec.Kind != tool.KindExternalAIT || spec.Tool != "coder" {
			t.Fatalf("list=%v", list)
		}
		if spec.ID == "ui" || spec.ID == "coder" || spec.ID == "img" {
			t.Fatalf("unexpected plugin id %s", spec.ID)
		}
		if spec.ID == "base64.encode" {
			foundEncode = spec.Group == "base64"
		}
	}
	if !foundEncode {
		t.Fatalf("list=%v", list)
	}
}

func TestRegisterAll_MissingCoder(t *testing.T) {
	ResetForTest()
	t.Cleanup(ResetForTest)
	SetLookupForTest(func(string) (aitplugin.Plugin, bool) {
		return aitplugin.Plugin{}, false
	})

	reg := tool.NewRegistry()
	if err := RegisterAll(context.Background(), reg); err != nil {
		t.Fatal(err)
	}
	list := reg.List()
	if len(list) != 0 {
		t.Fatalf("list=%v", list)
	}
}

func TestRegisterAll_DisallowedBinary(t *testing.T) {
	ResetForTest()
	t.Cleanup(ResetForTest)
	SetLookupForTest(func(name string) (aitplugin.Plugin, bool) {
		if name != "coder" {
			return aitplugin.Plugin{}, false
		}
		return aitplugin.Plugin{Manifest: aitplugin.Manifest{Name: "coder", Binary: "aitssh"}}, true
	})

	reg := tool.NewRegistry()
	if err := RegisterAll(context.Background(), reg); err != nil {
		t.Fatal(err)
	}
	list := reg.List()
	if len(list) != 0 {
		t.Fatalf("list=%v", list)
	}
}
