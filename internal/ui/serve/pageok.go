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

package serve

import "github.com/os-artificer/AiT/internal/ui/tools"

const (
	encodeSuffix = ".encode"
	decodeSuffix = ".decode"
)

// Allowed reports whether /tools/{tool}/{id} may return the shared shell page.
// reg is the populated tool registry. toolName must match Spec.Tool.
// id may be a registered capability ID, or a codec group that has both encode and decode.
func pageAllowed(reg *tools.Registry, toolName, id string) bool {
	if t, ok := reg.Lookup(id); ok && t.Spec().Tool == toolName {
		return true
	}
	return hasCodecGroup(reg, toolName, id)
}
