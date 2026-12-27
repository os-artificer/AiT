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

// Package coder adapts discovered aitcoder operations into dedicated web tools.
package coder

import (
	"context"

	"github.com/os-artificer/AiT/internal/pkg/toolname"
	"github.com/os-artificer/AiT/internal/web/tool"
)

type opTool struct {
	item op
}

// Spec returns the dedicated form for this coder operation.
func (t opTool) Spec() tool.Spec {
	return specFromOp(t.item)
}

// Run maps the dedicated form to aitcoder argv and stdin.
// ctx bounds the child process. in holds input and optional flags from the page.
// Returns a captured plugin result. Discovery or execution failures are returned in the result map.
func (t opTool) Run(ctx context.Context, in tool.Input) (tool.Result, error) {
	out, runErr := runFn(ctx, toolname.Coder, buildArgv(t.item, in), in[fieldInput])
	return resultFromRun(t.item, out, runErr), nil
}
