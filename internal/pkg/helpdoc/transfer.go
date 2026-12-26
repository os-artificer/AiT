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

package helpdoc

import (
	"fmt"
	"io"

	"github.com/os-artificer/AiT/internal/pkg/toolname"
)

const transferIntro = "Download or upload a single file via SFTP (OpenSSH-compatible flags)."
const transferIntroPut = "Upload a single file to a remote host via SFTP (OpenSSH-compatible flags)."
const transferNote = "Configuration is resolved via ssh -G; requires the OpenSSH client (ssh) on PATH."

const transferPaths = `  user@host:/remote/file              (get: local defaults to ./basename; put: local defaults to ./basename)
  user@host:/remote/file  local/path  (two arguments)
  destination  remote/path  local/path (three arguments)
  with --session: get remote [/local]; put local [/remote] on the saved session host
`

func transferFlagOrderBlock() string {
	return fmt.Sprintf(`  Flags and paths may appear in any order (same rules as %s login).
  Glued forms are supported: -p22, -i~/.ssh/id_ed25519
`, toolname.CLI(""))
}

const transferAITFlags = `  --session NAME   use a saved session (remote path may omit user@host)
  --password P     SSH password (cached locally when using --session)
  --host H         legacy: remote host (do not combine with user@host in paths)
  --user U         legacy: same as -l
  --port N         legacy: same as -p
  --identity P     legacy: same as -i
`

// WriteTransferHelp prints get or put help; cmdName must be "get" or "put".
func WriteTransferHelp(w io.Writer, cmdName string) error {
	intro := transferIntro
	if cmdName == "put" {
		intro = transferIntroPut
	}
	b := NewBody(w)
	if err := b.WriteIntro(intro, transferNote); err != nil {
		return err
	}
	if err := b.WriteUsage(fmt.Sprintf("%s %s [flags] <paths...>", toolname.CLI(""), cmdName)); err != nil {
		return err
	}
	if err := b.WriteSection(SectionPaths, transferPaths); err != nil {
		return err
	}
	if err := b.WriteSection(SectionFlagOrder, transferFlagOrderBlock()); err != nil {
		return err
	}
	if err := b.WriteSection(SectionOpenSSHFlagsTitle, OpenSSHFlagsBlock()); err != nil {
		return err
	}
	if err := b.WriteSection(SectionAITFlags, transferAITFlags); err != nil {
		return err
	}
	notSupTitle := fmt.Sprintf("Not supported by %s %s (use the system ssh client instead)", toolname.CLI(""), cmdName)
	if err := b.WriteSection(notSupTitle, SectionOpenSSHNotSupported); err != nil {
		return err
	}
	examples := transferExamples(cmdName)
	if err := b.WriteExamples(examples...); err != nil {
		return err
	}
	return b.Finish(cmdName)
}

func transferExamples(cmdName string) []string {
	if cmdName == "put" {
		return []string{
			toolname.CLI("put user@host:/opt/app"),
			toolname.CLI("put -p22 -i~/.ssh/id ./bin/app user@host:/usr/local/bin/app"),
			toolname.CLI("put deploy@10.0.0.5 ./local.bin /opt/app/bin"),
			toolname.CLI("put ./patch.tar /tmp/patch.tar --session prod"),
		}
	}
	return []string{
		toolname.CLI("get user@deploy:/var/log/app.log"),
		toolname.CLI("get -p22 -i~/.ssh/id ./app.log user@deploy:/var/log/app.log"),
		toolname.CLI("get deploy@10.0.0.5 /var/log/app.log ./app.log"),
		toolname.CLI("get ./app.log /var/log/app.log --session prod"),
	}
}
