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

package hoststats

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

type infoField struct {
	label string
	value string
}

type infoCard struct {
	hostLeft []string
	sysLeft  []string
	resRight []string
	resStack []string
}

func layoutHostInfo(info HostInfo, view InfoView) string {
	card := buildInfoCard(info)
	if infoUseTwoCol(card, view) {
		return zipInfoCard(card)
	}
	return stackInfoCard(card, view)
}

func buildInfoCard(info HostInfo) infoCard {
	hostFields := infoHostFields(info)
	sysFields := infoSystemFields(info)
	resFields := infoResourceFields(info)
	leftW := infoLabelWidth(append(append([]infoField{}, hostFields...), sysFields...))
	rightW := infoLabelWidth(resFields)

	card := infoCard{
		hostLeft: append([]string{infoTitleHost}, renderInfoFields(hostFields, leftW, true)...),
		resRight: append([]string{infoTitleRes}, renderInfoFields(resFields, rightW, true)...),
		resStack: append([]string{infoTitleRes}, renderInfoFields(resFields, rightW, true)...),
	}
	if len(sysFields) > 0 {
		card.sysLeft = append([]string{infoTitleSystem}, renderInfoFields(sysFields, leftW, true)...)
	}
	return card
}

func infoUseTwoCol(card infoCard, view InfoView) bool {
	if !view.TTY || view.Width < 1 {
		return false
	}
	leftW := infoLeftWidth(append(append([]string{}, card.hostLeft...), card.sysLeft...))
	rightW := infoLeftWidth(card.resRight)
	return leftW+utf8.RuneCountInString(infoColumnGutter)+rightW <= view.Width
}

func zipInfoCard(card infoCard) string {
	leftW := infoLeftWidth(append(append([]string{}, card.hostLeft...), card.sysLeft...))
	var lines []string
	n := len(card.hostLeft)
	if len(card.resRight) > n {
		n = len(card.resRight)
	}
	for i := 0; i < n; i++ {
		left, right := "", ""
		if i < len(card.hostLeft) {
			left = card.hostLeft[i]
		}
		if i < len(card.resRight) {
			right = card.resRight[i]
		}
		lines = append(lines, joinInfoRow(left, right, leftW))
	}
	lines = append(lines, card.sysLeft...)
	return strings.Join(lines, "\n")
}

func joinInfoRow(left, right string, leftW int) string {
	if right == "" {
		return left
	}
	return padInfo(left, leftW) + infoColumnGutter + right
}

func stackInfoCard(card infoCard, view InfoView) string {
	lines := append(append(append([]string{}, card.hostLeft...), card.sysLeft...), card.resStack...)
	if view.TTY && view.Width > 0 {
		lines = wrapInfoLines(lines, view.Width)
	}
	return strings.Join(lines, "\n")
}

func infoHostFields(info HostInfo) []infoField {
	return omitEmptyInfoFields([]infoField{
		{infoLabelHostname, info.Hostname},
		{infoLabelUser, info.User},
		{infoLabelUptime, formatInfoUptime(info.UptimeSeconds)},
	})
}

func infoSystemFields(info HostInfo) []infoField {
	return omitEmptyInfoFields([]infoField{
		{infoLabelOS, formatInfoOS(info)},
		{infoLabelArch, info.Arch},
		{infoLabelKernel, info.Kernel},
		{infoLabelCPU, formatInfoCPU(info)},
	})
}

func infoResourceFields(info HostInfo) []infoField {
	disk := primaryInfoDisk(info)
	nic, up, total := primaryInfoNIC(info)
	return omitEmptyInfoFields([]infoField{
		{infoLabelMemory, formatInfoBytes(info.MemTotal)},
		{infoLabelSwap, formatInfoBytes(info.SwapTotal)},
		{infoLabelDisk, formatInfoDisk(disk)},
		{infoLabelNet, formatInfoNet(nic, up, total)},
	})
}

func omitEmptyInfoFields(in []infoField) []infoField {
	var out []infoField
	for _, f := range in {
		if strings.TrimSpace(f.value) != "" {
			out = append(out, f)
		}
	}
	return out
}

func formatInfoOS(info HostInfo) string {
	name := strings.TrimSpace(info.Platform)
	if name == "" {
		name = info.OS
	}
	ver := strings.TrimSpace(info.PlatformVersion)
	return strings.TrimSpace(name + " " + ver)
}

