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

// Package coderfail holds aitcoder first-line error sentinels shared with aitui.
package coderfail

const (
	// EmptyInput is the first stderr line when coder received no text.
	EmptyInput = "empty input"
	// MissingInput is the first stderr line when coder stdin is a terminal and no argument was given.
	MissingInput = "missing input"
	// InvalidJSON is the first stderr line when json format input is not valid JSON.
	InvalidJSON = "invalid JSON"
	// InvalidYAML is the first stderr line when yaml format input is not valid YAML.
	InvalidYAML = "invalid YAML"
	// InvalidBase2 is the first stderr line when base2 or bin decode input is not valid.
	InvalidBase2 = "invalid Base2"
	// InvalidBase8 is the first stderr line when base8 or oct decode input is not valid.
	InvalidBase8 = "invalid Base8"
	// InvalidBase16 is the first stderr line when base16 or hex decode input is not valid.
	InvalidBase16 = "invalid Base16"
	// InvalidBase32 is the first stderr line when base32 decode input is not valid.
	InvalidBase32 = "invalid Base32"
	// InvalidBase64 is the first stderr line when base64 decode input is not valid.
	InvalidBase64 = "invalid Base64"
	// InvalidBase64URL is the first stderr line when base64url decode input is not valid.
	InvalidBase64URL = "invalid Base64url"
	// InvalidURL is the first stderr line when url decode input is not valid percent-encoding.
	InvalidURL = "invalid URL encoding"
)
