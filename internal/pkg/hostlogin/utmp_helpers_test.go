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
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestParseUtmpFile_SkipsBootKeepsUser(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "wtmp")
	buf := make([]byte, utmpRecordSize*2)

	// BOOT_TIME row
	binary.LittleEndian.PutUint16(buf[0:2], uint16(utmpTypeBootTime))
	copy(buf[44:76], []byte("reboot"))
	binary.LittleEndian.PutUint32(buf[340:344], uint32(time.Now().Unix()))

	// USER_PROCESS row
	off := utmpRecordSize
	binary.LittleEndian.PutUint16(buf[off:off+2], uint16(utmpTypeUserProcess))
	copy(buf[off+8:off+40], []byte("pts/0"))
	copy(buf[off+44:off+76], []byte("alice"))
	copy(buf[off+76:off+332], []byte("10.0.0.2"))
	sec := time.Date(2026, 11, 28, 10, 0, 0, 0, time.UTC).Unix()
	binary.LittleEndian.PutUint32(buf[off+340:off+344], uint32(sec))

	if err := os.WriteFile(path, buf, 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := ParseUtmpFile(path, KindLogin, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].User != "alice" || got[0].Host != "10.0.0.2" {
		t.Fatalf("%+v", got)
	}
}
