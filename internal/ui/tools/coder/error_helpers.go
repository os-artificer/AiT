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

	"github.com/os-artificer/AiT/internal/pkg/coderfail"
	"github.com/os-artificer/AiT/internal/ui/aitrun"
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
	if first == coderfail.EmptyInput || first == coderfail.MissingInput {
		return msgEmptyInput
	}
	if msg := invalidMessage(item, first); msg != "" {
		return msg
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

func invalidMessage(item op, first string) string {
	switch {
	case strings.HasPrefix(first, coderfail.InvalidJSON):
		return msgInvalidJSON
	case strings.HasPrefix(first, coderfail.InvalidYAML):
		return msgInvalidYAML
	case strings.HasPrefix(first, coderfail.InvalidBase2):
		return decodeInvalid(item.group, msgInvalidBin, msgInvalidBase2)
	case strings.HasPrefix(first, coderfail.InvalidBase8):
		return decodeInvalid(item.group, msgInvalidOct, msgInvalidBase8)
	case strings.HasPrefix(first, coderfail.InvalidBase16):
		return decodeInvalid(item.group, msgInvalidHex, msgInvalidBase16)
	case strings.HasPrefix(first, coderfail.InvalidBase32):
		return msgInvalidBase32
	case strings.HasPrefix(first, coderfail.InvalidBase64URL):
		return msgInvalidBase64URL
	case strings.HasPrefix(first, coderfail.InvalidBase64):
		return msgInvalidBase64
	case strings.HasPrefix(first, coderfail.InvalidURL):
		return msgInvalidURL
	default:
		return ""
	}
}

func decodeInvalid(group, aliasMsg, primaryMsg string) string {
	if group == groupBin || group == groupOct || group == groupHex {
		return aliasMsg
	}
	return primaryMsg
}
