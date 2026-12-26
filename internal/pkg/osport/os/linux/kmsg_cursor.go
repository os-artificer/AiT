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
	"errors"
	"os"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/os-artificer/AiT/internal/pkg/logsrc"
)

type kmsgCursor struct {
	ctx    context.Context
	f      *os.File
	sc     *bufio.Scanner
	boot   time.Time
	path   string
	follow bool
	err    error
}

func (c *kmsgCursor) Next(rec *logsrc.Record) bool {
	for {
		if c.ctx.Err() != nil {
			c.err = c.ctx.Err()
			return false
		}
		if !c.sc.Scan() {
			c.err = mapKmsgScanErr(c.sc.Err(), c.follow)
			return false
		}

		parsed, ok := logsrc.ParseKmsgLine(c.sc.Text(), c.boot)
		if !ok {
			continue
		}
		*rec = parsed
		return true
	}
}

func (c *kmsgCursor) Err() error { return c.err }

func (c *kmsgCursor) Close() error {
	if c.f == nil {
		return nil
	}
	return c.f.Close()
}

func mapKmsgScanErr(err error, follow bool) error {
	if err == nil {
		return nil
	}
	if !follow && (errors.Is(err, syscall.EAGAIN) || errors.Is(err, syscall.EWOULDBLOCK)) {
		return nil
	}
	return err
}

func bootTime() time.Time {
	data, err := os.ReadFile(procUptime)
	if err != nil {
		return time.Time{}
	}
	fields := strings.Fields(string(data))
	if len(fields) == 0 {
		return time.Time{}
	}
	secs, err := strconv.ParseFloat(fields[0], 64)
	if err != nil {
		return time.Time{}
	}
	return time.Now().Add(-time.Duration(secs * float64(time.Second)))
}
