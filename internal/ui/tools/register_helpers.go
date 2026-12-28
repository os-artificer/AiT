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
	"context"

	"github.com/os-artificer/AiT/internal/pkg/toolname"
	"github.com/os-artificer/AiT/internal/ui/aitrun"
	"github.com/os-artificer/AiT/internal/ui/tool"
	"github.com/os-artificer/AiT/internal/ui/tools/coder"
)

// RegisterAll looks up the coder plugin and registers its UI capabilities on reg.
// ctx is unused; Lookup triggers Discover, which ignores the caller's ctx. reg must be non-nil.
// Returns a duplicate-id or invalid-kind error from Registry.Register.
// coder expands into dedicated encode, decode, and format capabilities.
// If coder is missing or not allowed, the catalog stays empty. A newly installed coder appears after the next serve start.
func RegisterAll(ctx context.Context, reg *tool.Registry) error {
	_ = ctx

	found, ok := lookupFn(toolname.Coder)
	if !ok {
		return nil
	}
	if !aitrun.Allowed(found.Manifest.Name) || !aitrun.Allowed(found.Manifest.Binary) {
		return nil
	}
	return registerCoder(reg)
}

func registerCoder(reg *tool.Registry) error {
	for _, item := range coder.Tools() {
		if err := reg.Register(item); err != nil {
			return err
		}
	}
	return nil
}
