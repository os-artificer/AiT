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
	neturl "net/url"
)

// Decode returns the raw bytes for percent-encoded URL input.
// data is not trimmed. form replaces + with space before unescaping.
// Returns an error when data contains an invalid percent sequence.
func Decode(data []byte, form bool) ([]byte, error) {
	text := string(data)
	var (
		out string
		err error
	)
	if form {
		out, err = neturl.QueryUnescape(text)
	} else {
		out, err = neturl.PathUnescape(text)
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w", invalidURL, err)
	}
	return []byte(out), nil
}
