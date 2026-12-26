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

// FormatHostInfo renders info for a terminal width.
// view.TTY false, or a grid wider than view.Width, stacks the columns.
// TTY widths wrap long stacked values. All or a section flag appends that section below the card.
func FormatHostInfo(info HostInfo, view InfoView) string {
	body := layoutHostInfo(info, view)
	extra := formatInfoSections(info, view)
	if extra == "" {
		return body
	}
	if body == "" {
		return extra
	}
	return body + "\n\n" + extra
}
