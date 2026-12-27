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

package coder

const (
	actionEncode = "encode"
	actionDecode = "decode"
	actionFormat = "format"

	groupBase2     = "base2"
	groupBin       = "bin"
	groupBase8     = "base8"
	groupOct       = "oct"
	groupHex       = "hex"
	groupBase16    = "base16"
	groupBase32    = "base32"
	groupBase64    = "base64"
	groupBase64URL = "base64url"
	groupURL       = "url"
	groupJSON      = "json"
	groupYAML      = "yaml"

	fieldInput  = "input"
	fieldMinify = "minify"
	fieldMode   = "mode"
	labelInput  = "Input"
	labelMinify = "Minify"
	labelMode   = "Mode"

	valueFalse       = "false"
	valueTrue        = "true"
	modeDefault      = "default"
	modeKeepReserved = "keep-reserved"
	modeForm         = "form"

	flagMinify       = "--minify"
	flagKeepReserved = "--keep-reserved"
	flagForm         = "--form"

	idJSONFormat = "json.format"
	idURLEncode  = "url.encode"
	idURLDecode  = "url.decode"

	titleEncode = "Encode"
	titleDecode = "Decode"
	titleFormat = "Format"

	resultStdout    = "stdout"
	resultStderr    = "stderr"
	resultStdoutHex = "stdout_hex"
	resultTruncated = "truncated"
	resultOK        = "ok"
	resultError     = "error"

	hexSeparator = " "

	cliEmptyInput   = "empty input"
	cliMissingInput = "missing input"
	cliInvalidJSON  = "invalid JSON"
	cliInvalidYAML  = "invalid YAML"
	cliNotInstalled = "is not installed"
	cliDeadline     = "context deadline exceeded"

	msgEmptyInput       = "Enter some input, then run again."
	msgInvalidBase2     = "This input is not valid Base2. Use only 0 and 1, with optional spaces or a 0b prefix."
	msgInvalidBin       = "This input is not valid binary. Use only 0 and 1, with optional spaces or a 0b prefix."
	msgInvalidBase8     = "This input is not valid Base8. Use digits 0 through 7, with an optional 0o prefix."
	msgInvalidOct       = "This input is not valid octal. Use digits 0 through 7, with an optional 0o prefix."
	msgInvalidHex       = "This input is not valid hex. Use digits 0-9 and letters a-f, with an optional 0x prefix."
	msgInvalidBase16    = "This input is not valid Base16. Use digits 0-9 and letters a-f, with an optional 0x prefix."
	msgInvalidBase32    = "This input is not valid Base32."
	msgInvalidBase64    = "This input is not valid Base64."
	msgInvalidBase64URL = "This input is not valid Base64url."
	msgInvalidURL       = "This input is not valid URL encoding."
	msgInvalidJSON      = "This input is not valid JSON."
	msgInvalidYAML      = "This input is not valid YAML."
	msgTimeout          = "The operation timed out. Try again."
	msgCoderMissing     = "aitcoder is not installed."
	msgFailed           = "The operation failed. Check the input and try again."
)
