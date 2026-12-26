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

package plugin

import (
	"errors"
	"strings"

	"github.com/os-artificer/AiT/internal/pkg/aitplugin"
	"github.com/os-artificer/AiT/internal/pkg/shellwords"
	"github.com/os-artificer/AiT/internal/web/tool"
)

var errUnclosed = errors.New(errUnclosedQuote)

// New returns a web catalog adapter for one discovered plugin.
// found must have a non-empty manifest name. The caller registers the returned tool.
func New(found aitplugin.Plugin) tool.Tool {
	return pluginTool{manifest: found.Manifest}
}

func specFromManifest(manifest aitplugin.Manifest) tool.Spec {
	title := manifest.Binary
	if title == "" {
		title = manifest.Name
	}
	return tool.Spec{
		ID:          manifest.Name,
		Title:       title,
		Description: describeManifest(manifest),
		Kind:        tool.KindExternalAIT,
		Fields: []tool.Field{
			{Name: fieldArgs, Label: labelArgs, Type: tool.FieldTextarea},
			{Name: fieldStdin, Label: labelStdin, Type: tool.FieldTextarea},
		},
	}
}

func describeManifest(manifest aitplugin.Manifest) string {
	parts := make([]string, 0, 3)
	if manifest.Short != "" {
		parts = append(parts, manifest.Short)
	}
	if manifest.Usage != "" {
		parts = append(parts, "Usage: "+manifest.Usage)
	}
	if len(manifest.Examples) > 0 {
		parts = append(parts, "Examples: "+strings.Join(manifest.Examples, "; "))
	}
	return strings.Join(parts, " ")
}

func parseArgLine(line string) ([]string, error) {
	line = strings.TrimSpace(line)
	if line == "" {
		return nil, nil
	}

	var words []string
	var cur strings.Builder
	var quote byte
	for i := 0; i < len(line); i++ {
		c := line[i]
		switch {
		case (c == '\'' || c == '"') && quote == 0:
			quote = c
		case c == quote:
			quote = 0
		case (c == ' ' || c == '\t' || c == '\n') && quote == 0:
			shellwords.Append(&words, &cur)
		default:
			cur.WriteByte(c)
		}
	}
	if quote != 0 {
		return nil, errUnclosed
	}
	shellwords.Append(&words, &cur)
	return words, nil
}
