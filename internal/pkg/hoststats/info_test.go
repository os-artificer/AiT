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

package hoststats

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"
)

func TestCollectHostInfo_Identity(t *testing.T) {
	info, err := CollectHostInfo(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if info.OS == "" || info.Arch == "" {
		t.Fatalf("os/arch empty: %+v", info)
	}
	if info.CPUCores < 1 {
		t.Fatalf("cpu cores = %d", info.CPUCores)
	}
}

func TestCollectHostInfo_Canceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := CollectHostInfo(ctx); err == nil {
		t.Fatal("expected canceled context error")
	}
}

func TestWriteHostInfoJSON_FullInventory(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteHostInfoJSON(&buf, fixtureHostInfo()); err != nil {
		t.Fatal(err)
	}
	var got HostInfo
	if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Hostname != "devhost.example.com" || len(got.Disks) != 2 || len(got.NICs) != 8 {
		t.Fatalf("%+v", got)
	}
	if got.CPUVendor != "Apple" || got.CPUMHz != 3200 || got.CPUCacheBytes != 4<<20 || got.CPUPhysicalCores != 8 {
		t.Fatalf("cpu fields %+v", got)
	}
}

func TestKeepInfoMount_DefaultProc(t *testing.T) {
	mount := defaultMount()
	if !keepInfoMount(mount, "proc") {
		t.Fatalf("default mount %q dropped for proc", mount)
	}
	if keepInfoMount("/boot", "proc") && skipInfoFS("proc") {
		t.Fatal("non-default proc mount kept")
	}
}

func TestKeepInfoMount_DefaultOverlay(t *testing.T) {
	mount := defaultMount()
	if !keepInfoMount(mount, "overlay") {
		t.Fatalf("default mount %q dropped for overlay", mount)
	}
	if skipInfoFS("overlay") && keepInfoMount("/var/lib/docker", "overlay") {
		t.Fatal("non-default overlay mount kept")
	}
}

func TestChoosePrimaryNIC_RouteThenFallback(t *testing.T) {
	nics := []InfoNIC{
		{Name: "lo0", Up: true, Addrs: []string{"127.0.0.1"}},
		{Name: "en1", Up: true, Addrs: []string{"192.0.2.11"}},
		{Name: "en0", Up: false, Addrs: []string{"192.0.2.10"}},
	}
	if got := choosePrimaryNIC(nics, "en0"); got != "en0" {
		t.Fatalf("route = %q", got)
	}
	if got := choosePrimaryNIC(nics, ""); got != "en1" {
		t.Fatalf("fallback = %q", got)
	}
}
