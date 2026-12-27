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

import (
	"encoding/hex"
	"strings"
	"unicode/utf8"

	"github.com/os-artificer/AiT/internal/web/aitrun"
	"github.com/os-artificer/AiT/internal/web/tool"
)

func resultFromRun(item op, out aitrun.Result, runErr error) tool.Result {
	stdout := out.Stdout
	result := tool.Result{
		resultStdout:    stdout,
		resultStderr:    out.Stderr,
		resultTruncated: out.Truncated,
		resultOK:        runErr == nil,
	}
	if !utf8.ValidString(stdout) {
		result[resultStdout] = ""
		result[resultStdoutHex] = hexDump(stdout)
	}
	if runErr != nil {
		result[resultStderr] = ""
		result[resultError] = pageError(item, out, runErr)
	}
	return result
}

func hexDump(text string) string {
	raw := hex.EncodeToString([]byte(text))
	if raw == "" {
		return ""
	}
	parts := make([]string, 0, len(raw)/2)
	for i := 0; i < len(raw); i += 2 {
		parts = append(parts, raw[i:i+2])
	}
	return strings.Join(parts, hexSeparator)
}
