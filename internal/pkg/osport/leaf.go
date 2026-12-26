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

import (
	"fmt"
	"strings"
	"sync"
)

// unixInfoSkipFS is the shared Unix skip set for `aithost info` disk inventory.
var unixInfoSkipFS = map[string]bool{
	"devfs":    true,
	"autofs":   true,
	"proc":     true,
	"sysfs":    true,
	"tmpfs":    true,
	"devtmpfs": true,
}

// Leaf priority bands for registerLeaf (higher wins).
const (
	LeafPriorityFallback = 0
	LeafPriorityUnix     = 1
	LeafPriorityGOOS     = 2

	cpuCacheMulKB    = 1024
	cpuCacheMulBytes = 1
)

// Leaf holds OS-specific leaf primitives (Paths/Terminal/Process/Release/host-info).
type Leaf struct {
	defaultMount       string
	openSSHMissingHint string
	defaultEditor      string
	dataRootKind       string // "xdg" | "darwin" | "windows" | "fallback"
	windowsShell       bool
	depsInstallOK      bool // local package-manager install supported
	cpuCacheMul        int
	skipInfoFS         map[string]bool
}

type leafEntry struct {
	priority int
	leaf     Leaf
}

var (
	leafMu      sync.Mutex
	leafEntries []leafEntry
	leafOnce    sync.Once
	activeLeaf  Leaf
)

// registerLeaf records a leaf implementation at priority.
// The highest priority registration wins; ties keep the first registered.
func registerLeaf(priority int, leaf Leaf) {
	leafMu.Lock()
	defer leafMu.Unlock()
	leafEntries = append(leafEntries, leafEntry{priority: priority, leaf: leaf})
}

func resolveLeaf() Leaf {
	leafOnce.Do(func() {
		leafMu.Lock()
		defer leafMu.Unlock()
		best := leafEntry{priority: -1}
		for _, e := range leafEntries {
			if e.priority > best.priority {
				best = e
			}
		}
		if best.priority >= 0 {
			activeLeaf = best.leaf
		}
	})
	return activeLeaf
}

// ActiveLeaf returns the highest-priority registered leaf (or zero value).
func ActiveLeaf() Leaf {
	return resolveLeaf()
}

// DefaultMount returns the default disk mount path for this OS (AH63).
func (l Leaf) DefaultMount() string {
	if l.defaultMount == "" {
		return "/"
	}
	return l.defaultMount
}

// OpenSSHMissingHint returns the install hint when ssh is not found.
func (l Leaf) OpenSSHMissingHint() string {
	if l.openSSHMissingHint == "" {
		return "OpenSSH client not found: install openssh-client"
	}
	return l.openSSHMissingHint
}

// DefaultEditor returns the OS default editor command name.
func (l Leaf) DefaultEditor() string {
	if l.defaultEditor == "" {
		return "vi"
	}
	return l.defaultEditor
}

// DataRootKind returns the AppRoot formula kind for this OS.
func (l Leaf) DataRootKind() string {
	if l.dataRootKind == "" {
		return "xdg"
	}
	return l.dataRootKind
}

// IsWindowsShell reports whether local shell/process helpers should use Windows semantics.
func (l Leaf) IsWindowsShell() bool {
	return l.windowsShell
}

// DepsInstallSupported reports whether local dependency install commands are supported.
func (l Leaf) DepsInstallSupported() bool {
	return l.depsInstallOK
}

// CPUCacheBytes converts a gopsutil CacheSize value to bytes for this OS.
// raw is the platform CacheSize; values <= 0 return 0. A zero Leaf returns 0.
func (l Leaf) CPUCacheBytes(raw int32) uint64 {
	if raw <= 0 || l.cpuCacheMul <= 0 {
		return 0
	}
	return uint64(raw) * uint64(l.cpuCacheMul)
}

// SkipInfoFS reports whether fs is omitted from the info disk inventory.
// fs is matched case-insensitively after trim. A nil skip map returns false.
func (l Leaf) SkipInfoFS(fs string) bool {
	if len(l.skipInfoFS) == 0 {
		return false
	}
	return l.skipInfoFS[strings.ToLower(strings.TrimSpace(fs))]
}

// ErrUnsupportedWrap wraps ErrUnsupported with a capability name.
func ErrUnsupportedWrap(name string) error {
	return fmt.Errorf("%w: %s", ErrUnsupported, name)
}

func init() {
	registerLeaf(LeafPriorityFallback, Leaf{
		defaultMount:       "/",
		openSSHMissingHint: "OpenSSH client not found: install openssh-client",
		defaultEditor:      "vi",
		dataRootKind:       "xdg",
		depsInstallOK:      false,
		cpuCacheMul:        cpuCacheMulKB,
		skipInfoFS:         unixInfoSkipFS,
	})
}
