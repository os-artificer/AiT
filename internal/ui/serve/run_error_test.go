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

package serve

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/os-artificer/AiT/internal/ui/tools"
	"github.com/os-artificer/AiT/internal/ui/uiconst"
)

type errorStub struct{}

func (errorStub) Spec() tools.Spec {
	return tools.Spec{
		ID:     "boom",
		Title:  "boom",
		Kind:   tools.KindExternalAIT,
		Fields: []tools.Field{{Name: "args", Label: "Arguments", Type: tools.FieldTextarea}},
	}
}

func (errorStub) Run(context.Context, tools.Input) (tools.Result, error) {
	return nil, errors.New("adapter failed")
}

func TestRun_UnexpectedAdapterError(t *testing.T) {
	reg := tools.NewRegistry()
	if err := reg.Register(errorStub{}); err != nil {
		t.Fatal(err)
	}
	h := newTestApp(t, reg).Handler()
	rec := doReq(t, h, http.MethodPost, "/api/v1/tools/boom/run", "127.0.0.1:8765", "", uiconst.ContentTypeJSON, `{"args":""}`)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), errRunFailed) {
		t.Fatalf("run=%d %s", rec.Code, rec.Body.String())
	}
}
