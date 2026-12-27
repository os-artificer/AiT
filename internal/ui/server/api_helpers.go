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

package server

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"

	"github.com/os-artificer/AiT/internal/ui/tool"
	"github.com/os-artificer/AiT/internal/ui/uiconst"
)

var errBadJSONBody = errors.New(errBadJSON)

func decodeInput(w http.ResponseWriter, r *http.Request) (tool.Input, int, error) {
	r.Body = http.MaxBytesReader(w, r.Body, uiconst.MaxBodyBytes)
	defer r.Body.Close()

	var in tool.Input
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(&in); err != nil {
		return nil, decodeStatus(err), err
	}
	if err := rejectTrailingJSON(dec); err != nil {
		return nil, decodeStatus(err), err
	}
	if in == nil {
		in = tool.Input{}
	}
	return in, http.StatusOK, nil
}

func decodeStatus(err error) int {
	var maxErr *http.MaxBytesError
	if errors.As(err, &maxErr) {
		return http.StatusRequestEntityTooLarge
	}
	return http.StatusBadRequest
}

func rejectTrailingJSON(dec *json.Decoder) error {
	var extra json.RawMessage
	err := dec.Decode(&extra)
	if errors.Is(err, io.EOF) {
		return nil
	}
	if err == nil {
		return errBadJSONBody
	}
	return err
}

func jsonContentType(header string) bool {
	media, _, err := mime.ParseMediaType(header)
	return err == nil && media == uiconst.ContentTypeJSON
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set(uiconst.HeaderContentType, contentTypeJSON)
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeAPIError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, errorBody{Error: msg})
}
