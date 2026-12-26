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

// ListSources returns collector capability descriptions for this platform.
func ListSources() []SourceDesc {
	protoStatus := SourceStatusAvailable
	if CheckProtoSupported() != nil {
		protoStatus = SourceStatusUnavailable
	}
	return []SourceDesc{
		{ID: IDCPU, Name: "CPU usage", Status: SourceStatusAvailable, Notes: "aggregate percent via gopsutil"},
		{ID: IDMem, Name: "Memory usage", Status: SourceStatusAvailable, Notes: "virtual memory used/total"},
		{ID: IDDisk, Name: "Disk usage and IO", Status: SourceStatusAvailable, Notes: "default mount + IO byte rates"},
		{
			ID:     IDNet,
			Name:   "Network traffic",
			Status: SourceStatusAvailable,
			Notes:  "aggregate iface rates, errs, drops; `net --conn` lists sockets; AGE/CREATED Linux-only",
		},
		{ID: IDProto, Name: "Protocol stats", Status: protoStatus, Notes: protoNotes()},
		{
			ID:     IDProc,
			Name:   "Process list",
			Status: SourceStatusAvailable,
			Notes:  procNotes(),
		},
	}
}

func procNotes() string {
	base := "top processes by CPU/MEM/DISK + PEER listen/remote; default limit 10"
	m, err := activeHostMetrics()
	if err != nil {
		return base + "; limited support on this OS"
	}
	return m.SupportNotes(base)
}

func protoNotes() string {
	m, err := activeHostMetrics()
	if err != nil {
		return "protocol counters unavailable on this OS"
	}
	return m.ProtoNotes()
}
