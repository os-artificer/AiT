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

	"github.com/os-artificer/AiT/internal/pkg/aitplugin"
	"github.com/os-artificer/AiT/internal/ui/aitrun"
)

// SetLookupForTest replaces plugin lookup for one test.
func SetLookupForTest(fn func(string) (aitplugin.Plugin, bool)) {
	lookupFn = fn
}

// ResetForTest restores production plugin lookup.
func ResetForTest() {
	lookupFn = aitplugin.Lookup
}

// SetRunForTest replaces plugin execution for one test.
func SetRunForTest(fn func(context.Context, string, []string, string) (aitrun.Result, error)) {
	runFn = fn
}

// ResetRunForTest restores production plugin execution.
func ResetRunForTest() {
	runFn = aitrun.Run
}

// BuildArgvForTest exposes argv mapping for tests.
func BuildArgvForTest(id string, in map[string]string) []string {
	for _, item := range catalogOps() {
		if item.id == id {
			return buildArgv(item, in)
		}
	}
	return nil
}
