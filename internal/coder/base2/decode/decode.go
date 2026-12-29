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

	"github.com/os-artificer/AiT/internal/pkg/coderfail"
)

const (
	invalidBase2 = coderfail.InvalidBase2
	bitsPerByte  = 8
)

// Decode returns the raw bytes for Base2 input.
// data may include Unicode whitespace between bits and an optional 0b or 0B prefix
// on the whole value or on each whitespace-separated group.
// After whitespace and prefixes are removed, the remaining text must be 0/1 digits
// whose length is a multiple of 8. Returns an error when data is not valid Base2.
func Decode(data []byte) ([]byte, error) {
	compact := compactSpace(data)
	if len(compact) == 0 || len(compact)%bitsPerByte != 0 {
		return nil, fmt.Errorf("%s", invalidBase2)
	}

	out := make([]byte, 0, len(compact)/bitsPerByte)
	for i := 0; i < len(compact); i += bitsPerByte {
		b, err := parseByte(compact[i : i+bitsPerByte])
		if err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, nil
}
