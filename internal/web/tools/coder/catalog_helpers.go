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
	"github.com/os-artificer/AiT/internal/pkg/toolname"
	"github.com/os-artificer/AiT/internal/web/tool"
)

// Tools returns the coder workbench catalog.
// Each tool maps one aitcoder operation to a dedicated form.
func Tools() []tool.Tool {
	ops := catalogOps()
	out := make([]tool.Tool, 0, len(ops))
	for _, item := range ops {
		out = append(out, opTool{item: item})
	}
	return out
}

func catalogOps() []op {
	ops := make([]op, 0, 22)
	for _, group := range codecGroups {
		ops = append(ops, codecOp(group, actionEncode, titleEncode, encodeDesc(group)))
		ops = append(ops, codecOp(group, actionDecode, titleDecode, decodeDesc(group)))
	}
	ops = append(ops, op{
		id:     idJSONFormat,
		group:  groupJSON,
		action: actionFormat,
		title:  titleFormat,
		desc:   "Pretty-print JSON, or minify it.",
		fields: []opField{minifyField},
	})
	ops = append(ops, op{
		id:     groupYAML + "." + actionFormat,
		group:  groupYAML,
		action: actionFormat,
		title:  titleFormat,
		desc:   "Format YAML.",
	})
	return ops
}

func codecOp(group, action, title, desc string) op {
	item := op{
		id:     group + "." + action,
		group:  group,
		action: action,
		title:  title,
		desc:   desc,
	}
	if group == groupURL && action == actionEncode {
		item.fields = []opField{urlEncodeModeField}
	}
	if group == groupURL && action == actionDecode {
		item.fields = []opField{urlDecodeModeField}
	}
	return item
}

func encodeDesc(group string) string {
	if group == groupBase64URL {
		return "Encode text as URL-safe Base64."
	}
	if group == groupURL {
		return "Percent-encode text. Default mode keeps only RFC 3986 unreserved characters."
	}
	return "Encode text as " + group + "."
}

func decodeDesc(group string) string {
	if group == groupBase64URL {
		return "Decode URL-safe Base64 back to bytes."
	}
	if group == groupURL {
		return "Percent-decode text."
	}
	return "Decode " + group + " back to bytes."
}

func specFromOp(item op) tool.Spec {
	fields := []tool.Field{
		{Name: fieldInput, Label: labelInput, Type: tool.FieldTextarea, Required: true},
	}
	for _, extra := range item.fields {
		fields = append(fields, tool.Field{
			Name:    extra.name,
			Label:   extra.label,
			Type:    tool.FieldSelect,
			Default: extra.def,
			Options: extra.options,
		})
	}
	return tool.Spec{
		ID:          item.id,
		Title:       item.title,
		Description: item.desc,
		Kind:        tool.KindExternalAIT,
		Tool:        toolname.Coder,
		Group:       item.group,
		Fields:      fields,
	}
}
