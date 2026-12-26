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
	"github.com/os-artificer/AiT/internal/web/tool"
)

// TestRegisterAll_DiscoveredPlugins covers WT3 catalog membership and WT10 registration without route changes.
func TestRegisterAll_DiscoveredPlugins(t *testing.T) {
	ResetForTest()
	t.Cleanup(ResetForTest)
	SetDiscoverForTest(func(context.Context) []aitplugin.Plugin {
		return []aitplugin.Plugin{
			{Manifest: aitplugin.Manifest{Name: "web", Binary: "aitweb"}},
			{Manifest: aitplugin.Manifest{Name: "img", Binary: "aitimg", Short: "images"}},
			{Manifest: aitplugin.Manifest{Name: "log", Binary: "aitlog", Short: "logs"}},
		}
	})

	reg := tool.NewRegistry()
	if err := RegisterAll(context.Background(), reg); err != nil {
		t.Fatal(err)
	}
	list := reg.List()
	want := []string{"img", "log"}
	if len(list) != len(want) {
		t.Fatalf("list=%v", list)
	}
	for i, spec := range list {
		if spec.ID != want[i] || spec.Kind != tool.KindExternalAIT {
			t.Fatalf("list=%v", list)
		}
	}
}
