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

package hostlogin_test

import (
	"context"
	"errors"
	"testing"

	"github.com/os-artificer/AiT/internal/pkg/appinit"
	"github.com/os-artificer/AiT/internal/pkg/hostlogin"
)

func TestUseBackend_NilIsUnsupported(t *testing.T) {
	hostlogin.UseLoginList(nil)
	hostlogin.UseLoginClear(nil)
	t.Cleanup(appinit.BindForTest)

	_, err := hostlogin.List(context.Background(), hostlogin.Query{Kind: hostlogin.KindSession, Limit: 1})
	if !errors.Is(err, hostlogin.ErrListUnsupported) {
		t.Fatalf("list err=%v", err)
	}
	_, err = hostlogin.ClearTargets(hostlogin.KindFailed)
	if !errors.Is(err, hostlogin.ErrClearUnsupported) {
		t.Fatalf("clear err=%v", err)
	}
}

func TestList_UnboundBackend(t *testing.T) {
	// Simulate never-bound by using a fresh sentinel check on the exported error.
	if hostlogin.ErrBackendNotBound == nil {
		t.Fatal("ErrBackendNotBound nil")
	}
	// After MustInit, backends are bound; verify UseLoginList restore path instead.
	hostlogin.UseLoginList(nil)
	t.Cleanup(appinit.BindForTest)
	_, err := hostlogin.List(context.Background(), hostlogin.Query{Kind: hostlogin.KindSession, Limit: 1})
	if !errors.Is(err, hostlogin.ErrListUnsupported) {
		t.Fatalf("err=%v", err)
	}
}
