//go:build linux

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

package linux

import (
	"context"

	"github.com/os-artificer/AiT/internal/pkg/hoststats"
)

type hostMetrics struct{}

// SampleProtoRaw samples Linux protocol counters.
func (hostMetrics) SampleProtoRaw(ctx context.Context) (hoststats.ProtoRaw, error) {
	return sampleProtoRaw(ctx)
}

// EnrichConnAge fills Linux connection ages from fd/conntrack.
func (hostMetrics) EnrichConnAge(conns []hoststats.ConnStat) {
	enrichConnAge(conns)
}

// ProtoNotes returns Linux protocol source notes.
func (hostMetrics) ProtoNotes() string {
	return "TCP/UDP/ICMP via /proc; ARP table + lookup rates (best-effort)"
}

// SupportNotes returns Linux process peer notes.
func (hostMetrics) SupportNotes(base string) string {
	return base + "; TCP peer summary best-effort"
}
