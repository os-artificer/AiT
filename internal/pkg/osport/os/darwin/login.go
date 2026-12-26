//go:build darwin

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

package darwin

import (
	"context"
	"fmt"

	"github.com/os-artificer/AiT/internal/pkg/hostlogin"
)

type loginList struct{}

// Collect gathers session/login/failed records on Darwin via who/last/lastb.
func (loginList) Collect(ctx context.Context, kind string) ([]hostlogin.Record, error) {
	switch kind {
	case hostlogin.KindSession:
		out, err := hostlogin.RunCommand(ctx, "who")
		if err != nil {
			return nil, err
		}
		return hostlogin.ParseWhoLines(out, hostlogin.KindSession), nil
	case hostlogin.KindLogin:
		out, err := hostlogin.RunCommand(ctx, "last", "-n", "5000")
		if err != nil {
			return nil, err
		}
		return hostlogin.ParseLastLines(out, hostlogin.KindLogin), nil
	case hostlogin.KindFailed:
		out, err := hostlogin.RunCommand(ctx, "lastb", "-n", "5000")
		if err != nil {
			return nil, fmt.Errorf("failed logins unavailable on this Mac (no lastb/btmp): %w", err)
		}
		return hostlogin.ParseLastLines(out, hostlogin.KindFailed), nil
	default:
		return nil, fmt.Errorf("unknown kind %q", kind)
	}
}
