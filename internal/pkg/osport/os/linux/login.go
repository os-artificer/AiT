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
	"fmt"

	"github.com/os-artificer/AiT/internal/pkg/hostlogin"
)

type loginList struct{}

// Collect gathers session/login/failed records on Linux (utmp with who/last fallback).
func (loginList) Collect(ctx context.Context, kind string) ([]hostlogin.Record, error) {
	switch kind {
	case hostlogin.KindSession:
		return collectLinuxSession(ctx)
	case hostlogin.KindLogin:
		return collectLinuxLogin(ctx)
	case hostlogin.KindFailed:
		return collectLinuxFailed(ctx)
	default:
		return nil, fmt.Errorf("unknown kind %q", kind)
	}
}

type loginClear struct{}

// ClearTargets resolves classic wtmp/btmp paths for kind on Linux.
func (loginClear) ClearTargets(kind string) ([]hostlogin.ClearedTarget, error) {
	return hostlogin.ClearTargetsForKind(kind, hostlogin.LinuxWtmpPath, hostlogin.LinuxBtmpPath)
}

func collectLinuxSession(ctx context.Context) ([]hostlogin.Record, error) {
	if recs, err := hostlogin.ParseUtmpFile(hostlogin.LinuxUtmpPath, hostlogin.KindSession, false); err == nil {
		return recs, nil
	}
	out, err := hostlogin.RunCommand(ctx, "who")
	if err != nil {
		return nil, err
	}
	return hostlogin.ParseWhoLines(out, hostlogin.KindSession), nil
}

func collectLinuxLogin(ctx context.Context) ([]hostlogin.Record, error) {
	if recs, err := hostlogin.ParseUtmpFile(hostlogin.LinuxWtmpPath, hostlogin.KindLogin, false); err == nil {
		return recs, nil
	}
	out, err := hostlogin.RunCommand(ctx, "last", "-F", "-n", "5000")
	if err != nil {
		out, err = hostlogin.RunCommand(ctx, "last", "-n", "5000")
		if err != nil {
			return nil, err
		}
	}
	return hostlogin.ParseLastLines(out, hostlogin.KindLogin), nil
}

func collectLinuxFailed(ctx context.Context) ([]hostlogin.Record, error) {
	if recs, err := hostlogin.ParseUtmpFile(hostlogin.LinuxBtmpPath, hostlogin.KindFailed, false); err == nil {
		return recs, nil
	}
	out, err := hostlogin.RunCommand(ctx, "lastb", "-F", "-n", "5000")
	if err != nil {
		out, err = hostlogin.RunCommand(ctx, "lastb", "-n", "5000")
		if err != nil {
			return nil, fmt.Errorf("btmp/lastb unavailable (try sudo): %w", err)
		}
	}
	return hostlogin.ParseLastLines(out, hostlogin.KindFailed), nil
}
