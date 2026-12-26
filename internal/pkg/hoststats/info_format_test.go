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
	"strings"
	"testing"
	"unicode/utf8"
)

func fixtureHostInfo() HostInfo {
	mount := defaultMount()
	return HostInfo{
		Hostname:         "devhost.example.com",
		User:             "alice",
		UptimeSeconds:    2*86400 + 5*3600,
		OS:               "darwin",
		Arch:             "arm64",
		Platform:         "darwin",
		PlatformVersion:  "25.6.0",
		Kernel:           "25.6.0",
		CPUModel:         "Apple M2",
		CPUVendor:        "Apple",
		CPUCores:         8,
		CPUPhysicalCores: 8,
		CPUMHz:           3200,
		CPUCacheBytes:    4 << 20,
		MemTotal:         16 << 30,
		SwapTotal:        2 << 30,
		Disks: []InfoDisk{
			{Mount: mount, FS: "apfs", Size: fixtureDiskBytes()},
			{Mount: "/extra", FS: "apfs", Size: 10 << 30},
		},
		NICs: []InfoNIC{
			{Name: "en0", Up: true, Addrs: []string{"192.0.2.10"}},
			{Name: "en1", Up: true, Addrs: []string{"192.0.2.11"}},
			{Name: "en2", Up: false, Addrs: []string{"192.0.2.12"}},
			{Name: "en3", Up: false, Addrs: []string{"192.0.2.13"}},
			{Name: "en4", Up: false, Addrs: []string{"192.0.2.14"}},
			{Name: "en5", Up: false, Addrs: []string{"192.0.2.15"}},
			{Name: "en6", Up: false, Addrs: []string{"192.0.2.16"}},
			{Name: "lo0", Up: true, Addrs: []string{"127.0.0.1"}},
		},
		PrimaryNIC: "en0",
	}
}

func fixtureDiskBytes() uint64 {
	gb := 494.4
	return uint64(gb * float64(uint64(1)<<30))
}

func TestFormatHostInfo_WideTwoColumn(t *testing.T) {
	out := FormatHostInfo(fixtureHostInfo(), InfoView{Width: 120, TTY: true})
	lines := strings.Split(out, "\n")
	if len(lines) < 8 {
		t.Fatalf("short output:\n%s", out)
	}
	if !strings.HasPrefix(lines[0], "Host") || !strings.Contains(lines[0], "Resources") {
		t.Fatalf("first line = %q", lines[0])
	}
	assertInfoGridAligned(t, lines)
	assertInfoGapSix(t, lines)
	assertSystemRightBlank(t, lines)
	if !strings.Contains(out, "(3 up / 8)") {
		t.Fatalf("net count missing:\n%s", out)
	}
	netLine := findInfoLine(lines, "Net")
	if netLine == "" || !strings.Contains(netLine, "(3 up / 8)") {
		t.Fatalf("net count not on Net line: %q", netLine)
	}
	if strings.Contains(out, "Disks") || strings.Contains(out, "Network") || strings.Contains(out, "/extra") || strings.Contains(out, "RAM") {
		t.Fatalf("default output listed extra inventory:\n%s", out)
	}
	assertInfoLinesFit(t, lines, 120)
}

func TestFormatHostInfo_Width80(t *testing.T) {
	info := fixtureHostInfo()
	out := FormatHostInfo(info, InfoView{Width: 80, TTY: true})
	lines := strings.Split(out, "\n")
	assertInfoLinesFit(t, lines, 80)
	if infoUseTwoCol(buildInfoCard(info), InfoView{Width: 80, TTY: true}) {
		assertInfoGridAligned(t, lines)
		assertInfoGapSix(t, lines)
		return
	}
	if strings.Contains(lines[0], "Resources") {
		t.Fatalf("stacked width 80 still two-column:\n%s", out)
	}
}

