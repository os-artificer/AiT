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
	"context"
	"encoding/json"
	"io"
)

// CollectHostInfo reads static host configuration.
// Missing lookups leave fields empty. Returns ctx.Err when ctx is already cancelled.
func CollectHostInfo(ctx context.Context) (HostInfo, error) {
	if err := ctx.Err(); err != nil {
		return HostInfo{}, err
	}
	info := hostInfoFromIdent(CollectHostIdent())
	fillInfoUptime(ctx, &info)
	fillInfoCPU(ctx, &info)
	fillInfoMemory(ctx, &info)
	info.Disks = collectInfoDisks(ctx)
	info.NICs = collectInfoNICs(ctx)
	info.PrimaryNIC = choosePrimaryNIC(info.NICs, defaultRouteIface(info.NICs))
	sortInfoNICs(&info)
	return info, nil
}

// WriteHostInfoJSON writes the full inventory as indented JSON.
// Returns a JSON encode error.
func WriteHostInfoJSON(w io.Writer, info HostInfo) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(info)
}
