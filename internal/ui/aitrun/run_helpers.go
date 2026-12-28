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
	"fmt"
	"io"
	"strings"

	"github.com/os-artificer/AiT/internal/pkg/aitplugin"
	"github.com/os-artificer/AiT/internal/pkg/pluginbin"
	"github.com/os-artificer/AiT/internal/ui/outcap"
	"github.com/os-artificer/AiT/internal/ui/uiconst"
)

var (
	lookupFn = aitplugin.Lookup
	execFn   = pluginbin.ExecCaptured
)

// Run looks up a discovered plugin and executes it with args.
// ctx bounds the child process. plugin is the manifest command name. args are argv after the binary name.
// stdin is written to the child; an empty string sends no input. Returns a discovery, allow-list, or execution error.
// Stdout and stderr are captured up to the output cap. A non-zero plugin exit still returns the captured output.
func Run(ctx context.Context, plugin string, args []string, stdin string) (Result, error) {
	if !Allowed(plugin) {
		return Result{}, fmt.Errorf("plugin %q is not allowed as a UI command", plugin)
	}

	found, discovered := lookupFn(plugin)
	if !discovered {
		return Result{}, fmt.Errorf("plugin %q is not installed", plugin)
	}
	if !Allowed(found.Manifest.Name) || !Allowed(found.Manifest.Binary) {
		return Result{}, fmt.Errorf("plugin %q is not allowed as a UI command", plugin)
	}

	stdout := outcap.New(uiconst.MaxOutputBytes)
	stderr := outcap.New(uiconst.MaxOutputBytes)
	argv := append([]string{found.Manifest.Binary}, args...)
	runErr := execFn(ctx, found.Path, argv, found.Manifest.Name, stdinReader(stdin), stdout, stderr)
	out := Result{Stdout: stdout.String(), Stderr: stderr.String(), Truncated: stdout.Truncated || stderr.Truncated}
	if runErr != nil {
		return out, fmt.Errorf("plugin %q failed: %w: %s", plugin, runErr, strings.TrimSpace(out.Stderr))
	}
	return out, nil
}

func stdinReader(stdin string) io.Reader {
	return strings.NewReader(stdin)
}
