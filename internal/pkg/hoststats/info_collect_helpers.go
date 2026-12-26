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
	"context"
	"net"
	"sort"
	"strings"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/mem"
	gnet "github.com/shirou/gopsutil/v4/net"
)

func hostInfoFromIdent(id HostIdent) HostInfo {
	return HostInfo{
		Hostname:        id.Hostname,
		User:            id.User,
		UID:             id.UID,
		OS:              id.OS,
		Arch:            id.Arch,
		Platform:        id.Platform,
		PlatformVersion: id.PlatformVersion,
		Kernel:          id.Kernel,
		CPUCores:        id.CPUs,
	}
}

func fillInfoUptime(ctx context.Context, info *HostInfo) {
	sec, err := host.UptimeWithContext(ctx)
	if err != nil || sec == 0 {
		return
	}
	info.UptimeSeconds = sec
}

func fillInfoCPU(ctx context.Context, info *HostInfo) {
	fillInfoCPUPhysical(ctx, info)
	stats, err := cpu.InfoWithContext(ctx)
	if err != nil {
		return
	}
	for _, st := range stats {
		fillInfoCPURecord(info, st)
	}
}

func fillInfoCPUPhysical(ctx context.Context, info *HostInfo) {
	n, err := cpu.CountsWithContext(ctx, false)
	if err != nil || n <= 0 {
		return
	}
	info.CPUPhysicalCores = n
}

func fillInfoCPURecord(info *HostInfo, st cpu.InfoStat) {
	if info.CPUModel == "" {
		info.CPUModel = strings.TrimSpace(st.ModelName)
	}
	if info.CPUVendor == "" {
		info.CPUVendor = strings.TrimSpace(st.VendorID)
	}
	if info.CPUMHz <= 0 && st.Mhz > 0 {
		info.CPUMHz = st.Mhz
	}
	if info.CPUCacheBytes == 0 && st.CacheSize > 0 {
		info.CPUCacheBytes = infoCPUCacheBytes(st.CacheSize)
	}
}

func fillInfoMemory(ctx context.Context, info *HostInfo) {
	if vm, err := mem.VirtualMemoryWithContext(ctx); err == nil && vm != nil {
		info.MemTotal = vm.Total
	}
	if sw, err := mem.SwapMemoryWithContext(ctx); err == nil && sw != nil {
		info.SwapTotal = sw.Total
	}
}

func collectInfoDisks(ctx context.Context) []InfoDisk {
	parts, err := disk.PartitionsWithContext(ctx, true)
	if err != nil {
		return nil
	}
	seen := map[string]bool{}
	var out []InfoDisk
	for _, p := range parts {
		d, ok := infoDiskFromPart(ctx, p, seen)
		if !ok {
			continue
		}
		out = append(out, d)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Mount < out[j].Mount
	})
	return out
}

func collectInfoNICs(ctx context.Context) []InfoNIC {
	ifaces, err := gnet.InterfacesWithContext(ctx)
	if err != nil {
		return nil
	}
	var out []InfoNIC
	for _, iface := range ifaces {
		addrs := nicAddrs(iface.Addrs)
		if len(addrs) == 0 {
			continue
		}
		out = append(out, InfoNIC{
			Name:  iface.Name,
			Up:    hasFlag(iface.Flags, "up"),
			Addrs: addrs,
		})
	}
	return out
}

func infoDiskFromPart(ctx context.Context, p disk.PartitionStat, seen map[string]bool) (InfoDisk, bool) {
	mount := strings.TrimSpace(p.Mountpoint)
	if mount == "" || seen[mount] || !keepInfoMount(mount, p.Fstype) {
		return InfoDisk{}, false
	}
	usage, err := disk.UsageWithContext(ctx, mount)
	if err != nil || usage == nil || usage.Total == 0 {
		return InfoDisk{}, false
	}
	seen[mount] = true
	return InfoDisk{Mount: mount, FS: p.Fstype, Size: usage.Total}, true
}

func keepInfoMount(mount, fs string) bool {
	mount = strings.TrimSpace(mount)
	if mount == "" {
		return false
	}
	if sameMount(mount, defaultMount()) {
		return true
	}
	return !skipInfoFS(fs)
}

func nicAddrs(list gnet.InterfaceAddrList) []string {
	var out []string
	for _, a := range list {
		addr := stripAddrMask(a.Addr)
		if addr == "" {
			continue
		}
		out = append(out, addr)
	}
	return out
}

func stripAddrMask(addr string) string {
	addr = strings.TrimSpace(addr)
	if addr == "" {
		return ""
	}
	if host, _, err := net.SplitHostPort(addr); err == nil {
		return host
	}
	if i := strings.IndexByte(addr, '/'); i >= 0 {
		return addr[:i]
	}
	return addr
}

func hasFlag(flags []string, want string) bool {
	for _, f := range flags {
		if strings.EqualFold(f, want) {
			return true
		}
	}
	return false
}

func choosePrimaryNIC(nics []InfoNIC, routeName string) string {
	if routeName != "" {
		for _, n := range nics {
			if n.Name == routeName {
				return n.Name
			}
		}
	}
	for _, n := range nics {
		if n.Up && !nicLoopback(n) {
			return n.Name
		}
	}
	for _, n := range nics {
		if !nicLoopback(n) {
			return n.Name
		}
	}
	if len(nics) > 0 {
		return nics[0].Name
	}
	return ""
}

func nicLoopback(n InfoNIC) bool {
	name := strings.ToLower(n.Name)
	if isLoopbackName(name) {
		return true
	}
	for _, a := range n.Addrs {
		ip := net.ParseIP(a)
		if ip != nil && ip.IsLoopback() {
			return true
		}
	}
	return false
}

func defaultRouteIface(nics []InfoNIC) string {
	conn, err := net.Dial("udp", infoRouteProbe)
	if err != nil {
		return ""
	}
	defer conn.Close()
	ua, ok := conn.LocalAddr().(*net.UDPAddr)
	if !ok || ua == nil || ua.IP == nil {
		return ""
	}
	want := ua.IP.String()
	for _, n := range nics {
		if nicHasAddr(n, want) {
			return n.Name
		}
	}
	return ""
}

func isLoopbackName(name string) bool {
	if name == "lo" {
		return true
	}
	if !strings.HasPrefix(name, "lo") || len(name) < 3 {
		return false
	}
	return name[2] >= '0' && name[2] <= '9'
}

func nicHasAddr(n InfoNIC, want string) bool {
	for _, a := range n.Addrs {
		if a == want {
			return true
		}
	}
	return false
}

func sortInfoNICs(info *HostInfo) {
	primary := info.PrimaryNIC
	sort.SliceStable(info.NICs, func(i, j int) bool {
		return nicRank(info.NICs[i], primary) < nicRank(info.NICs[j], primary)
	})
}

func nicRank(n InfoNIC, primary string) int {
	switch {
	case n.Name == primary:
		return 0
	case !nicLoopback(n):
		return 1
	default:
		return 2
	}
}
