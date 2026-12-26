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
	"sync"
)

// HostMetrics provides OS-specific host metric helpers beyond gopsutil.
type HostMetrics interface {
	SampleProtoRaw(ctx context.Context) (ProtoRaw, error)
	ProtoNotes() string
	SupportNotes(base string) string
}

// ConnAgeEnricher optionally enriches connection AGE/CREATED (Linux).
// Darwin and unsupported backends omit this interface.
type ConnAgeEnricher interface {
	EnrichConnAge(conns []ConnStat)
}

type hostMetricsState struct {
	mu      sync.RWMutex
	bound   bool
	metrics HostMetrics
}

var (
	defaultHostMetrics = &hostMetricsState{}
	// ErrBackendNotBound means appinit.MustInit has not installed HostMetrics.
	ErrBackendNotBound = errors.New("hostmetrics backend not bound")
	// ErrHostMetricsUnsupported means OS-specific host metrics (proto counters) are unavailable.
	ErrHostMetricsUnsupported = errors.New("host metrics unsupported on this OS")
)

type unsupportedHostMetrics struct{}

func (unsupportedHostMetrics) SampleProtoRaw(context.Context) (ProtoRaw, error) {
	return ProtoRaw{}, ErrHostMetricsUnsupported
}
func (unsupportedHostMetrics) ProtoNotes() string {
	return "protocol counters unavailable on this OS"
}
func (unsupportedHostMetrics) SupportNotes(base string) string {
	return base + "; limited support on this OS"
}

// UseHostMetrics installs the HostMetrics backend.
// A nil backend installs the unsupported implementation.
func UseHostMetrics(m HostMetrics) {
	defaultHostMetrics.mu.Lock()
	defer defaultHostMetrics.mu.Unlock()
	defaultHostMetrics.bound = true
	if m == nil {
		defaultHostMetrics.metrics = unsupportedHostMetrics{}
		return
	}
	defaultHostMetrics.metrics = m
}

// CheckProtoSupported reports whether protocol counters are available.
// Returns ErrBackendNotBound or ErrHostMetricsUnsupported when not.
func CheckProtoSupported() error {
	m, err := activeHostMetrics()
	if err != nil {
		return err
	}
	if _, ok := m.(unsupportedHostMetrics); ok {
		return ErrHostMetricsUnsupported
	}
	return nil
}

func activeHostMetrics() (HostMetrics, error) {
	defaultHostMetrics.mu.RLock()
	defer defaultHostMetrics.mu.RUnlock()
	if !defaultHostMetrics.bound || defaultHostMetrics.metrics == nil {
		return nil, ErrBackendNotBound
	}
	return defaultHostMetrics.metrics, nil
}
