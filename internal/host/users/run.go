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

package users

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/os-artificer/AiT/internal/pkg/errhint"
	"github.com/os-artificer/AiT/internal/pkg/hostlogin"
	"github.com/os-artificer/AiT/internal/pkg/logsrc"
	"github.com/os-artificer/AiT/internal/pkg/terminal"
	"github.com/os-artificer/AiT/internal/pkg/toolname"

	"github.com/spf13/cobra"
)

// clearFn is hostlogin.Clear; tests may replace it.
var clearFn = hostlogin.Clear

// clearTargetsFn resolves paths for confirm prompts; tests may replace it.
var clearTargetsFn = hostlogin.ClearTargets

func run(cmd *cobra.Command, stdout, stderr io.Writer, f flags) error {
	if f.Clear {
		return runClear(cmd, stdout, stderr, f)
	}
	return runList(cmd.Context(), stdout, stderr, f)
}

func runList(ctx context.Context, stdout, stderr io.Writer, f flags) error {
	q, err := buildQuery(f, time.Now())
	if err != nil {
		return err
	}

	res, err := hostlogin.List(ctx, q)
	if err != nil {
		if errors.Is(err, hostlogin.ErrListUnsupported) {
			return errhint.WithTry(err,
				"Listing users is not supported on this OS.",
				toolname.HostCLI("users --help"),
			)
		}
		if errors.Is(err, hostlogin.ErrAllSourcesFailed) {
			return errhint.WithTry(err,
				"Could not read login sources (permission or missing logs).",
				toolname.HostCLI("users --kind session"),
				"sudo "+toolname.HostCLI("users --kind failed"),
			)
		}
		if errors.Is(err, hostlogin.ErrInvalidKind) {
			return invalidKindErr(f.Kind)
		}
		return err
	}

	for _, n := range res.Notices {
		fmt.Fprintf(stderr, "notice: %s\n", n)
	}

	now := time.Now()
	if f.JSON {
		return hostlogin.WriteRecordsJSON(stdout, now, res.Records)
	}
	_, err = io.WriteString(stdout, hostlogin.FormatTable(res.Records))
	return err
}

func runClear(cmd *cobra.Command, stdout, stderr io.Writer, f flags) error {
	if err := validateClearFlags(cmd, f); err != nil {
		return err
	}

	targets, err := clearTargetsFn(f.Kind)
	if err != nil {
		return wrapClearErr(err)
	}

	if !f.Force {
		if !terminal.IsTerminalFile(os.Stdin) {
			return errhint.WithTryMsg(
				"non-interactive clear requires --force",
				"Pass --force when stdin is not a TTY.",
				toolname.HostCLI("users --clear --kind failed --force"),
				"sudo "+toolname.HostCLI("users --clear --kind login --force"),
			)
		}
		prompt := formatClearConfirm(targets)
		ok, cerr := terminal.DefaultConfirm(os.Stdin, stderr)(prompt)
		if cerr != nil {
			return cerr
		}
		if !ok {
			return nil
		}
	}

	res, err := clearFn(cmd.Context(), f.Kind)
	if err != nil {
		return wrapClearErr(err)
	}
	for _, t := range res.Cleared {
		fmt.Fprintf(stdout, "cleared %s: %s\n", t.Kind, t.Path)
	}
	return nil
}

func validateClearFlags(cmd *cobra.Command, f flags) error {
	if !cmd.Flags().Changed("kind") {
		return errhint.WithTryMsg(
			"clear requires explicit --kind",
			"Pass --kind login, failed, or all (session cannot be cleared).",
			toolname.HostCLI("users --clear --kind failed --force"),
			toolname.HostCLI("users --clear --kind login --force"),
		)
	}
	switch strings.ToLower(strings.TrimSpace(f.Kind)) {
	case hostlogin.KindLogin, hostlogin.KindFailed, hostlogin.KindAll:
		// ok
	case hostlogin.KindSession:
		return errhint.WithTry(
			fmt.Errorf("%w", hostlogin.ErrClearSession),
			"Clearing active sessions is not supported.",
			toolname.HostCLI("users --clear --kind failed --force"),
			toolname.HostCLI("users --kind session"),
		)
	default:
		return invalidKindErr(f.Kind)
	}

	for _, name := range []string{"user", "since", "until", "limit", "json"} {
		if cmd.Flags().Changed(name) {
			return errhint.WithTryMsg(
				"clear does not accept list filters",
				"--clear cannot be combined with --user, --since, --until, --limit, or --json.",
				toolname.HostCLI("users --clear --kind failed --force"),
				toolname.HostCLI("users --kind failed --limit 20"),
			)
		}
	}
	return nil
}

func formatClearConfirm(targets []hostlogin.ClearedTarget) string {
	var b strings.Builder
	b.WriteString("Truncate login history file(s)? [y/N]\n")
	for _, t := range targets {
		fmt.Fprintf(&b, "  %s  %s\n", t.Kind, t.Path)
	}
	return b.String()
}

func wrapClearErr(err error) error {
	switch {
	case errors.Is(err, hostlogin.ErrClearUnsupported):
		return errhint.WithTry(err,
			"Clearing login history is only supported on Linux (classic wtmp/btmp).",
			toolname.HostCLI("users --kind login"),
			toolname.HostCLI("users --kind failed"),
		)
	case errors.Is(err, hostlogin.ErrClearSession):
		return errhint.WithTry(err,
			"Clearing active sessions is not supported.",
			toolname.HostCLI("users --clear --kind failed --force"),
		)
	case errors.Is(err, hostlogin.ErrClearTarget):
		return errhint.WithTry(err,
			"Could not open login history file (missing or permission denied).",
			"sudo "+toolname.HostCLI("users --clear --kind failed --force"),
			"sudo "+toolname.HostCLI("users --clear --kind login --force"),
		)
	case errors.Is(err, hostlogin.ErrInvalidKind):
		return invalidKindErr("")
	default:
		return err
	}
}

func buildQuery(f flags, now time.Time) (hostlogin.Query, error) {
	q := hostlogin.Query{
		Kind:  f.Kind,
		User:  f.User,
		Limit: f.Limit,
	}
	if f.Since != "" {
		t, err := logsrc.ParseTimeExpression(f.Since, now)
		if err != nil {
			return hostlogin.Query{}, errhint.WithTry(err, "Could not parse --since.",
				toolname.HostCLI("users --since 24h"),
				toolname.HostCLI("users --since today"),
			)
		}
		q.Since = &t
	}
	if f.Until != "" {
		t, err := logsrc.ParseTimeExpression(f.Until, now)
		if err != nil {
			return hostlogin.Query{}, errhint.WithTry(err, "Could not parse --until.",
				toolname.HostCLI("users --until now"),
				toolname.HostCLI("users --since 24h --until 1h"),
			)
		}
		q.Until = &t
	}

	nq, err := hostlogin.NormalizeQuery(q)
	if err != nil {
		if errors.Is(err, hostlogin.ErrInvalidKind) {
			return hostlogin.Query{}, invalidKindErr(f.Kind)
		}
		return hostlogin.Query{}, err
	}
	return nq, nil
}

func invalidKindErr(kind string) error {
	return errhint.WithTry(
		fmt.Errorf("%w: %q", hostlogin.ErrInvalidKind, kind),
		"Use --kind all, session, login, or failed.",
		toolname.HostCLI("users --kind session"),
		toolname.HostCLI("users --kind failed --limit 20"),
	)
}
