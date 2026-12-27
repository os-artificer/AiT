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

package decode

import "github.com/os-artificer/AiT/internal/coder/cmdkit"

func parseDecodeArgv(argv []string) (bool, []string, error) {
	form := false
	filtered := make([]string, 0, len(argv))
	parseFlags := true

	for _, arg := range argv {
		if !parseFlags {
			filtered = append(filtered, arg)
			continue
		}
		if arg == dashDashArg {
			parseFlags = false
			filtered = append(filtered, arg)
			continue
		}

		handled, value, err := parseBoolFlag(arg, formFlag, formAssignPref)
		if err != nil {
			return false, nil, err
		}
		if handled {
			form = value
			continue
		}
		filtered = append(filtered, arg)
	}

	rest, err := cmdkit.ParseLeafArgv(filtered)
	if err != nil {
		return false, nil, err
	}
	return form, rest, nil
}
