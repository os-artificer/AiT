//go:build linux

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
	"testing"

	"github.com/os-artificer/AiT/internal/pkg/appinit"
	"github.com/os-artificer/AiT/internal/pkg/hostlogin"
)

func TestMain(m *testing.M) {
	appinit.MustInit()
	m.Run()
}

func TestList_SessionKindOK(t *testing.T) {
	res, err := hostlogin.List(context.Background(), hostlogin.Query{Kind: hostlogin.KindSession, Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	// Empty sessions are valid (exit 0 path for CLI).
	_ = res
}

func TestList_LoginExcludesBoot(t *testing.T) {
	res, err := hostlogin.List(context.Background(), hostlogin.Query{Kind: hostlogin.KindLogin, Limit: 50})
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range res.Records {
		if r.User == "reboot" || r.User == "runlevel" || r.User == "shutdown" {
			t.Fatalf("system row leaked: %+v", r)
		}
	}
}
