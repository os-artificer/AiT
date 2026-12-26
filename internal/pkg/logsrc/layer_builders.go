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

package logsrc

// BuiltinFilesLayer builds a pure-Go text-file layer. Paths may contain globs.
func BuiltinFilesLayer(label string, paths []string) Layer {
	return builtinFiles(label, paths)
}

// DeferredLayer builds an always-unavailable placeholder for sources.
func DeferredLayer(provider, reason string) Layer {
	return deferredLayer(provider, reason)
}

// NativeJournalctlLayer builds the journalctl layer. kernel restricts to -k.
func NativeJournalctlLayer(kernel bool) Layer {
	return Layer{
		Kind:      LayerNative,
		Provider:  ToolJournalctl,
		Available: true,
		Open: func(r *Resolver, q Query) (Source, error) {
			if _, err := r.lookPath(ToolJournalctl); err != nil {
				return nil, fmtErrTool(ToolJournalctl)
			}
			return &JournalctlSource{Resolver: r, Kernel: kernel}, nil
		},
	}
}

// NativeLogShowLayer builds a macOS `log show` layer. ndjson selects structured output.
func NativeLogShowLayer(ndjson bool) Layer {
	style := LogShowStyleNDJSON
	if !ndjson {
		style = LogShowStyleSyslog
	}
	return Layer{
		Kind:      LayerNative,
		Provider:  ToolLog + " show --style " + style,
		Available: true,
		Open: func(r *Resolver, q Query) (Source, error) {
			if _, err := r.lookPath(ToolLog); err != nil {
				return nil, fmtErrTool(ToolLog)
			}
			return &LogShowSource{Resolver: r, NDJSON: ndjson}, nil
		},
	}
}

// BuiltinOpenLayer builds a builtin layer with a custom opener (e.g. kmsg from osport).
func BuiltinOpenLayer(provider string, open func(r *Resolver, q Query) (Source, error)) Layer {
	return Layer{
		Kind:      LayerBuiltin,
		Provider:  provider,
		Available: true,
		Open:      open,
	}
}
