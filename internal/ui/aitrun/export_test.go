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

package aitrun

import (
	"context"
	"io"

	"github.com/os-artificer/AiT/internal/pkg/aitplugin"
	"github.com/os-artificer/AiT/internal/pkg/pluginbin"
)

// SetLookupForTest replaces plugin discovery for one test.
func SetLookupForTest(fn func(string) (aitplugin.Plugin, bool)) {
	lookupFn = fn
}

// SetExecForTest replaces plugin execution for one test.
func SetExecForTest(fn func(context.Context, string, []string, string, io.Reader, io.Writer, io.Writer) error) {
	execFn = fn
}

// ResetForTest restores production lookup and exec hooks.
func ResetForTest() {
	lookupFn = aitplugin.Lookup
	execFn = pluginbin.ExecCaptured
}
