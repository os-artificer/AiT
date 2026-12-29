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

package encode

import "strings"

// Encode returns percent-encoded text for data.
// data is the raw input bytes. keepReserved leaves RFC 3986 reserved delimiters unchanged.
// form encodes one application/x-www-form-urlencoded field and writes spaces as +.
// keepReserved and form must not both be true. The result has no trailing newline.
func Encode(data []byte, keepReserved, form bool) string {
	var b strings.Builder
	b.Grow(len(data) * encodedWidth)
	for _, c := range data {
		appendEncoded(&b, c, keepReserved, form)
	}
	return b.String()
}
