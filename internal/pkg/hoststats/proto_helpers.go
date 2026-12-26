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

const (
	// ProtoNameICMP is the ICMP protocol label in OS counters.
	ProtoNameICMP = "icmp"
)

// ProtoRaw holds absolute protocol counters used to derive per-second rates.
type ProtoRaw struct {
	TCPIn, TCPOut, TCPRetrans, TCPEstab, TCPOpens uint64
	UDPIn, UDPOut, UDPNoPort, UDPInErr            uint64
	ICMPIn, ICMPOut, ICMPInErr, ICMPOutErr        uint64
	ARPIn, ARPOut, ARPEnts, ARPIncomp, ARPLookups uint64
}

func protoStatsFromRaw(cur, prev ProtoRaw, dt float64, havePrev bool) ProtoStats {
	out := ProtoStats{
		TCP: TCPStat{
			Estab: cur.TCPEstab,
			Opens: cur.TCPOpens,
		},
		UDP: UDPStat{
			NoPort: cur.UDPNoPort,
			InErr:  cur.UDPInErr,
		},
		ARP: ARPStat{
			Entries:    cur.ARPEnts,
			Incomplete: cur.ARPIncomp,
		},
		ICMP: ICMPStat{
			InErr:  cur.ICMPInErr,
			OutErr: cur.ICMPOutErr,
		},
	}
	if !havePrev || dt <= 0 {
		return out
	}
	out.TCP.InPerSec = float64(cur.TCPIn-prev.TCPIn) / dt
	out.TCP.OutPerSec = float64(cur.TCPOut-prev.TCPOut) / dt
	out.TCP.RetransPerSec = float64(cur.TCPRetrans-prev.TCPRetrans) / dt
	out.UDP.InPerSec = float64(cur.UDPIn-prev.UDPIn) / dt
	out.UDP.OutPerSec = float64(cur.UDPOut-prev.UDPOut) / dt
	out.ICMP.InPerSec = float64(cur.ICMPIn-prev.ICMPIn) / dt
	out.ICMP.OutPerSec = float64(cur.ICMPOut-prev.ICMPOut) / dt
	out.ARP.InPerSec = float64(cur.ARPIn-prev.ARPIn) / dt
	out.ARP.OutPerSec = float64(cur.ARPOut-prev.ARPOut) / dt
	out.ARP.LookupsPerSec = float64(cur.ARPLookups-prev.ARPLookups) / dt
	return out
}

// ProtoMapGet returns the first non-negative stats map value for keys.
func ProtoMapGet(m map[string]int64, keys ...string) uint64 {
	for _, k := range keys {
		if v, ok := m[k]; ok && v >= 0 {
			return uint64(v)
		}
	}
	return 0
}
