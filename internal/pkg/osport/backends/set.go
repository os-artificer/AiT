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

// Package backends holds the capability set returned by each OS package.
package backends

import (
	"github.com/os-artificer/AiT/internal/pkg/hostlogin"
	"github.com/os-artificer/AiT/internal/pkg/hoststats"
	"github.com/os-artificer/AiT/internal/pkg/keepalive"
	"github.com/os-artificer/AiT/internal/pkg/logsrc"
)

// Set holds independently absentable OS capabilities for the current GOOS.
// A nil field means the capability is unsupported on this OS.
type Set struct {
	LoginList   hostlogin.LoginList
	LoginClear  hostlogin.LoginClear
	Logs        logsrc.Logs
	HostMetrics hoststats.HostMetrics
	Supervisor  keepalive.OSPort
	Limiter     keepalive.Limiter
}
