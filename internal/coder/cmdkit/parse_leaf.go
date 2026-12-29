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

import "fmt"

// ParseLeafArgv returns positional arguments from a DisableFlagParsing leaf argv.
// argv is the raw leaf argument list. The first "--" ends flag parsing and is omitted.
// Later "--" tokens stay positional. Single-dash text and the YAML marker "---" stay positional.
// Returns unknown flag when a "--" flag appears before "--".
func ParseLeafArgv(argv []string) ([]string, error) {
	rest := make([]string, 0, len(argv))
	parseFlags := true

	for _, arg := range argv {
		if parseFlags && arg == dashDash {
			parseFlags = false
			continue
		}
		if parseFlags && isLongFlag(arg) {
			return nil, fmt.Errorf(unknownFlagFmt, arg)
		}
		rest = append(rest, arg)
	}
	return rest, nil
}
