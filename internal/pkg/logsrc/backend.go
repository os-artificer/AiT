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

import (
	"fmt"
	"sync"
)

// Logs provides the OS-specific source name → layer chain map.
type Logs interface {
	Chains() (map[string][]Layer, error)
}

type logsState struct {
	mu    sync.RWMutex
	bound bool
	logs  Logs
}

var defaultLogs = &logsState{}

type unsupportedLogs struct{}

func (unsupportedLogs) Chains() (map[string][]Layer, error) {
	return nil, fmt.Errorf("%w", ErrLogsUnsupported)
}

// UseLogs installs the Logs backend.
// A nil backend installs the unsupported implementation (ErrLogsUnsupported).
func UseLogs(logs Logs) {
	defaultLogs.mu.Lock()
	defer defaultLogs.mu.Unlock()
	defaultLogs.bound = true
	if logs == nil {
		defaultLogs.logs = unsupportedLogs{}
		return
	}
	defaultLogs.logs = logs
}

func activeLogs() (Logs, error) {
	defaultLogs.mu.RLock()
	defer defaultLogs.mu.RUnlock()
	if !defaultLogs.bound || defaultLogs.logs == nil {
		return nil, fmt.Errorf("%w", ErrBackendNotBound)
	}
	return defaultLogs.logs, nil
}
