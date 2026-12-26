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

// Package info implements `aithost info`.
package info

import (
	pkghelpdoc "github.com/os-artificer/AiT/internal/pkg/helpdoc"

	"github.com/spf13/cobra"
)

// Name is the registered subcommand name.
const Name = "info"

// New builds the `aithost info` command.
func New() *cobra.Command {
	var sel infoSelect
	cmd := &cobra.Command{
		Use:           Name + " [flags]",
		Short:         "Show host configuration",
		SilenceUsage:  true,
		SilenceErrors: true,
		Args:          cobra.NoArgs,
		RunE: func(c *cobra.Command, args []string) error {
			if pkghelpdoc.HasHelpArg(args) {
				return WriteHelp(c.OutOrStdout())
			}
			return run(c.Context(), c.OutOrStdout(), sel)
		},
	}
	cmd.Flags().BoolVar(&sel.JSON, "json", false, "emit JSON inventory")
	cmd.Flags().BoolVar(&sel.All, "all", false, "list CPU, memory, disks, and NICs")
	cmd.Flags().BoolVar(&sel.CPU, "cpu", false, "append CPU details")
	cmd.Flags().BoolVar(&sel.Mem, "mem", false, "append memory capacity")
	cmd.Flags().BoolVar(&sel.Disk, "disk", false, "append the disk table")
	cmd.Flags().BoolVar(&sel.Net, "net", false, "append the NIC table")
	pkghelpdoc.Bind(cmd, WriteHelp)
	return cmd
}