func TestFormatHostInfo_Width40Wraps(t *testing.T) {
	info := fixtureHostInfo()
	info.CPUModel = "Intel(R) Core(TM) i7-9750H CPU @ 2.60GHz"
	info.CPUCores = 12
	out := FormatHostInfo(info, InfoView{Width: 40, TTY: true})
	lines := strings.Split(out, "\n")
	if strings.Contains(lines[0], "Resources") {
		t.Fatalf("width 40 should stack:\n%s", out)
	}
	if !strings.Contains(out, "System") || !strings.Contains(out, "Resources") {
		t.Fatalf("missing sections:\n%s", out)
	}
	assertInfoLinesFit(t, lines, 40)
	cpuIdx := indexInfoLine(lines, "CPU")
	if cpuIdx < 0 || cpuIdx+1 >= len(lines) {
		t.Fatalf("CPU did not wrap:\n%s", out)
	}
	if strings.TrimSpace(lines[cpuIdx+1]) == "" || strings.HasPrefix(strings.TrimSpace(lines[cpuIdx+1]), "CPU") {
		t.Fatalf("CPU continuation missing:\n%s", out)
	}
}

func TestFormatHostInfo_NonTTYStackedNoWrap(t *testing.T) {
	info := fixtureHostInfo()
	info.CPUModel = "Intel(R) Core(TM) i7-9750H CPU @ 2.60GHz"
	out := FormatHostInfo(info, InfoView{Width: 40, TTY: false})
	lines := strings.Split(out, "\n")
	if strings.Contains(lines[0], "Resources") {
		t.Fatalf("non-TTY should stack:\n%s", out)
	}
	cpuLine := findInfoLine(lines, "CPU")
	if !strings.Contains(cpuLine, "Intel(R) Core(TM) i7-9750H CPU @ 2.60GHz") {
		t.Fatalf("non-TTY wrapped CPU: %q", cpuLine)
	}
}

func TestFormatHostInfo_AllTables(t *testing.T) {
	out := FormatHostInfo(fixtureHostInfo(), InfoView{Width: 120, TTY: true, All: true})
	for _, want := range []string{"Hostname", "Model", "RAM", "Disks", "MOUNT", "/extra", "Network", "IFACE", "en1", "192.0.2.11"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in:\n%s", want, out)
		}
	}
}

func TestFormatHostInfo_SectionFlags(t *testing.T) {
	info := fixtureHostInfo()
	cpuOut := FormatHostInfo(info, InfoView{Width: 120, TTY: true, CPU: true})
	if !strings.Contains(cpuOut, "Hostname") || !strings.Contains(cpuOut, "Model") {
		t.Fatalf("cpu section missing card or Model:\n%s", cpuOut)
	}
	if strings.Contains(cpuOut, "RAM") || strings.Contains(cpuOut, "Disks") || strings.Contains(cpuOut, "Network") {
		t.Fatalf("cpu flag listed other sections:\n%s", cpuOut)
	}

	memOut := FormatHostInfo(info, InfoView{Width: 120, TTY: true, Mem: true})
	if !strings.Contains(memOut, "Hostname") || !strings.Contains(memOut, "RAM") {
		t.Fatalf("mem section missing card or RAM:\n%s", memOut)
	}
	if strings.Contains(memOut, "Model") || strings.Contains(memOut, "Disks") || strings.Contains(memOut, "Network") {
		t.Fatalf("mem flag listed other sections:\n%s", memOut)
	}

	diskOut := FormatHostInfo(info, InfoView{Width: 120, TTY: true, Disk: true})
	if !strings.Contains(diskOut, "Hostname") || !strings.Contains(diskOut, "Disks") {
		t.Fatalf("disk section missing:\n%s", diskOut)
	}
	if strings.Contains(diskOut, "Network") || strings.Contains(diskOut, "Model") || strings.Contains(diskOut, "RAM") {
		t.Fatalf("disk flag listed other sections:\n%s", diskOut)
	}

	netOut := FormatHostInfo(info, InfoView{Width: 120, TTY: true, Net: true})
	if !strings.Contains(netOut, "Hostname") || !strings.Contains(netOut, "Network") {
		t.Fatalf("net section missing:\n%s", netOut)
	}
	if strings.Contains(netOut, "Disks") || strings.Contains(netOut, "Model") || strings.Contains(netOut, "RAM") {
		t.Fatalf("net flag listed other sections:\n%s", netOut)
	}

	combo := FormatHostInfo(info, InfoView{Width: 120, TTY: true, CPU: true, Disk: true})
	cpuIdx := strings.Index(combo, "\n  Model")
	diskIdx := strings.Index(combo, "\nDisks")
	if cpuIdx < 0 || diskIdx < 0 || cpuIdx > diskIdx {
		t.Fatalf("cpu --disk order:\n%s", combo)
	}
	if strings.Contains(combo, "RAM") || strings.Contains(combo, "Network") {
		t.Fatalf("cpu --disk listed hidden sections:\n%s", combo)
	}
}

