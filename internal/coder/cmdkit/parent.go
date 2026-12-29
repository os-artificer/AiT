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
	pkghelpdoc "github.com/os-artificer/AiT/internal/pkg/helpdoc"

	"github.com/spf13/cobra"
)

// NewParent builds a format parent command that prints help when no subcommand is given.
// name is the Cobra Use and Long path. short is the Cobra Short text.
// attach registers nested subcommands on the parent. write renders parent --help.
// Returns the parent command. A nil attach or write panics when the command runs.
func NewParent(name, short string, attach func(*cobra.Command), write pkghelpdoc.Writer) *cobra.Command {
	cmd := &cobra.Command{
		Use:           name,
		Short:         short,
		SilenceUsage:  true,
		SilenceErrors: true,
		Args:          cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			return write(c.OutOrStdout())
		},
	}
	attach(cmd)
	Bind(cmd, write, name)
	return cmd
}
