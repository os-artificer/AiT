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

import pkghelpdoc "github.com/os-artificer/AiT/internal/pkg/helpdoc"

// LeafHelpRequested reports whether argv asks a leaf command for help.
// argv is the raw leaf argument list after DisableFlagParsing. Scanning stops at "--".
// Returns true when -h or --help appears before "--".
func LeafHelpRequested(argv []string) bool {
	for _, arg := range argv {
		if arg == dashDash {
			return false
		}
		if arg == pkghelpdoc.HelpArgH || arg == pkghelpdoc.HelpArgHelp {
			return true
		}
	}
	return false
}
