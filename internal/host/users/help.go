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
	"io"

	pkghelpdoc "github.com/os-artificer/AiT/internal/pkg/helpdoc"
	"github.com/os-artificer/AiT/internal/pkg/toolname"
)

const sectionFlagsUsers = "" +
	"      --kind string         all|session|login|failed (default all; required with --clear)\n" +
	"      --user string         filter by username\n" +
	"      --since string        not older than (login/failed; 15m, 2h, today, RFC3339)\n" +
	"      --until string        not newer than (login/failed)\n" +
	"      --limit int           max rows after merge/sort (default 100, max 5000)\n" +
	"      --json                emit JSON {time,records}\n" +
	"      --clear               truncate classic wtmp/btmp (Linux only; needs --kind)\n" +
	"      --force               skip --clear confirmation (required when non-TTY)\n"

// WriteHelp prints aithost users --help to w.
func WriteHelp(w io.Writer) error {
	body := pkghelpdoc.NewBody(w)
	if err := body.WriteIntro(
		"List current user sessions and login history (who / last / lastb style).",
		"KIND columns: session (active), login (successful), failed (denied).",
		"Reading wtmp/btmp often needs elevation. Passwords are never printed.",
		"--clear truncates classic Linux wtmp/btmp only (not macOS; not wtmpdb).",
		"--clear requires explicit --kind login|failed|all; session cannot be cleared.",
		"Partial list source failures print notices on stderr.",
	); err != nil {
		return err
	}
	if err := body.WriteUsage(toolname.HostCLI("users [flags]")); err != nil {
		return err
	}
	if err := body.WriteSection(pkghelpdoc.SectionFlags, sectionFlagsUsers); err != nil {
		return err
	}
	if err := body.WriteExamples(
		toolname.HostCLI("users"),
		toolname.HostCLI("users --kind session"),
		toolname.HostCLI("users --kind failed --limit 20"),
		toolname.HostCLI("users --user root --since 24h"),
		toolname.HostCLI("users --json"),
		toolname.HostCLI("users --clear --kind failed --force"),
		"sudo "+toolname.HostCLI("users --clear --kind login --force"),
	); err != nil {
		return err
	}
	return body.Finish(Name)
}
