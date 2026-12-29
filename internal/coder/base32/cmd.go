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

// Package base32 implements the aitcoder base32 command tree.
package base32

import (
	"github.com/os-artificer/AiT/internal/coder/base32/subregistry"
	"github.com/os-artificer/AiT/internal/coder/cmdkit"

	"github.com/spf13/cobra"
)

const (
	// Name is the top-level subcommand name.
	Name = "base32"

	parentShort = "Encode or decode Base32 text"
)

// New builds the aitcoder base32 cobra command tree.
// Returns the parent command that prints help when no subcommand is given.
func New() *cobra.Command {
	return cmdkit.NewParent(Name, parentShort, subregistry.Attach, WriteHelp)
}
