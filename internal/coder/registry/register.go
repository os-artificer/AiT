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

package registry

import "fmt"

const duplicateTopLevelFmt = "registry: duplicate top-level command %q"

// Register adds a top-level command.
// cmd is the command to register. Panics if Name duplicates an existing registration.
// Register returns nothing; a duplicate Name panics.
func Register(cmd TopLevel) {
	for _, existing := range registered {
		if existing.Name() == cmd.Name() {
			panic(fmt.Sprintf(duplicateTopLevelFmt, cmd.Name()))
		}
	}
	registered = append(registered, cmd)
}
