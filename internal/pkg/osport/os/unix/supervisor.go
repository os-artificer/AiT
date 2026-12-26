//go:build unix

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

package unix

import (
	"context"
	"net"
	"os/exec"
	"time"

	"github.com/os-artificer/AiT/internal/pkg/keepalive"
)

// Supervisor implements keepalive.OSPort on Unix systems.
type Supervisor struct{}

// Acquire takes the single-instance lock for path.
func (Supervisor) Acquire(path string) (keepalive.ReleaseFunc, error) {
	return acquireImpl(path)
}

// ListenAdmin opens the admin unix socket under root.
func (Supervisor) ListenAdmin(root string) (net.Listener, error) {
	return listenAdminImpl(root)
}

// DialAdmin dials the admin unix socket under root.
func (Supervisor) DialAdmin(root string) (net.Conn, error) {
	return dialAdminImpl(root)
}

// ApplyProcAttr sets process-group attributes for unit commands.
func (Supervisor) ApplyProcAttr(cmd *exec.Cmd) { applyProcAttrImpl(cmd) }

// StopProcess sends SIGTERM then SIGKILL to the process group.
func (Supervisor) StopProcess(pid int) { stopProcessImpl(pid) }

// PauseFor stops a process for duration d then continues it.
func (Supervisor) PauseFor(ctx context.Context, pid int, d time.Duration) {
	pauseForImpl(ctx, pid, d)
}

// SampleVolume samples disk usage for cwd and best-effort device IO.
func (Supervisor) SampleVolume(cwd string) (keepalive.Volume, error) {
	return sampleVolumeImpl(cwd)
}

// AttachDeviceIO fills IO percent when the block device is known.
func (Supervisor) AttachDeviceIO(cwd string, vol *keepalive.Volume) {
	attachDeviceIOImpl(cwd, vol)
}
