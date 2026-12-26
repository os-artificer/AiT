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
	"net"
	"os"

	"github.com/os-artificer/AiT/internal/pkg/keepalive"
)

func listenAdminImpl(root string) (net.Listener, error) {
	_, sock, _ := keepalive.Layout(root)
	removeStaleSocket(sock)
	ln, err := net.Listen("unix", sock)
	if err != nil {
		return nil, err
	}
	if err := os.Chmod(sock, 0o600); err != nil {
		ln.Close()
		return nil, err
	}
	return ln, nil
}

func dialAdminImpl(root string) (net.Conn, error) {
	_, sock, _ := keepalive.Layout(root)
	return net.Dial("unix", sock)
}
