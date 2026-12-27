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

// Package ui embeds the schema-driven UI pages.
package ui

import "embed"

//go:embed static/index.html static/app.js static/app.css
var staticFS embed.FS

var (
	// IndexHTML is the shared shell page for the catalog and tool workspace.
	IndexHTML = mustRead("static/index.html")
	// AppJS is the shared page script.
	AppJS = mustRead("static/app.js")
	// AppCSS is the shared page stylesheet.
	AppCSS = mustRead("static/app.css")
)
