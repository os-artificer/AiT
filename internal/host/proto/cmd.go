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

// Package proto implements `aihost proto`.
package proto

import (
	"github.com/os-artificer/AiT/internal/host/shared"
	"github.com/os-artificer/AiT/internal/pkg/errhint"
	pkghelpdoc "github.com/os-artificer/AiT/internal/pkg/helpdoc"
	"github.com/os-artificer/AiT/internal/pkg/hoststats"
	"github.com/os-artificer/AiT/internal/pkg/toolname"

	"github.com/spf13/cobra"
)

// Name is the registered subcommand name.
const Name = "proto"

// New builds the `aihost proto` command.
func New() *cobra.Command {
	var f shared.Flags
	cmd := &cobra.Command{
		Use:           Name + " [flags]",
		Short:         "Show TCP/UDP/ARP/ICMP protocol rates and features",
		SilenceUsage:  true,
		SilenceErrors: true,
		Args:          cobra.NoArgs,
		RunE: func(c *cobra.Command, args []string) error {
			if pkghelpdoc.HasHelpArg(args) {
				return WriteHelp(c.OutOrStdout())
			}
			if err := hoststats.CheckProtoSupported(); err != nil {
				return errhint.WithTry(hoststats.ErrHostMetricsUnsupported,
					"Protocol counters are not supported on this OS.",
					toolname.HostCLI("sources"),
				)
			}
			return shared.RunSection(c.Context(), c.OutOrStdout(), Name, f)
		},
	}
	shared.BindJSONInterval(cmd, &f)
	pkghelpdoc.Bind(cmd, WriteHelp)
	return cmd
}
