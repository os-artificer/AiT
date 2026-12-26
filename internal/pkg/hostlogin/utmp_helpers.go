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

import (
	"encoding/binary"
	"fmt"
	"os"
	"strings"
	"time"
)

// ParseUtmpFile reads a glibc-style utmp/wtmp/btmp file (384-byte records).
// kind tags each record; includeSystem keeps BOOT/runlevel (normally false for login).
func ParseUtmpFile(path, kind string, includeSystem bool) ([]Record, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if len(data)%utmpRecordSize != 0 {
		return nil, fmt.Errorf("unexpected utmp size %d", len(data))
	}

	out := make([]Record, 0, len(data)/utmpRecordSize)
	for off := 0; off+utmpRecordSize <= len(data); off += utmpRecordSize {
		rec := data[off : off+utmpRecordSize]
		typ := int16(binary.LittleEndian.Uint16(rec[0:2]))
		if !includeSystem && isSystemUtmpType(typ) {
			continue
		}
		// Login history excludes BOOT/runlevel; only USER_PROCESS rows are users.
		if typ != utmpTypeUserProcess {
			continue
		}

		user := cString(rec[44:76])
		if user == "" {
			continue
		}
		tty := cString(rec[8:40])
		host := cString(rec[76:332])
		sec := int64(int32(binary.LittleEndian.Uint32(rec[340:344])))
		var ts *time.Time
		if sec > 0 {
			t := time.Unix(sec, 0)
			ts = &t
		}
		out = append(out, Record{
			Kind: kind,
			User: user,
			TTY:  tty,
			Host: host,
			Time: ts,
		})
	}
	return out, nil
}

func isSystemUtmpType(typ int16) bool {
	switch typ {
	case utmpTypeRunLevel, utmpTypeBootTime, utmpTypeNewTime, utmpTypeOldTime,
		utmpTypeInitProcess, utmpTypeLoginProcess, utmpTypeDeadProcess, utmpTypeEmpty:
		return true
	default:
		return false
	}
}

func cString(b []byte) string {
	n := 0
	for n < len(b) && b[n] != 0 {
		n++
	}
	return strings.TrimSpace(string(b[:n]))
}
