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

// Package tool defines the online-tool contract and registry.
package tool

const (
	// KindBuiltin is an in-process AiT web tool.
	KindBuiltin = "builtin"
	// KindExternalAIT is an external tool that runs a discovered AiT plugin.
	KindExternalAIT = "external_ait"
	// KindExternalSys is an external tool that runs a whitelisted non-AiT binary.
	KindExternalSys = "external_sys"

	// FieldString is a text input.
	FieldString = "string"
	// FieldTextarea is a multi-line text input.
	FieldTextarea = "textarea"
	// FieldSelect is a fixed-choice input.
	FieldSelect = "select"
)

// Field describes one tool input rendered by the schema-driven page.
type Field struct {
	Name     string   `json:"name"`
	Label    string   `json:"label"`
	Type     string   `json:"type"`
	Required bool     `json:"required"`
	Default  string   `json:"default,omitempty"`
	Options  []string `json:"options,omitempty"`
}

// Spec is the catalog and form description of one online tool.
type Spec struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Kind        string  `json:"kind"`
	Tool        string  `json:"tool,omitempty"`
	Group       string  `json:"group,omitempty"`
	Fields      []Field `json:"fields"`
}

// Input is the JSON object posted to run a tool.
type Input map[string]string

// Result is the JSON object returned after a successful run.
type Result map[string]any
