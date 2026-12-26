//go:build unix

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

package unix

import (
	"github.com/os-artificer/AiT/internal/pkg/keepalive"

	sysunix "golang.org/x/sys/unix"
)

func sampleVolumeImpl(cwd string) (keepalive.Volume, error) {
	if cwd == "" {
		return keepalive.Volume{}, nil
	}
	var st sysunix.Statfs_t
	if err := sysunix.Statfs(cwd, &st); err != nil {
		return keepalive.Volume{}, err
	}
	if st.Blocks == 0 {
		return keepalive.Volume{}, nil
	}
	used := float64(st.Blocks-st.Bavail) / float64(st.Blocks) * 100
	vol := keepalive.Volume{UsedPercent: used}
	attachDeviceIOImpl(cwd, &vol)
	return vol, nil
}
