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

import (
	"fmt"
	"strings"
)

// FormatHelpRows formats name and short description rows for help command tables.
// entries are printed in the given order. An empty slice returns an empty string.
// Returns the formatted help rows, including trailing newlines.
func FormatHelpRows(entries []Entry) string {
	var b strings.Builder
	for _, e := range entries {
		fmt.Fprintf(&b, helpRowFmt, e.Name, e.Short)
	}
	return b.String()
}
