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

package serve

import (
	"encoding/json"
	"errors"
	"mime"
	"net/http"

	"github.com/os-artificer/AiT/internal/ui/tools"
	"github.com/os-artificer/AiT/internal/ui/uiconst"
)

const errBadJSON = "invalid JSON body"

var errBadJSONBody = errors.New(errBadJSON)

// JSONContentType reports whether header is an application/json media type.
// header is the raw Content-Type value. charset parameters are allowed.
func jsonContentType(header string) bool {
	media, _, err := mime.ParseMediaType(header)
	return err == nil && media == uiconst.ContentTypeJSON
}

// Decode reads one JSON object from r into a tool input.
// w and r are the current HTTP response and request. The body is limited to uiconst.MaxBodyBytes.
// A nil JSON object becomes an empty input. Returns the input, an HTTP status, and a decode error.
// Status is 413 when the body exceeds the limit, otherwise 400 on failure, or 200 on success.
func decodeRunBody(w http.ResponseWriter, r *http.Request) (tools.Input, int, error) {
	r.Body = http.MaxBytesReader(w, r.Body, uiconst.MaxBodyBytes)
	defer r.Body.Close()

	var in tools.Input
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(&in); err != nil {
		return nil, decodeStatus(err), err
	}
	if err := rejectTrailingJSON(dec); err != nil {
		return nil, decodeStatus(err), err
	}
	if in == nil {
		in = tools.Input{}
	}
	return in, http.StatusOK, nil
}

// Message returns the API error text for a decode status.
// status is the value returned by decodeRunBody. 413 maps to the body-too-large message; other failures map to invalid JSON.
func decodeMessage(status int) string {
	if status == http.StatusRequestEntityTooLarge {
		return "request body is too large"
	}
	return errBadJSON
}
