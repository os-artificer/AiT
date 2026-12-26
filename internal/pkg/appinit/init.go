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

// Package appinit binds OS capability backends once per process.
package appinit

import (
	"sync"

	"github.com/os-artificer/AiT/internal/pkg/hostlogin"
	"github.com/os-artificer/AiT/internal/pkg/hoststats"
	"github.com/os-artificer/AiT/internal/pkg/keepalive"
	"github.com/os-artificer/AiT/internal/pkg/logsrc"
)

var initOnce sync.Once

// MustInit installs OS backends from the GOOS-selected capability set.
// Safe to call multiple times; only the first call performs binding.
// Product cmd/*/main.go must call MustInit before Run.
func MustInit() {
	initOnce.Do(bindSelected)
}

// BindForTest re-applies the GOOS-selected backends (tests that override Use*).
func BindForTest() {
	bindSelected()
}

func bindSelected() {
	hostlogin.UseLoginList(selected.LoginList)
	hostlogin.UseLoginClear(selected.LoginClear)
	logsrc.UseLogs(selected.Logs)
	hoststats.UseHostMetrics(selected.HostMetrics)
	keepalive.UseOSPort(selected.Supervisor)
	keepalive.UseLimiter(selected.Limiter)
}
