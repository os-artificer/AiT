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

import (
	"fmt"
	"strings"
)

const (
	hexPrefixLen = 2
	hexPrefixLo  = 'x'
	hexPrefixHi  = 'X'
	hexLeadZero  = '0'
)

func normalizeHex(data []byte) (string, error) {
	fields := strings.Fields(string(data))
	if len(fields) == 0 {
		return "", fmt.Errorf("%s", invalidBase16)
	}
	if len(fields) == 1 {
		text := stripHexPrefix(fields[0])
		if text == "" {
			return "", fmt.Errorf("%s", invalidBase16)
		}
		return text, nil
	}
	parts := make([]string, 0, len(fields))
	for _, field := range fields {
		if !hasHexPrefix(field) || len(field) == hexPrefixLen {
			return "", fmt.Errorf("%s", invalidBase16)
		}
		parts = append(parts, field[hexPrefixLen:])
	}
	return strings.Join(parts, ""), nil
}

func stripHexPrefix(text string) string {
	if !hasHexPrefix(text) {
		return text
	}
	return text[hexPrefixLen:]
}

func hasHexPrefix(text string) bool {
	return len(text) >= hexPrefixLen && text[0] == hexLeadZero && (text[1] == hexPrefixLo || text[1] == hexPrefixHi)
}
