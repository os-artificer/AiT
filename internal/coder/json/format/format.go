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
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/os-artificer/AiT/internal/pkg/coderfail"
)

const (
	invalidJSON = coderfail.InvalidJSON
	jsonIndent  = "  "
)

// Format returns pretty or compact JSON for data.
// data must be one JSON value. minify selects compact output.
// Returns an error when data is not valid JSON or contains extra trailing tokens.
func Format(data []byte, minify bool) ([]byte, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var value any
	if err := dec.Decode(&value); err != nil {
		return nil, fmt.Errorf("%s: %w", invalidJSON, err)
	}
	if err := rejectTrailing(dec); err != nil {
		return nil, err
	}
	return marshalJSON(value, minify)
}
