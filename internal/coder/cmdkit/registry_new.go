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

import pkgsubregistry "github.com/os-artificer/AiT/internal/pkg/subregistry"

// NewRegistry returns an empty nested registry.
// label is used in duplicate-name panic messages and must be non-empty.
// Returns a registry ready for nested command registration.
func NewRegistry(label string) *Registry {
	return &Registry{inner: pkgsubregistry.New[Command](label)}
}
