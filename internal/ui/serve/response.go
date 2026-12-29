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
	"html"
	"io"
	"net/http"
	"strings"

	"github.com/os-artificer/AiT/internal/ui/uiconst"
)

const (
	apiPrefix       = "/api/"
	contentTypeJSON = uiconst.ContentTypeJSON + "; charset=utf-8"
	contentTypeHTML = "text/html; charset=utf-8"
	htmlErrorPrefix = "<!DOCTYPE html><html><body><p>"
	htmlErrorSuffix = "</p></body></html>"
)

type errorBody struct {
	Error string `json:"error"`
}

// WriteJSON writes v as a JSON response.
// w receives the body. status is the HTTP status. The Content-Type is application/json with charset utf-8.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set(uiconst.HeaderContentType, contentTypeJSON)
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// WriteAPIError writes {"error": msg} with status.
// w receives the JSON body. msg is the public error text.
func writeAPIError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, errorBody{Error: msg})
}

// WriteHTMLError writes an escaped HTML error page.
// w receives the body. status is the HTTP status. msg is escaped before it is inserted into the page.
func writeHTMLError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set(uiconst.HeaderContentType, contentTypeHTML)
	w.WriteHeader(status)
	_, _ = io.WriteString(w, htmlErrorPrefix+html.EscapeString(msg)+htmlErrorSuffix)
}

// WriteGuardError writes a forbidden response for a rejected Host or Origin.
// w and r are the current response and request. /api/ paths receive JSON; other paths receive HTML.
func writeGuardError(w http.ResponseWriter, r *http.Request, status int, msg string) {
	if strings.HasPrefix(r.URL.Path, apiPrefix) {
		writeAPIError(w, status, msg)
		return
	}
	writeHTMLError(w, status, msg)
}
