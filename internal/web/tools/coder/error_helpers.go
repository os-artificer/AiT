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
	"context"
	"errors"
	"strings"

	"github.com/os-artificer/AiT/internal/web/aitrun"
)

func pageError(item op, out aitrun.Result, runErr error) string {
	text := strings.TrimSpace(out.Stderr)
	if text == "" && runErr != nil {
		text = runErr.Error()
	}
	if isTimeout(runErr, text) {
		return msgTimeout
	}
	if strings.Contains(text, cliNotInstalled) {
		return msgCoderMissing
	}
	first := firstLine(text)
	if first == cliEmptyInput || first == cliMissingInput {
		return msgEmptyInput
	}
	if item.action == actionDecode {
		return decodeFallback(item.group)
	}
	if msg := invalidMessage(first); msg != "" {
		return msg
	}
	if item.action == actionFormat {
		return formatFallback(item.group)
	}
	return msgFailed
}

func isTimeout(runErr error, text string) bool {
	if errors.Is(runErr, context.DeadlineExceeded) {
		return true
	}
	return strings.Contains(text, cliDeadline)
}

func firstLine(text string) string {
	line, _, _ := strings.Cut(text, "\n")
	return strings.TrimSpace(line)
}

func invalidMessage(first string) string {
	switch {
	case strings.HasPrefix(first, cliInvalidJSON):
		return msgInvalidJSON
	case strings.HasPrefix(first, cliInvalidYAML):
		return msgInvalidYAML
	default:
		return ""
	}
}

func decodeFallback(group string) string {
	switch group {
	case groupBase2:
		return msgInvalidBase2
	case groupBin:
		return msgInvalidBin
	case groupBase8:
		return msgInvalidBase8
	case groupOct:
		return msgInvalidOct
	case groupHex:
		return msgInvalidHex
	case groupBase16:
		return msgInvalidBase16
	case groupBase32:
		return msgInvalidBase32
	case groupBase64:
		return msgInvalidBase64
	case groupBase64URL:
		return msgInvalidBase64URL
	case groupURL:
		return msgInvalidURL
	default:
		return msgFailed
	}
}

func formatFallback(group string) string {
	if group == groupJSON {
		return msgInvalidJSON
	}
	if group == groupYAML {
		return msgInvalidYAML
	}
	return msgFailed
}