func formatInfoCPU(info HostInfo) string {
	model := strings.TrimSpace(info.CPUModel)
	switch {
	case model != "" && info.CPUCores > 0:
		return fmt.Sprintf("%s, %d%s", model, info.CPUCores, infoCoresSuffix)
	case info.CPUCores > 0:
		return fmt.Sprintf("%d%s", info.CPUCores, infoCoresSuffix)
	default:
		return model
	}
}

func formatInfoBytes(n uint64) string {
	if n == 0 {
		return ""
	}
	return FormatBytes(n)
}

func formatInfoDisk(d InfoDisk) string {
	if d.Mount == "" {
		return ""
	}
	parts := []string{d.Mount}
	if d.FS != "" {
		parts = append(parts, d.FS)
	}
	if d.Size > 0 {
		parts = append(parts, FormatBytes(d.Size))
	}
	return strings.Join(parts, " ")
}

func formatInfoNet(n InfoNIC, up, total int) string {
	if n.Name == "" && total == 0 {
		return ""
	}
	var parts []string
	if n.Name != "" {
		parts = append(parts, n.Name)
	}
	if addr := primaryNICAddr(n); addr != "" {
		parts = append(parts, addr)
	}
	if total > 0 {
		parts = append(parts, fmt.Sprintf(infoNetCountFmt, up, total))
	}
	return strings.Join(parts, " ")
}

func formatInfoUptime(sec uint64) string {
	if sec == 0 {
		return ""
	}
	days := sec / 86400
	hours := (sec % 86400) / 3600
	mins := (sec % 3600) / 60
	switch {
	case days > 0:
		return fmt.Sprintf("%dd %dh", days, hours)
	case hours > 0:
		return fmt.Sprintf("%dh %dm", hours, mins)
	case mins > 0:
		return fmt.Sprintf("%dm", mins)
	default:
		return fmt.Sprintf("%ds", sec)
	}
}

func primaryInfoDisk(info HostInfo) InfoDisk {
	want := defaultMount()
	for _, d := range info.Disks {
		if sameMount(d.Mount, want) {
			return d
		}
	}
	if len(info.Disks) > 0 {
		return info.Disks[0]
	}
	return InfoDisk{}
}