func TestFormatHostInfo_OmitsEmptyCPUAndSwap(t *testing.T) {
	info := fixtureHostInfo()
	info.CPUVendor = ""
	info.CPUMHz = 0
	info.CPUCacheBytes = 0
	info.SwapTotal = 0
	out := FormatHostInfo(info, InfoView{TTY: false, All: true})
	if !strings.Contains(out, "Model") || !strings.Contains(out, "Cores") || !strings.Contains(out, "RAM") {
		t.Fatalf("required fields missing:\n%s", out)
	}
	for _, skip := range []string{"Vendor", "MHz", "Cache"} {
		if strings.Contains(out, skip) {
			t.Fatalf("empty %s rendered:\n%s", skip, out)
		}
	}
	if strings.Contains(out, "  Swap") {
		t.Fatalf("empty swap rendered:\n%s", out)
	}
}

func TestFormatHostInfo_CPUSectionWrapsWidth80(t *testing.T) {
	info := fixtureHostInfo()
	info.CPUModel = "Example CPU Model Name That Is Long Enough To Wrap When Printed In The Appended CPU Section At Width Eighty"
	out := FormatHostInfo(info, InfoView{Width: 80, TTY: true, CPU: true})
	lines := strings.Split(out, "\n")
	assertInfoLinesFit(t, lines, 80)
	modelIdx := indexInfoLine(lines, "Model")
	if modelIdx < 0 || modelIdx+1 >= len(lines) {
		t.Fatalf("Model did not wrap:\n%s", out)
	}
	if strings.TrimSpace(lines[modelIdx+1]) == "" {
		t.Fatalf("Model continuation missing:\n%s", out)
	}
}

func TestFormatHostInfo_AllNarrowFallback(t *testing.T) {
	out := FormatHostInfo(fixtureHostInfo(), InfoView{Width: 20, TTY: true, All: true})
	if strings.Contains(out, "MOUNT") || strings.Contains(out, "IFACE") {
		t.Fatalf("narrow --all should omit table headers:\n%s", out)
	}
	if !strings.Contains(out, "/extra") || !strings.Contains(out, "en1") {
		t.Fatalf("narrow --all missing records:\n%s", out)
	}
	assertInfoLinesFit(t, strings.Split(out, "\n"), 20)
}

func TestFormatHostInfo_SkipsEmptyFields(t *testing.T) {
	out := FormatHostInfo(HostInfo{Hostname: "devhost.example.com"}, InfoView{TTY: false})
	if !strings.Contains(out, "Hostname") {
		t.Fatalf("%s", out)
	}
	for _, skip := range []string{"User", "Uptime", "Memory", "Swap", "Disk", "Net", "CPU"} {
		if strings.Contains(out, skip) {
			t.Fatalf("empty field %s rendered:\n%s", skip, out)
		}
	}
}

