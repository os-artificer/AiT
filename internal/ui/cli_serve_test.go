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

package aiui

import (
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"syscall"
	"testing"
	"time"
)

const serveHelperEnv = "AITUI_SERVE_HELPER"

func TestHelperServeProcess(t *testing.T) {
	if os.Getenv(serveHelperEnv) != "1" {
		return
	}
	if err := ExecuteWriters(helperServeArgs(os.Getenv("AITUI_SERVE_ADDR")), os.Stdout, os.Stderr); err != nil {
		os.Exit(1)
	}
	os.Exit(0)
}

func TestCLI_ServeSIGTERM(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("SIGTERM is not used for Windows process shutdown")
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	_ = ln.Close()

	cmd := exec.Command(os.Args[0], "-test.run=TestHelperServeProcess")
	cmd.Env = append(os.Environ(), serveHelperEnv+"=1", "AITUI_SERVE_ADDR="+addr)
	if dir := helperStaticDirEnv(); dir != "" {
		cmd.Env = append(cmd.Env, "AITUI_STATIC_DIR="+dir)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cmd.Process.Kill() }()

	if err := waitHealth(addr); err != nil {
		t.Fatal(err)
	}
	if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("wait=%v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("serve did not exit after SIGTERM")
	}
}

func waitHealth(addr string) error {
	deadline := time.Now().Add(3 * time.Second)
	url := "http://" + addr + "/healthz"
	for time.Now().Before(deadline) {
		resp, err := http.Get(url)
		if err == nil {
			_ = resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return nil
			}
		}
		time.Sleep(20 * time.Millisecond)
	}
	return fmt.Errorf("health check failed for %s", addr)
}
