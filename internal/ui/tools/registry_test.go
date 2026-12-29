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
)

type stubTool struct {
	spec Spec
}

func (s stubTool) Spec() Spec { return s.spec }

func (s stubTool) Run(context.Context, Input) (Result, error) {
	return Result{"ok": true}, nil
}

// TestRegistry_RejectsDuplicateAndBadKind covers WT5c.
func TestRegistry_RejectsDuplicateAndBadKind(t *testing.T) {
	reg := NewRegistry()
	ok := stubTool{spec: Spec{ID: "json.format", Kind: KindExternalAIT}}
	if err := reg.Register(ok); err != nil {
		t.Fatal(err)
	}
	if err := reg.Register(ok); err == nil {
		t.Fatal("duplicate id must fail")
	}
	bad := stubTool{spec: Spec{ID: "other", Kind: "builtin"}}
	if err := reg.Register(bad); err == nil {
		t.Fatal("invalid kind must fail")
	}
	sys := stubTool{spec: Spec{ID: "sys", Kind: "external_sys"}}
	if err := reg.Register(sys); err == nil {
		t.Fatal("unused kind must fail")
	}
}

func TestRegistry_ListSorted(t *testing.T) {
	reg := NewRegistry()
	if err := reg.Register(stubTool{spec: Spec{ID: "b", Kind: KindExternalAIT}}); err != nil {
		t.Fatal(err)
	}
	if err := reg.Register(stubTool{spec: Spec{ID: "a", Kind: KindExternalAIT}}); err != nil {
		t.Fatal(err)
	}
	list := reg.List()
	if len(list) != 2 || list[0].ID != "a" || list[1].ID != "b" {
		t.Fatalf("list=%v", list)
	}
}
