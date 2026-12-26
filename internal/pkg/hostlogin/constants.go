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

package hostlogin

const (
	// KindAll merges session, login, and failed then applies Limit.
	KindAll = "all"
	// KindSession is current interactive sessions (who-like).
	KindSession = "session"
	// KindLogin is successful login history (last-like; no BOOT/runlevel).
	KindLogin = "login"
	// KindFailed is failed login attempts (lastb-like).
	KindFailed = "failed"

	// DefaultLimit is the default row cap after filter/sort.
	DefaultLimit = 100
	// MaxLimit caps --limit.
	MaxLimit = 5000

	// LinuxUtmpPath is the classic utmp path on Linux.
	LinuxUtmpPath = "/var/run/utmp"
	// LinuxWtmpPath is the classic wtmp path on Linux.
	LinuxWtmpPath = "/var/log/wtmp"
	// LinuxBtmpPath is the classic btmp path on Linux.
	LinuxBtmpPath = "/var/log/btmp"

	// Linux glibc utmp record size on amd64/arm64.
	utmpRecordSize = 384

	utmpTypeEmpty        int16 = 0
	utmpTypeRunLevel     int16 = 1
	utmpTypeBootTime     int16 = 2
	utmpTypeNewTime      int16 = 3
	utmpTypeOldTime      int16 = 4
	utmpTypeInitProcess  int16 = 5
	utmpTypeLoginProcess int16 = 6
	utmpTypeUserProcess  int16 = 7
	utmpTypeDeadProcess  int16 = 8

	humanTimeLayout = "2006-01-02 15:04:05"
	dashHuman       = "-"
)
