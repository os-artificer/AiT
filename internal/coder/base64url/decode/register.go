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
	"github.com/os-artificer/AiT/internal/coder/base64url/subregistry"

	"github.com/spf13/cobra"
)

const (
	nestedShort = "decode URL-safe Base64 to raw bytes"
	nestedOrder = 20
)

type command struct{}

// Name returns the nested subcommand name.
// The returned string is the Cobra Use value registered under base64url.
func (command) Name() string { return Name }

// Short returns the parent help description.
// The returned string is shown in the base64url Subcommands table.
func (command) Short() string { return nestedShort }

// Order returns the parent help sort key.
// Lower values appear first in parent help.
func (command) Order() int { return nestedOrder }

// NewCobra builds the base64url decode command.
// Returns the Cobra command for base64url decode.
func (command) NewCobra() *cobra.Command {
	return New()
}

func init() {
	subregistry.Register(command{})
}
