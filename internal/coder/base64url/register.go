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

package base64url

import (
	_ "github.com/os-artificer/AiT/internal/coder/base64url/registry/all"

	"github.com/os-artificer/AiT/internal/coder/registry"

	"github.com/spf13/cobra"
)

const (
	topLevelShort = "encode or decode URL-safe Base64 text"
	topLevelOrder = 12
)

type topLevel struct{}

// Name returns the top-level subcommand name.
// The returned string is the Cobra Use value registered for this command.
func (topLevel) Name() string { return Name }

// Short returns the root help description.
// The returned string is shown in the root Commands table.
func (topLevel) Short() string { return topLevelShort }

// Order returns the root help sort key.
// Lower values appear first in root help.
func (topLevel) Order() int { return topLevelOrder }

// NewCobra builds the base64url command tree.
// _ is unused dependency injection reserved for future wiring.
// Returns the parent Cobra command for base64url.
func (topLevel) NewCobra(_ registry.Deps) *cobra.Command {
	return New()
}

func init() {
	registry.Register(topLevel{})
}
