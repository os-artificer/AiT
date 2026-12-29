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

package tools

import (
	"fmt"
	"sort"
	"sync"
)

// Registry stores UI tools by ID.
type Registry struct {
	mu    sync.RWMutex
	tools map[string]Tool
}

// Register adds t. t must be non-nil and Spec().ID must be non-empty.
// Returns an error if t is nil, the tool ID is empty, Kind is not external_ait, or the ID is already registered.
func (r *Registry) Register(t Tool) error {
	if t == nil {
		return fmt.Errorf("nil tool")
	}
	spec := t.Spec()
	if spec.ID == "" {
		return fmt.Errorf("tool id required")
	}
	if !ValidKind(spec.Kind) {
		return fmt.Errorf("invalid tool kind %q", spec.Kind)
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.tools[spec.ID]; exists {
		return fmt.Errorf("duplicate tool id %q", spec.ID)
	}
	r.tools[spec.ID] = t
	return nil
}

// Lookup returns the tool with id.
// id is the registered tool ID. The second return is false when id is not registered.
func (r *Registry) Lookup(id string) (Tool, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	t, ok := r.tools[id]
	return t, ok
}

// List returns registered specs sorted by ID.
// The returned slice is a snapshot. An empty registry returns an empty slice.
func (r *Registry) List() []Spec {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]Spec, 0, len(r.tools))
	for _, t := range r.tools {
		out = append(out, t.Spec())
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}
