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

// Package users implements `aithost users` (session/login/failed history).
package users

import (
	pkghelpdoc "github.com/os-artificer/AiT/internal/pkg/helpdoc"

	"github.com/spf13/cobra"
)

// Name is the registered subcommand name.
const Name = "users"

// New builds the `aithost users` command.
func New() *cobra.Command {
	var f flags
	cmd := &cobra.Command{
		Use:           Name + " [flags]",
		Short:         "List user sessions and login history",
		SilenceUsage:  true,
		SilenceErrors: true,
		Args:          cobra.NoArgs,
		RunE: func(c *cobra.Command, args []string) error {
			if pkghelpdoc.HasHelpArg(args) {
				return WriteHelp(c.OutOrStdout())
			}
			return run(c, c.OutOrStdout(), c.ErrOrStderr(), f)
		},
	}
	cmd.Flags().StringVar(&f.Kind, "kind", "all", "record kind: all|session|login|failed")
	cmd.Flags().StringVar(&f.User, "user", "", "filter by username")
	cmd.Flags().StringVar(&f.Since, "since", "", "not older than (login/failed; 15m, 2h, today, RFC3339)")
	cmd.Flags().StringVar(&f.Until, "until", "", "not newer than (login/failed)")
	cmd.Flags().IntVar(&f.Limit, "limit", 0, "max rows after merge/sort (default 100, max 5000)")
	cmd.Flags().BoolVar(&f.JSON, "json", false, "emit JSON {time,records}")
	cmd.Flags().BoolVar(&f.Clear, "clear", false, "truncate login history files (Linux; requires --kind)")
	cmd.Flags().BoolVar(&f.Force, "force", false, "skip confirmation for --clear (required when non-TTY)")
	pkghelpdoc.Bind(cmd, WriteHelp)
	return cmd
}
