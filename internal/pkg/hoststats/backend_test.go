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
	"errors"
	"testing"
)

type fakeHostMetrics struct{}

func (fakeHostMetrics) SampleProtoRaw(context.Context) (ProtoRaw, error) {
	return ProtoRaw{}, nil
}
func (fakeHostMetrics) ProtoNotes() string              { return "fake proto" }
func (fakeHostMetrics) SupportNotes(base string) string { return base + "; fake" }

func restoreHostMetrics(prev HostMetrics, prevErr error) {
	if prevErr != nil {
		defaultHostMetrics.mu.Lock()
		defaultHostMetrics.bound = false
		defaultHostMetrics.metrics = nil
		defaultHostMetrics.mu.Unlock()
		return
	}
	UseHostMetrics(prev)
}

func TestUseHostMetrics_NilIsUnsupported(t *testing.T) {
	prev, prevErr := activeHostMetrics()
	t.Cleanup(func() { restoreHostMetrics(prev, prevErr) })

	UseHostMetrics(nil)
	if err := CheckProtoSupported(); !errors.Is(err, ErrHostMetricsUnsupported) {
		t.Fatalf("CheckProtoSupported err=%v want ErrHostMetricsUnsupported", err)
	}

	m, err := activeHostMetrics()
	if err != nil {
		t.Fatalf("active: %v", err)
	}
	_, err = m.SampleProtoRaw(context.Background())
	if !errors.Is(err, ErrHostMetricsUnsupported) {
		t.Fatalf("SampleProtoRaw err=%v want ErrHostMetricsUnsupported", err)
	}

	srcs := ListSources()
	var proto *SourceDesc
	for i := range srcs {
		if srcs[i].ID == IDProto {
			proto = &srcs[i]
			break
		}
	}
	if proto == nil {
		t.Fatal("missing proto source")
	}
	if proto.Status != SourceStatusUnavailable {
		t.Fatalf("proto status=%q want %q", proto.Status, SourceStatusUnavailable)
	}
}

func TestCheckProtoSupported_BoundSupported(t *testing.T) {
	prev, prevErr := activeHostMetrics()
	t.Cleanup(func() { restoreHostMetrics(prev, prevErr) })

	UseHostMetrics(fakeHostMetrics{})
	if err := CheckProtoSupported(); err != nil {
		t.Fatalf("CheckProtoSupported: %v", err)
	}
}
