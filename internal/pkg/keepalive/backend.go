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

package keepalive

import (
	"context"
	"errors"
	"net"
	"os/exec"
	"sync"
	"time"
)

// ReleaseFunc unlocks a single-instance lock acquired by OSPort.Acquire.
type ReleaseFunc func()

// OSPort provides OS process supervision primitives (lock/ipc/process/disk).
type OSPort interface {
	Acquire(path string) (ReleaseFunc, error)
	ListenAdmin(root string) (net.Listener, error)
	DialAdmin(root string) (net.Conn, error)
	ApplyProcAttr(cmd *exec.Cmd)
	StopProcess(pid int)
	PauseFor(ctx context.Context, pid int, d time.Duration)
	SampleVolume(cwd string) (Volume, error)
	AttachDeviceIO(cwd string, vol *Volume)
}

// Limiter provides OS resource limit attachment (cgroup on Linux).
type Limiter interface {
	OpenLimits(unit Unit) (dir string, caps HardCaps, release func())
	AttachLimits(pid int, unit Unit) HardCaps
	StopJob(pid int) bool
}

type osPortState struct {
	mu    sync.RWMutex
	bound bool
	port  OSPort
}

type limiterState struct {
	mu      sync.RWMutex
	bound   bool
	limiter Limiter
}

var (
	defaultOSPort  = &osPortState{}
	defaultLimiter = &limiterState{}
	// ErrBackendNotBound means appinit.MustInit has not installed keepalive backends.
	ErrBackendNotBound = errors.New("keepalive backend not bound")
	// ErrOSPortUnsupported means supervision is unavailable on this OS.
	ErrOSPortUnsupported = errors.New("keepalive supervisor unsupported on this OS")
	// ErrLimiterUnsupported means resource limits are unavailable on this OS.
	ErrLimiterUnsupported = errors.New("keepalive limiter unsupported on this OS")
)

type unsupportedOSPort struct{}

func (unsupportedOSPort) Acquire(string) (ReleaseFunc, error) {
	return nil, ErrOSPortUnsupported
}
func (unsupportedOSPort) ListenAdmin(string) (net.Listener, error) {
	return nil, ErrOSPortUnsupported
}
func (unsupportedOSPort) DialAdmin(string) (net.Conn, error) {
	return nil, ErrOSPortUnsupported
}
func (unsupportedOSPort) ApplyProcAttr(*exec.Cmd)                      {}
func (unsupportedOSPort) StopProcess(int)                              {}
func (unsupportedOSPort) PauseFor(context.Context, int, time.Duration) {}
func (unsupportedOSPort) SampleVolume(string) (Volume, error) {
	return Volume{}, ErrOSPortUnsupported
}
func (unsupportedOSPort) AttachDeviceIO(string, *Volume) {}

type unsupportedLimiter struct{}

func (unsupportedLimiter) OpenLimits(Unit) (string, HardCaps, func()) {
	return "", HardCaps{}, func() {}
}
func (unsupportedLimiter) AttachLimits(int, Unit) HardCaps { return HardCaps{} }
func (unsupportedLimiter) StopJob(int) bool                { return false }

// UseOSPort installs the OSPort backend.
func UseOSPort(s OSPort) {
	defaultOSPort.mu.Lock()
	defer defaultOSPort.mu.Unlock()
	defaultOSPort.bound = true
	if s == nil {
		defaultOSPort.port = unsupportedOSPort{}
		return
	}
	defaultOSPort.port = s
}

// UseLimiter installs the Limiter backend.
func UseLimiter(l Limiter) {
	defaultLimiter.mu.Lock()
	defer defaultLimiter.mu.Unlock()
	defaultLimiter.bound = true
	if l == nil {
		defaultLimiter.limiter = unsupportedLimiter{}
		return
	}
	defaultLimiter.limiter = l
}

func activeOSPort() (OSPort, error) {
	defaultOSPort.mu.RLock()
	defer defaultOSPort.mu.RUnlock()
	if !defaultOSPort.bound || defaultOSPort.port == nil {
		return nil, ErrBackendNotBound
	}
	return defaultOSPort.port, nil
}

func activeLimiter() (Limiter, error) {
	defaultLimiter.mu.RLock()
	defer defaultLimiter.mu.RUnlock()
	if !defaultLimiter.bound || defaultLimiter.limiter == nil {
		return nil, ErrBackendNotBound
	}
	return defaultLimiter.limiter, nil
}
