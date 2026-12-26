//go:build darwin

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

package darwin

import "github.com/os-artificer/AiT/internal/pkg/logsrc"

type logs struct{}

// Chains returns the Darwin ailog source chains.
func (logs) Chains() (map[string][]logsrc.Layer, error) {
	return map[string][]logsrc.Layer{
		logsrc.SourceNameSystem: {
			logsrc.NativeLogShowLayer(true),
			logsrc.NativeLogShowLayer(false),
			logsrc.BuiltinFilesLayer("system.log", []string{"/var/log/system.log"}),
			logsrc.DeferredLayer(logsrc.ProviderASL, logsrc.ReasonNotImplemented),
		},
		logsrc.SourceNameInstall: {
			logsrc.BuiltinFilesLayer("install.log", []string{"/var/log/install.log"}),
		},
	}, nil
}
