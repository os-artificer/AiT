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

package aicoder

import (
	"fmt"
	"io"

	"github.com/os-artificer/AiT/internal/coder/registry"
	"github.com/os-artificer/AiT/internal/coder/version"
	"github.com/os-artificer/AiT/internal/pkg/aitplugin"
	"github.com/os-artificer/AiT/internal/pkg/errhint"
	pkghelpdoc "github.com/os-artificer/AiT/internal/pkg/helpdoc"
	"github.com/os-artificer/AiT/internal/pkg/toolname"
)

// ExecuteWriters runs the aitcoder CLI with custom stdout and stderr.
// args are the arguments after the program name. Empty args print help. stdout and stderr receive help and command output.
// Returns an unknown-command hint, a command error, or a write error from help or version.
func ExecuteWriters(args []string, stdout, stderr io.Writer) error {
	if len(args) == 1 && args[0] == aitplugin.ManifestArg {
		return aitplugin.WriteManifest(stdout, toolname.AITCoder)
	}
	if len(args) == 0 || pkghelpdoc.HelpRequested(args) {
		return WriteRootHelp(stdout)
	}
	if len(args) == 1 && (args[0] == pkghelpdoc.VersionArgShort || args[0] == pkghelpdoc.VersionArgLong) {
		_, err := fmt.Fprintln(stdout, version.Version())
		return err
	}
	if registry.IsRegistered(args[0]) {
		return executeCobraRoot(args, stdout, stderr)
	}
	return errhint.WithTryMsg(
		fmt.Sprintf(unknownCommandFmt, args[0]),
		unknownCommandExplain,
		toolname.CoderCLI(helpTry),
		toolname.CoderCLI(exampleEncodeCmd),
	)
}
