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
	"encoding/hex"
	"fmt"

	"github.com/os-artificer/AiT/internal/pkg/coderfail"
)

const invalidBase16 = coderfail.InvalidBase16

// Decode returns the raw bytes for Base16 input.
// data may include surrounding whitespace and an optional 0x or 0X prefix.
// A single token may use one prefix for the whole value. Multiple tokens must each use a 0x prefix.
// Unprefixed internal spaces are rejected. Returns an error when data is not valid Base16.
func Decode(data []byte) ([]byte, error) {
	text, err := normalizeHex(data)
	if err != nil {
		return nil, err
	}
	out, err := hex.DecodeString(text)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", invalidBase16, err)
	}
	return out, nil
}
