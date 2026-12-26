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

// Package plugin adapts a discovered AiT plugin into a web catalog entry.
package plugin

import (
	"context"
	"fmt"

	"github.com/os-artificer/AiT/internal/pkg/aitplugin"
	"github.com/os-artificer/AiT/internal/web/aitrun"
	"github.com/os-artificer/AiT/internal/web/tool"
)

// pluginTool is one discovered AiT command exposed through the web gateway.
type pluginTool struct {
	manifest aitplugin.Manifest
}

// Spec returns the generic args/stdin form for this plugin.
func (p pluginTool) Spec() tool.Spec {
	return specFromManifest(p.manifest)
}

// Run splits page arguments, forwards stdin, and returns captured plugin output.
// ctx bounds the child process. in holds args and stdin from the page form.
// Returns an unclosed-quote error. Plugin execution failures are returned in the result map.
func (p pluginTool) Run(ctx context.Context, in tool.Input) (tool.Result, error) {
	args, err := parseArgLine(in[fieldArgs])
	if err != nil {
		return nil, fmt.Errorf("%s", errUnclosedQuote)
	}

	out, runErr := aitrun.Run(ctx, p.manifest.Name, args, in[fieldStdin])
	result := tool.Result{
		resultStdout:    out.Stdout,
		resultStderr:    out.Stderr,
		resultTruncated: out.Truncated,
		resultOK:        runErr == nil,
	}
	if runErr != nil {
		result[resultError] = runErr.Error()
	}
	return result, nil
}
