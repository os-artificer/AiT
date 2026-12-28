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

package server

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/os-artificer/AiT/internal/ui/tool"
)

type codecStub struct {
	id    string
	group string
}

func (s codecStub) Spec() tool.Spec {
	return tool.Spec{
		ID:    s.id,
		Title: s.id,
		Kind:  tool.KindExternalAIT,
		Tool:  stubToolName,
		Group: s.group,
	}
}

func (codecStub) Run(_ context.Context, in tool.Input) (tool.Result, error) {
	return tool.Result{"stdout": in["input"], "ok": true}, nil
}

func TestUI_CodecGroupPage(t *testing.T) {
	reg := tool.NewRegistry()
	if err := reg.Register(codecStub{id: "pair.encode", group: "pair"}); err != nil {
		t.Fatal(err)
	}
	if err := reg.Register(codecStub{id: "pair.decode", group: "pair"}); err != nil {
		t.Fatal(err)
	}
	h := New(reg).Handler()
	page := doReq(t, h, http.MethodGet, "/tools/"+stubToolName+"/pair", "127.0.0.1:8765", "", "", "")
	if page.Code != http.StatusOK || !strings.Contains(page.Body.String(), `id="codec-panel"`) {
		t.Fatalf("codec page=%d %s", page.Code, page.Body.String())
	}
	legacy := doReq(t, h, http.MethodGet, "/tools/"+stubToolName+"/pair.encode", "127.0.0.1:8765", "", "", "")
	if legacy.Code != http.StatusOK {
		t.Fatalf("encode page=%d", legacy.Code)
	}
	missing := doReq(t, h, http.MethodGet, "/tools/"+stubToolName+"/other", "127.0.0.1:8765", "", "", "")
	if missing.Code != http.StatusNotFound {
		t.Fatalf("missing group=%d", missing.Code)
	}
}
