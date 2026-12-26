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

package osport

import "maps"

var linuxInfoSkipExtra = []string{
	"cgroup",
	"cgroup2",
	"overlay",
	"bpf",
	"debugfs",
	"tracefs",
	"securityfs",
	"pstore",
	"configfs",
	"fusectl",
	"mqueue",
	"hugetlbfs",
	"rpc_pipefs",
	"nsfs",
	"binfmt_misc",
}

func init() {
	skip := maps.Clone(unixInfoSkipFS)
	for _, name := range linuxInfoSkipExtra {
		skip[name] = true
	}
	registerLeaf(LeafPriorityGOOS, Leaf{
		defaultMount:       "/",
		openSSHMissingHint: "OpenSSH client not found: install openssh-client (e.g. apt install openssh-client)",
		defaultEditor:      "vi",
		dataRootKind:       "xdg",
		depsInstallOK:      true,
		cpuCacheMul:        cpuCacheMulKB,
		skipInfoFS:         skip,
	})
}
