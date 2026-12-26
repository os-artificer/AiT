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

package appinit

import (
	"runtime"
	"testing"
)

func TestAppinit_MustInitIdempotent(t *testing.T) {
	MustInit()
	MustInit()
}

func TestAppinit_SelectedSetMatchesMatrix(t *testing.T) {
	MustInit()
	switch runtime.GOOS {
	case "linux":
		if selected.LoginList == nil || selected.LoginClear == nil {
			t.Fatal("linux login backends incomplete")
		}
		if selected.Logs == nil || selected.HostMetrics == nil {
			t.Fatal("linux logs/hostmetrics nil")
		}
	case "darwin":
		if selected.LoginList == nil {
			t.Fatal("darwin LoginList nil")
		}
		if selected.LoginClear != nil {
			t.Fatal("darwin LoginClear should be absent")
		}
		if selected.Logs == nil || selected.HostMetrics == nil {
			t.Fatal("darwin logs/hostmetrics nil")
		}
	default:
		if selected.LoginList != nil || selected.LoginClear != nil || selected.Logs != nil || selected.HostMetrics != nil {
			t.Fatalf("unexpected backends on %s: %+v", runtime.GOOS, selected)
		}
	}
}
