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
	"errors"
	"fmt"

	"github.com/os-artificer/AiT/internal/pkg/coderfail"

	"gopkg.in/yaml.v3"
)

const (
	invalidYAML = coderfail.InvalidYAML
	yamlIndent  = 2
)

// Format returns re-encoded YAML for data.
// data must be one YAML document. Comments and original key order are not preserved.
// A null document such as "null" or "~" is valid. Returns an error when data is not valid YAML,
// the document is empty, extra documents follow, or the encoder Close fails.
func Format(data []byte) ([]byte, error) {
	dec := yaml.NewDecoder(bytes.NewReader(data))
	var value any
	if err := dec.Decode(&value); err != nil {
		return nil, fmt.Errorf("%s: %w", invalidYAML, err)
	}
	if err := rejectExtraDocument(dec); err != nil {
		return nil, err
	}

	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(yamlIndent)
	encErr := enc.Encode(value)
	closeErr := enc.Close()
	if err := errors.Join(encErr, closeErr); err != nil {
		return nil, fmt.Errorf("%s: %w", invalidYAML, err)
	}
	return buf.Bytes(), nil
}
