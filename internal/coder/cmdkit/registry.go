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
	pkgsubregistry "github.com/os-artificer/AiT/internal/pkg/subregistry"

	"github.com/spf13/cobra"
)

// Registry collects nested aitcoder subcommands for one parent format.
type Registry struct {
	inner *pkgsubregistry.Registry[Command]
}

// Register adds a nested subcommand. Panics on duplicate Name.
// c is the command to register. Duplicate names panic with the registry label.
// Register returns nothing; a duplicate Name panics.
func (r *Registry) Register(c Command) {
	r.inner.Register(c)
}

// Attach adds all registered subcommands to parent in Order ascending.
// parent receives the nested Cobra commands. A nil parent panics.
// Attach returns nothing after the nested commands are added.
func (r *Registry) Attach(parent *cobra.Command) {
	r.inner.Attach(parent, func(c Command) *cobra.Command { return c.NewCobra() })
}

// Entries returns registered subcommands for parent --help, sorted by Order.
// The returned slice is a snapshot of the current nested registrations.
func (r *Registry) Entries() []Entry {
	return r.inner.Entries()
}
