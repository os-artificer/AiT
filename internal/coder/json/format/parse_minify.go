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

package format

import (
	"fmt"
	"strconv"
	"strings"
)

func parseMinifyFlag(arg string) (bool, bool, error) {
	if arg == minifyFlag {
		return true, true, nil
	}
	if !strings.HasPrefix(arg, minifyAssignPref) {
		return false, false, nil
	}

	value, err := strconv.ParseBool(strings.TrimPrefix(arg, minifyAssignPref))
	if err != nil {
		return false, false, fmt.Errorf(unknownFlagFmt, arg)
	}
	return true, value, nil
}