func sameMount(a, b string) bool {
	return a == b || strings.EqualFold(strings.TrimRight(a, `/\`), strings.TrimRight(b, `/\`))
}

func primaryInfoNIC(info HostInfo) (InfoNIC, int, int) {
	up := 0
	for _, n := range info.NICs {
		if n.Up {
			up++
		}
	}
	for _, n := range info.NICs {
		if n.Name == info.PrimaryNIC {
			return n, up, len(info.NICs)
		}
	}
	return InfoNIC{}, up, len(info.NICs)
}

func primaryNICAddr(n InfoNIC) string {
	var fallback string
	for _, a := range n.Addrs {
		if fallback == "" {
			fallback = a
		}
		if usableNICAddr(a) {
			return a
		}
	}
	return fallback
}

func usableNICAddr(a string) bool {
	return !strings.HasPrefix(a, "127.") && a != "::1" && !strings.HasPrefix(a, "fe80:")
}

func infoLabelWidth(fields []infoField) int {
	width := 0
	for _, f := range fields {
		if n := utf8.RuneCountInString(f.label); n > width {
			width = n
		}
	}
	return width
}

func renderInfoFields(fields []infoField, labelW int, indent bool) []string {
	out := make([]string, 0, len(fields))
	for _, f := range fields {
		line := padInfo(f.label, labelW) + infoLabelGap + f.value
		if indent {
			line = infoIndent + line
		}
		out = append(out, line)
	}
	return out
}

func infoLeftWidth(lines []string) int {
	w := 0
	for _, line := range lines {
		if n := utf8.RuneCountInString(line); n > w {
			w = n
		}
	}
	return w
}

func wrapInfoLines(lines []string, width int) []string {
	var out []string
	for _, line := range lines {
		out = append(out, wrapInfoLine(line, width)...)
	}
	return out
}

func wrapInfoLine(line string, width int) []string {
	if utf8.RuneCountInString(line) <= width {
		return []string{line}
	}
	prefix, value := splitInfoValue(line)
	if value == "" {
		return wrapBareInfoLine(line, width)
	}
	budget := width - utf8.RuneCountInString(prefix)
	if budget < 1 {
		return wrapBareInfoLine(line, width)
	}
	return hangInfoChunks(prefix, wrapInfoValue(value, budget))
}

func wrapBareInfoLine(line string, width int) []string {
	if width < 1 {
		return []string{line}
	}
	return splitRunes(line, width)
}

func hangInfoChunks(prefix string, chunks []string) []string {
	out := make([]string, 0, len(chunks))
	hang := strings.Repeat(" ", utf8.RuneCountInString(prefix))
	for i, chunk := range chunks {
		if i == 0 {
			out = append(out, prefix+chunk)
			continue
		}
		out = append(out, hang+chunk)
	}
	return out
}

func splitInfoValue(line string) (prefix, value string) {
	if !strings.HasPrefix(line, infoIndent) {
		return "", ""
	}
	rest := strings.TrimPrefix(line, infoIndent)
	label, val, ok := strings.Cut(rest, infoLabelGap)
	if !ok {
		return "", ""
	}
	return infoIndent + label + infoLabelGap, val
}

func wrapInfoValue(value string, width int) []string {
	words := strings.Fields(value)
	if len(words) == 0 {
		return nil
	}
	var lines []string
	var cur string
	for _, word := range words {
		lines, cur = appendInfoWord(lines, cur, word, width)
	}
	if cur != "" {
		lines = append(lines, cur)
	}
	return lines
}

func appendInfoWord(lines []string, cur, word string, width int) ([]string, string) {
	if utf8.RuneCountInString(word) > width {
		if cur != "" {
			lines = append(lines, cur)
		}
		return append(lines, splitRunes(word, width)...), ""
	}
	if cur == "" {
		return lines, word
	}
	if utf8.RuneCountInString(cur)+1+utf8.RuneCountInString(word) > width {
		return append(lines, cur), word
	}
	return lines, cur + " " + word
}

func splitRunes(s string, width int) []string {
	if width < 1 {
		return []string{s}
	}
	var out []string
	var b strings.Builder
	n := 0
	for _, r := range s {
		if n == width {
			out = append(out, b.String())
			b.Reset()
			n = 0
		}
		b.WriteRune(r)
		n++
	}
	if b.Len() > 0 {
		out = append(out, b.String())
	}
	return out
}

func padInfo(s string, width int) string {
	n := utf8.RuneCountInString(s)
	if n >= width {
		return s
	}
	return s + strings.Repeat(" ", width-n)
}

func formatInfoSections(info HostInfo, view InfoView) string {
	var parts []string
	if infoWantCPU(view) {
		if s := formatInfoCPUSection(info, view); s != "" {
			parts = append(parts, s)
		}
	}
	if infoWantMem(view) {
		if s := formatInfoMemSection(info, view); s != "" {
			parts = append(parts, s)
		}
	}
	if infoWantDisk(view) {
		if s := formatInfoDiskTable(info.Disks, view); s != "" {
			parts = append(parts, s)
		}
	}
	if infoWantNet(view) {
		if s := formatInfoNICTable(info.NICs, view); s != "" {
			parts = append(parts, s)
		}
	}
	return strings.Join(parts, "\n\n")
}

func infoWantCPU(view InfoView) bool {
	return view.All || view.CPU
}

func infoWantMem(view InfoView) bool {
	return view.All || view.Mem
}

func infoWantDisk(view InfoView) bool {
	return view.All || view.Disk
}

func infoWantNet(view InfoView) bool {
	return view.All || view.Net
}

func formatInfoCPUSection(info HostInfo, view InfoView) string {
	return formatInfoFieldSection(infoLabelCPU, []infoField{
		{infoLabelModel, strings.TrimSpace(info.CPUModel)},
		{infoLabelVendor, strings.TrimSpace(info.CPUVendor)},
		{infoLabelCores, formatInfoCores(info.CPUCores, info.CPUPhysicalCores)},
		{infoLabelMHz, formatInfoMHz(info.CPUMHz)},
		{infoLabelCache, formatInfoBytes(info.CPUCacheBytes)},
	}, view)
}

func formatInfoMemSection(info HostInfo, view InfoView) string {
	return formatInfoFieldSection(infoLabelMemory, []infoField{
		{infoLabelRAM, formatInfoBytes(info.MemTotal)},
		{infoLabelSwap, formatInfoBytes(info.SwapTotal)},
	}, view)
}

func formatInfoFieldSection(title string, fields []infoField, view InfoView) string {
	fields = omitEmptyInfoFields(fields)
	if len(fields) == 0 {
		return ""
	}
	lines := append([]string{title}, renderInfoFields(fields, infoLabelWidth(fields), true)...)
	if view.TTY && view.Width > 0 {
		lines = wrapInfoLines(lines, view.Width)
	}
	return strings.Join(lines, "\n")
}

func formatInfoCores(logical, physical int) string {
	switch {
	case logical > 0 && physical > 0:
		return fmt.Sprintf("%d%s%s%d%s", logical, infoCoresLogical, infoCoresJoin, physical, infoCoresPhysical)
	case logical > 0:
		return fmt.Sprintf("%d%s", logical, infoCoresLogical)
	case physical > 0:
		return fmt.Sprintf("%d%s", physical, infoCoresPhysical)
	default:
		return ""
	}
}

func formatInfoMHz(mhz float64) string {
	if mhz <= 0 {
		return ""
	}
	if mhz == float64(int64(mhz)) {
		return fmt.Sprintf("%d", int64(mhz))
	}
	return fmt.Sprintf("%.1f", mhz)
}

func formatInfoDiskTable(disks []InfoDisk, view InfoView) string {
	if len(disks) == 0 {
		return ""
	}
	rows := make([][3]string, len(disks))
	for i, d := range disks {
		rows[i] = [3]string{d.Mount, d.FS, formatInfoBytes(d.Size)}
	}
	header := [3]string{infoHeaderMount, infoHeaderFS, infoHeaderSize}
	return infoTitleDisks + "\n" + formatInfoTable(header, rows, view)
}

func formatInfoNICTable(nics []InfoNIC, view InfoView) string {
	if len(nics) == 0 {
		return ""
	}
	rows := make([][3]string, len(nics))
	for i, n := range nics {
		rows[i] = [3]string{n.Name, infoNICState(n), strings.Join(n.Addrs, ",")}
	}
	header := [3]string{infoHeaderIface, infoHeaderState, infoHeaderAddr}
	return infoTitleNet + "\n" + formatInfoTable(header, rows, view)
}

func infoNICState(n InfoNIC) string {
	if n.Up {
		return infoStateUp
	}
	return infoStateDown
}

func formatInfoTable(header [3]string, rows [][3]string, view InfoView) string {
	widths := infoTableWidths(header, rows)
	tableWidth := utf8.RuneCountInString(infoIndent) + widths[0] + 2 + widths[1] + 2 + widths[2]
	if !view.TTY || view.Width < 1 || tableWidth <= view.Width {
		return renderInfoTable(header, rows, widths)
	}
	return renderInfoRecords(rows, view)
}

func infoTableWidths(header [3]string, rows [][3]string) [3]int {
	widths := [3]int{
		utf8.RuneCountInString(header[0]),
		utf8.RuneCountInString(header[1]),
		utf8.RuneCountInString(header[2]),
	}
	for _, row := range rows {
		for i := 0; i < 3; i++ {
			if n := utf8.RuneCountInString(row[i]); n > widths[i] {
				widths[i] = n
			}
		}
	}
	return widths
}

func renderInfoTable(header [3]string, rows [][3]string, widths [3]int) string {
	var b strings.Builder
	writeInfoTableRow(&b, header, widths)
	for _, row := range rows {
		b.WriteByte('\n')
		writeInfoTableRow(&b, row, widths)
	}
	return b.String()
}

func renderInfoRecords(rows [][3]string, view InfoView) string {
	var lines []string
	for _, row := range rows {
		lines = append(lines, formatInfoRecord(row, view)...)
	}
	return strings.Join(lines, "\n")
}

func formatInfoRecord(row [3]string, view InfoView) []string {
	prefix := infoIndent + strings.TrimSpace(row[0]+" "+row[1]) + " "
	line := prefix + row[2]
	if !view.TTY || view.Width < 1 || utf8.RuneCountInString(line) <= view.Width {
		return []string{strings.TrimRight(line, " ")}
	}
	budget := view.Width - utf8.RuneCountInString(prefix)
	if budget < 1 {
		return wrapBareInfoLine(line, view.Width)
	}
	return hangInfoChunks(prefix, wrapInfoValue(row[2], budget))
}

func writeInfoTableRow(b *strings.Builder, cols [3]string, widths [3]int) {
	b.WriteString(infoIndent)
	b.WriteString(padInfo(cols[0], widths[0]))
	b.WriteString(infoLabelGap)
	b.WriteString(padInfo(cols[1], widths[1]))
	b.WriteString(infoLabelGap)
	b.WriteString(cols[2])
}