func assertInfoGridAligned(t *testing.T, lines []string) {
	t.Helper()
	leftVal := infoValueCol(lines, "Hostname")
	for _, label := range []string{"User", "Uptime", "OS", "Arch", "Kernel", "CPU"} {
		if col := infoValueCol(lines, label); col >= 0 && col != leftVal {
			t.Fatalf("%s value col %d want %d", label, col, leftVal)
		}
	}
	rightLabel := infoLabelCol(lines, "Memory")
	for _, label := range []string{"Swap", "Disk", "Net"} {
		if col := infoLabelCol(lines, label); col >= 0 && col != rightLabel {
			t.Fatalf("%s label col %d want %d", label, col, rightLabel)
		}
	}
	rightVal := infoValueCol(lines, "Memory")
	for _, label := range []string{"Swap", "Disk", "Net"} {
		if col := infoValueCol(lines, label); col >= 0 && col != rightVal {
			t.Fatalf("%s value col %d want %d", label, col, rightVal)
		}
	}
}

func assertInfoGapSix(t *testing.T, lines []string) {
	t.Helper()
	hostLine := findInfoLine(lines, "Hostname")
	idx := strings.Index(hostLine, "devhost.example.com")
	if idx < 0 {
		t.Fatalf("hostname missing: %q", hostLine)
	}
	after := hostLine[idx+len("devhost.example.com"):]
	if !strings.HasPrefix(after, infoColumnGutter+infoIndent) {
		t.Fatalf("gap after hostname = %q", after)
	}
	if strings.HasPrefix(after, infoColumnGutter+infoIndent+" ") {
		t.Fatalf("gap wider than six spaces plus indent: %q", after)
	}
	resCol := infoLabelCol(lines, "Resources")
	memCol := infoLabelCol(lines, "Memory")
	diskCol := infoLabelCol(lines, "Disk")
	if resCol < 0 || memCol != resCol+len(infoIndent) {
		t.Fatalf("Resources col %d Memory col %d", resCol, memCol)
	}
	if diskCol >= 0 && diskCol != memCol {
		t.Fatalf("Disk col %d want %d", diskCol, memCol)
	}
}

func assertSystemRightBlank(t *testing.T, lines []string) {
	t.Helper()
	for _, line := range lines {
		trim := strings.TrimSpace(line)
		if strings.HasPrefix(trim, "System") || strings.HasPrefix(trim, "OS") || strings.HasPrefix(trim, "Arch") ||
			strings.HasPrefix(trim, "Kernel") || strings.HasPrefix(trim, "CPU") {
			if strings.Contains(line, "Memory") || strings.Contains(line, "Swap") || strings.Contains(line, "Disk") ||
				strings.Contains(line, "Net") || strings.Contains(line, "Resources") {
				t.Fatalf("system row has right column: %q", line)
			}
		}
	}
}

func assertInfoLinesFit(t *testing.T, lines []string, width int) {
	t.Helper()
	for _, line := range lines {
		if n := utf8.RuneCountInString(line); n > width {
			t.Fatalf("line width %d > %d: %q", n, width, line)
		}
	}
}

func findInfoLine(lines []string, label string) string {
	i := indexInfoLine(lines, label)
	if i < 0 {
		return ""
	}
	return lines[i]
}

func indexInfoLine(lines []string, label string) int {
	for i, line := range lines {
		if strings.Contains(line, label) {
			return i
		}
	}
	return -1
}

func infoValueCol(lines []string, label string) int {
	line := findInfoLine(lines, label)
	if line == "" {
		return -1
	}
	idx := strings.Index(line, label)
	rest := strings.TrimLeft(line[idx+len(label):], " ")
	if rest == "" {
		return -1
	}
	return utf8.RuneCountInString(line[:len(line)-len(rest)])
}

func infoLabelCol(lines []string, label string) int {
	line := findInfoLine(lines, label)
	if line == "" {
		return -1
	}
	idx := strings.Index(line, label)
	if idx < 0 {
		return -1
	}
	return utf8.RuneCountInString(line[:idx])
}
