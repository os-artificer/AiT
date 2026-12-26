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

package info

import (
	"io"

	pkghelpdoc "github.com/os-artificer/AiT/internal/pkg/helpdoc"
	"github.com/os-artificer/AiT/internal/pkg/toolname"
)

const infoFlags = "" +
	"      --json               emit JSON inventory\n" +
	"      --all                list CPU, memory, disks, and NICs\n" +
	"      --cpu                append CPU details\n" +
	"      --mem                append memory capacity\n" +
	"      --disk               append the disk table\n" +
	"      --net                append the NIC table\n" +
	"\n" +
	"      --json ignores section flags\n"

// WriteHelp prints aithost info --help to w.
func WriteHelp(w io.Writer) error {
	body := pkghelpdoc.NewBody(w)
	if err := body.WriteIntro(
		"Show static host configuration: identity, OS, CPU, memory capacity, disks, and NICs.",
		"Live rates stay on cpu, mem, disk, net, snapshot, and top.",
	); err != nil {
		return err
	}
	if err := body.WriteUsage(toolname.HostCLI("info [flags]")); err != nil {
		return err
	}
	if err := body.WriteSection(pkghelpdoc.SectionFlags, infoFlags); err != nil {
		return err
	}
	if err := body.WriteExamples(
		toolname.HostCLI("info"),
		toolname.HostCLI("info --all"),
		toolname.HostCLI("info --json"),
		toolname.HostCLI("info --cpu"),
		toolname.HostCLI("info --cpu --disk"),
	); err != nil {
		return err
	}
	return body.Finish(Name)
}
