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

package cmdkit

import (
	"fmt"

	pkghelpdoc "github.com/os-artificer/AiT/internal/pkg/helpdoc"
	"github.com/os-artificer/AiT/internal/pkg/toolname"

	"github.com/spf13/cobra"
)

// Bind attaches helpdoc help to cmd and sets Long to the aitcoder command path.
// cmd is the Cobra command. write renders --help. path is the subcommand path such as "base64 encode".
// A nil cmd panics. Bind overwrites Long so the shared helpdoc default prefix is not used.
// Bind returns nothing after help and Long are attached.
func Bind(cmd *cobra.Command, write pkghelpdoc.Writer, path string) {
	pkghelpdoc.Bind(cmd, write)
	cmd.Long = fmt.Sprintf(longHintFmt, toolname.CoderCLI(path))
	_ = cmd.Flags().MarkHidden(pkghelpdoc.HelpArgCmd)
}
