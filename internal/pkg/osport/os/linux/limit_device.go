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

import "golang.org/x/sys/unix"

func blockDevice(cwd string) (major, minor uint32, err error) {
	var st unix.Stat_t
	if err = unix.Stat(cwd, &st); err != nil {
		return 0, 0, err
	}
	return uint32(unix.Major(st.Dev)), uint32(unix.Minor(st.Dev)), nil
}
