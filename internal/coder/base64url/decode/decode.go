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
	"bytes"
	"encoding/base64"
	"fmt"

	"github.com/os-artificer/AiT/internal/pkg/coderfail"
)

const invalidBase64url = coderfail.InvalidBase64URL

// Decode returns the raw bytes for Base64url input.
// data may include surrounding whitespace. Returns an error when data is not valid Base64url.
func Decode(data []byte) ([]byte, error) {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return nil, fmt.Errorf("%s", invalidBase64url)
	}
	out, err := base64.URLEncoding.DecodeString(string(trimmed))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", invalidBase64url, err)
	}
	return out, nil
}
