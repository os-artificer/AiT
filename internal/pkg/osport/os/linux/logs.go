//go:build linux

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

package linux

import "github.com/os-artificer/AiT/internal/pkg/logsrc"

type logs struct{}

// Chains returns the Linux ailog source chains.
func (logs) Chains() (map[string][]logsrc.Layer, error) {
	return map[string][]logsrc.Layer{
		logsrc.SourceNameSystem: {
			logsrc.NativeJournalctlLayer(false),
			logsrc.DeferredLayer(logsrc.ProviderJournalFile, logsrc.ReasonNotImplemented),
			logsrc.BuiltinFilesLayer("syslog", []string{"/var/log/syslog", "/var/log/messages"}),
			kmsgLayer(),
		},
		logsrc.SourceNameKernel: {
			logsrc.NativeJournalctlLayer(true),
			kmsgLayer(),
			logsrc.BuiltinFilesLayer("kern.log", []string{"/var/log/kern.log"}),
		},
		logsrc.SourceNameAuth: {
			logsrc.NativeJournalctlLayer(false),
			logsrc.BuiltinFilesLayer("auth", []string{"/var/log/auth.log", "/var/log/secure"}),
		},
	}, nil
}

func kmsgLayer() logsrc.Layer {
	return logsrc.BuiltinOpenLayer(logsrc.SourceKmsg, func(r *logsrc.Resolver, q logsrc.Query) (logsrc.Source, error) {
		return &kmsgSource{}, nil
	})
}
