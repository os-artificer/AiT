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
	"bufio"
	"context"
	"fmt"
	"os"
	"syscall"

	"github.com/os-artificer/AiT/internal/pkg/logsrc"
)

const (
	devKmsg    = "/dev/kmsg"
	procKmsg   = "/proc/kmsg"
	procUptime = "/proc/uptime"
)

// kmsgSource reads the kernel ring buffer.
type kmsgSource struct {
	Path string
}

// Name returns the chain name used in notices and `ailog sources`.
func (s *kmsgSource) Name() string { return logsrc.SourceKmsg }

// SupportsReverse reports false: the kernel ring buffer only reads forward.
func (s *kmsgSource) SupportsReverse() bool { return false }

// Open opens the kernel ring buffer for reading.
func (s *kmsgSource) Open(ctx context.Context, q logsrc.Query) (logsrc.Cursor, error) {
	f, path, err := openKmsg(s.Path, q.Follow)
	if err != nil {
		return nil, err
	}
	return &kmsgCursor{
		ctx:    ctx,
		f:      f,
		sc:     bufio.NewScanner(f),
		boot:   bootTime(),
		path:   path,
		follow: q.Follow,
	}, nil
}

func openKmsg(path string, follow bool) (*os.File, string, error) {
	if path == "" {
		path = devKmsg
	}

	flag := os.O_RDONLY
	if !follow {
		flag |= syscall.O_NONBLOCK
	}

	f, err := os.OpenFile(path, flag, 0)
	if err != nil && os.IsNotExist(err) && path == devKmsg {
		path = procKmsg
		f, err = os.OpenFile(path, flag, 0)
	}
	if err == nil {
		return f, path, nil
	}

	if os.IsPermission(err) {
		return nil, path, fmt.Errorf("%w: %s: %v", logsrc.ErrPermission, path, err)
	}
	return nil, path, err
}
