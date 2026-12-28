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

import "github.com/os-artificer/AiT/internal/ui/uiconst"

const (
	pathRoot        = "/"
	pathStatic      = "/static/{name}"
	pathToolSegment = "{tool}"
	pathIDSegment   = "{id}"
	pathRunSuffix   = "/run"
	pathToolPage    = uiconst.ToolPagePrefix + pathToolSegment + "/" + pathIDSegment
	pathToolAPI     = uiconst.APIToolsPath + "/" + pathIDSegment
	pathToolRun     = uiconst.APIToolsPath + "/" + pathIDSegment + pathRunSuffix
	methodGET       = "GET"
	methodPOST      = "POST"

	errUnknownTool   = "unknown tool"
	errJSONOnly      = "content type must be application/json"
	errBadJSON       = "invalid JSON body"
	errBodyTooLarge  = "request body is too large"
	errRunFailed     = "The operation failed. Check the input and try again."
	contentTypeJSON  = uiconst.ContentTypeJSON + "; charset=utf-8"
	contentTypePlain = "text/plain; charset=utf-8"
	pathIDKey        = "id"
	pathToolKey      = "tool"

	contentTypeHTML = "text/html; charset=utf-8"
	contentTypeJS   = "text/javascript; charset=utf-8"
	contentTypeCSS  = "text/css; charset=utf-8"
	staticAppJS     = "app.js"
	staticAppCSS    = "app.css"
	staticNameKey   = "name"
	errPageMissing  = "page not found"
	htmlErrorPrefix = "<!DOCTYPE html><html><body><p>"
	htmlErrorSuffix = "</p></body></html>"

	headerContentTypeOptions = "X-Content-Type-Options"
	headerFrameOptions       = "X-Frame-Options"
	headerCSP                = "Content-Security-Policy"
	valueNoSniff             = "nosniff"
	valueDenyFrame           = "DENY"
	valuePageCSP             = "default-src 'self'; script-src 'self'; style-src 'self'; connect-src 'self'; frame-ancestors 'none'"
)
