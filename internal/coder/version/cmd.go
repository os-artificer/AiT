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

package version

import (
	"fmt"

	"github.com/os-artificer/AiT/internal/coder/cmdkit"
	pkghelpdoc "github.com/os-artificer/AiT/internal/pkg/helpdoc"

	"github.com/spf13/cobra"
)

const (
	// Name is the top-level subcommand name.
	Name = pkghelpdoc.VersionArgCmd

	cmdShort = "Print build version information"
)

// New builds the aitcoder version cobra command.
// Returns the Cobra command that prints the build version line.
func New() *cobra.Command {
	cmd := &cobra.Command{
		Use:           Name,
		Short:         cmdShort,
		SilenceUsage:  true,
		SilenceErrors: true,
		Args:          rejectExtraArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if pkghelpdoc.HasHelpArg(args) {
				return WriteVersionHelp(cmd.OutOrStdout())
			}
			_, err := fmt.Fprintln(cmd.OutOrStdout(), Version())
			return err
		},
	}
	cmdkit.Bind(cmd, WriteVersionHelp, Name)
	return cmd
}
