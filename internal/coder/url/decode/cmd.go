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

package decode

import (
	"github.com/os-artificer/AiT/internal/coder/cmdkit"

	"github.com/spf13/cobra"
)

const (
	// Name is the nested subcommand name.
	Name = "decode"

	cmdShort = "Decode URL percent-encoding to raw bytes"
	cmdUse   = Name + " [flags] [text]"
)

// New builds the aitcoder url decode cobra command.
// Returns the Cobra command that decodes one URL argument or piped stdin.
func New() *cobra.Command {
	cmd := &cobra.Command{
		Use:                cmdUse,
		Short:              cmdShort,
		DisableFlagParsing: true,
		SilenceUsage:       true,
		SilenceErrors:      true,
		RunE: func(c *cobra.Command, args []string) error {
			if cmdkit.LeafHelpRequested(args) {
				return WriteHelp(c.OutOrStdout())
			}
			form, rest, err := parseDecodeArgv(args)
			if err != nil {
				return err
			}
			return runDecode(c.OutOrStdout(), rest, form)
		},
	}
	cmdkit.Bind(cmd, WriteHelp, cmdPath)
	return cmd
}
