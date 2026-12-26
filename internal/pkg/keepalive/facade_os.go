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
	"net"
	"os/exec"
	"time"
)

// Acquire takes the single-instance lock for path.
func Acquire(path string) (ReleaseFunc, error) {
	s, err := activeOSPort()
	if err != nil {
		return nil, err
	}
	return s.Acquire(path)
}

func listenAdmin(root string) (net.Listener, error) {
	s, err := activeOSPort()
	if err != nil {
		return nil, err
	}
	return s.ListenAdmin(root)
}

func dialAdmin(root string) (net.Conn, error) {
	s, err := activeOSPort()
	if err != nil {
		return nil, err
	}
	return s.DialAdmin(root)
}

func applyProcAttr(cmd *exec.Cmd) {
	s, err := activeOSPort()
	if err != nil {
		return
	}
	s.ApplyProcAttr(cmd)
}

func stopProcess(pid int) {
	s, err := activeOSPort()
	if err != nil {
		return
	}
	s.StopProcess(pid)
}

func pauseFor(ctx context.Context, pid int, d time.Duration) {
	s, err := activeOSPort()
	if err != nil {
		return
	}
	s.PauseFor(ctx, pid, d)
}

func sampleVolume(cwd string) (Volume, error) {
	s, err := activeOSPort()
	if err != nil {
		return Volume{}, err
	}
	return s.SampleVolume(cwd)
}

func attachDeviceIO(cwd string, vol *Volume) {
	s, err := activeOSPort()
	if err != nil {
		return
	}
	s.AttachDeviceIO(cwd, vol)
}

func openLimits(unit Unit) (string, HardCaps, func()) {
	l, err := activeLimiter()
	if err != nil {
		return "", HardCaps{}, func() {}
	}
	return l.OpenLimits(unit)
}

func attachLimits(pid int, unit Unit) HardCaps {
	l, err := activeLimiter()
	if err != nil {
		return HardCaps{}
	}
	return l.AttachLimits(pid, unit)
}

func stopJob(pid int) bool {
	l, err := activeLimiter()
	if err != nil {
		return false
	}
	return l.StopJob(pid)
}
