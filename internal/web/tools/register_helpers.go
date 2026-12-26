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

	"github.com/os-artificer/AiT/internal/web/aitrun"
	"github.com/os-artificer/AiT/internal/web/tool"
	"github.com/os-artificer/AiT/internal/web/tools/plugin"
)

// RegisterAll discovers installed AiT plugins and registers each allowed command on reg.
// ctx is passed to plugin discovery. reg must be non-nil.
// Returns a duplicate-id or invalid-kind error from Registry.Register.
// The web plugin itself is skipped. A newly installed plugin appears after the next serve start.
func RegisterAll(ctx context.Context, reg *tool.Registry) error {
	for _, found := range discoverFn(ctx) {
		if !aitrun.Allowed(found.Manifest.Name) || !aitrun.Allowed(found.Manifest.Binary) {
			continue
		}
		if err := reg.Register(plugin.New(found)); err != nil {
			return err
		}
	}
	return nil
}
