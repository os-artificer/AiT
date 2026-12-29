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

import "strings"

const (
	binPrefixLen = 2
	binPrefixLo  = 'b'
	binPrefixHi  = 'B'
	binLeadZero  = '0'
)

func compactSpace(data []byte) string {
	fields := strings.Fields(string(data))
	for i, field := range fields {
		fields[i] = stripBinPrefix(field)
	}
	return strings.Join(fields, "")
}

func stripBinPrefix(text string) string {
	if len(text) < binPrefixLen || text[0] != binLeadZero {
		return text
	}
	if text[1] != binPrefixLo && text[1] != binPrefixHi {
		return text
	}
	return text[binPrefixLen:]
}
