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

// Package assets loads the aitui shell page and static files.
package assets

const (
	// IndexName is the shared shell page file.
	IndexName = "index.html"
	// ScriptName is the page script file.
	ScriptName = "app.js"
	// StyleName is the page stylesheet file.
	StyleName = "app.css"
)

// Source reads the three UI files used by the HTTP handlers.
type Source interface {
	// IndexHTML returns the shared shell page.
	IndexHTML() ([]byte, error)
	// Script returns app.js.
	Script() ([]byte, error)
	// Style returns app.css.
	Style() ([]byte, error)
}
