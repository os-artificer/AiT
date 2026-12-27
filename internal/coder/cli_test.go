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

package aicoder

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/os-artificer/AiT/internal/pkg/aitplugin"
	"github.com/os-artificer/AiT/internal/pkg/toolname"

	"github.com/creack/pty"
)

func TestMain(m *testing.M) {
	ptty, tty, err := pty.Open()
	if err != nil {
		os.Exit(1)
	}
	os.Stdin = tty
	code := m.Run()
	_ = tty.Close()
	_ = ptty.Close()
	os.Exit(code)
}

func withPipeStdin(t *testing.T, text string) {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte(text)); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	old := os.Stdin
	os.Stdin = r
	t.Cleanup(func() {
		os.Stdin = old
		_ = r.Close()
	})
}

// TestCLI_HelpExamplesFooter covers CD1 for root and nested help.
func TestCLI_HelpExamplesFooter(t *testing.T) {
	for _, args := range [][]string{
		{"--help"},
		{"base2", "--help"},
		{"base2", "encode", "--help"},
		{"base2", "decode", "--help"},
		{"bin", "--help"},
		{"bin", "encode", "--help"},
		{"bin", "decode", "--help"},
		{"base8", "--help"},
		{"base8", "encode", "--help"},
		{"base8", "decode", "--help"},
		{"oct", "--help"},
		{"oct", "encode", "--help"},
		{"oct", "decode", "--help"},
		{"hex", "--help"},
		{"hex", "encode", "--help"},
		{"hex", "decode", "--help"},
		{"base16", "--help"},
		{"base16", "encode", "--help"},
		{"base16", "decode", "--help"},
		{"base32", "--help"},
		{"base32", "encode", "--help"},
		{"base32", "decode", "--help"},
		{"base64", "--help"},
		{"base64", "encode", "--help"},
		{"base64", "decode", "--help"},
		{"base64url", "--help"},
		{"base64url", "encode", "--help"},
		{"base64url", "decode", "--help"},
		{"url", "--help"},
		{"url", "encode", "--help"},
		{"url", "decode", "--help"},
		{"json", "--help"},
		{"json", "format", "--help"},
		{"yaml", "--help"},
		{"yaml", "format", "--help"},
		{"version", "--help"},
	} {
		var out, errBuf bytes.Buffer
		if err := ExecuteWriters(args, &out, &errBuf); err != nil {
			t.Fatalf("args=%v err=%v", args, err)
		}
		text := out.String()
		if !strings.Contains(text, "Usage:") || !strings.Contains(text, "Examples:") {
			t.Fatalf("args=%v help=%s", args, text)
		}
		if !strings.Contains(text, "-h, --help") {
			t.Fatalf("args=%v missing footer: %s", args, text)
		}
		if strings.Contains(text, "aitssh") {
			t.Fatalf("args=%v used aissh prefix: %s", args, text)
		}
	}

	var jsonHelp, errBuf bytes.Buffer
	if err := ExecuteWriters([]string{"json", "--help"}, &jsonHelp, &errBuf); err != nil {
		t.Fatal(err)
	}
	text := jsonHelp.String()
	for _, want := range []string{
		`json format '{"b":1,"a":2}'`,
		`echo '{"a":1}' | `,
		"json format < data.json",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("json help missing %q: %s", want, text)
		}
	}

	var jsonFormatHelp bytes.Buffer
	if err := ExecuteWriters([]string{"json", "format", "--help"}, &jsonFormatHelp, &errBuf); err != nil {
		t.Fatal(err)
	}
	formatText := jsonFormatHelp.String()
	for _, want := range []string{
		`json format '{"b":1,"a":2}'`,
		`echo '{"a":1}' | `,
		"json format < data.json",
	} {
		if !strings.Contains(formatText, want) {
			t.Fatalf("json format help missing %q: %s", want, formatText)
		}
	}

	helpCases := []struct {
		args []string
		want []string
	}{
		{[]string{"--help"}, []string{
			"base2 encode hello",
			"base2 decode '01101000 01100101 01101100 01101100 01101111'",
			"bin encode hello",
			"base8 encode hello",
			"base8 decode '150 145 154 154 157'",
			"oct encode hello",
			"hex encode hello",
			"hex decode 68656c6c6f",
			"base16 encode hello",
			"base16 decode 68656c6c6f",
			"base32 encode hello",
			"base32 decode NBSWY3DP",
			"echo hello | ",
			"base64 encode < notes.txt",
			"base64 decode aGVsbG8=",
			"echo aGVsbG8= | ",
			"base64 decode < encoded.txt",
			"base64url encode 'https://example.com/?q=hello world'",
			"base64url decode aHR0cHM6Ly9leGFtcGxlLmNvbS8_cT1oZWxsbyB3b3JsZA==",
			"url encode 'hello?'",
			"url decode 'hello%3F'",
			`echo '{"a":1}' | `,
			"json format < data.json",
			"echo 'a: 1' | ",
			"yaml format < data.yaml",
			"from a pipe or redirect",
		}},
		{[]string{"yaml", "--help"}, []string{
			`yaml format "a: 1"`,
			"echo 'a: 1' | ",
			"yaml format < data.yaml",
		}},
		{[]string{"yaml", "format", "--help"}, []string{
			"yaml format 'a: 1'",
			"echo 'a: 1' | ",
			"yaml format < data.yaml",
		}},
		{[]string{"base2", "--help"}, []string{
			"base2 encode hello",
			"echo hello | ",
			"echo '01101000 01100101 01101100 01101100 01101111' | ",
			"base2 encode < notes.txt",
			"base2 decode < encoded.txt",
			"from a pipe or redirect",
		}},
		{[]string{"base2", "encode", "--help"}, []string{
			"base2 encode hello",
			"echo hello | ",
			"base2 encode < notes.txt",
		}},
		{[]string{"base2", "decode", "--help"}, []string{
			"base2 decode '01101000 01100101 01101100 01101100 01101111'",
			"echo '01101000 01100101 01101100 01101100 01101111' | ",
			"base2 decode < encoded.txt",
		}},
		{[]string{"bin", "--help"}, []string{
			"bin encode hello",
			"echo hello | ",
			"echo '01101000 01100101 01101100 01101100 01101111' | ",
			"bin encode < notes.txt",
			"bin decode < encoded.txt",
			"from a pipe or redirect",
		}},
		{[]string{"bin", "encode", "--help"}, []string{
			"bin encode hello",
			"echo hello | ",
			"bin encode < notes.txt",
		}},
		{[]string{"bin", "decode", "--help"}, []string{
			"bin decode '01101000 01100101 01101100 01101100 01101111'",
			"echo '01101000 01100101 01101100 01101100 01101111' | ",
			"bin decode < encoded.txt",
		}},
		{[]string{"base8", "--help"}, []string{
			"base8 encode hello",
			"echo hello | ",
			"echo '150 145 154 154 157' | ",
			"base8 encode < notes.txt",
			"base8 decode < encoded.txt",
			"from a pipe or redirect",
		}},
		{[]string{"base8", "encode", "--help"}, []string{
			"base8 encode hello",
			"echo hello | ",
			"base8 encode < notes.txt",
		}},
		{[]string{"base8", "decode", "--help"}, []string{
			"base8 decode '150 145 154 154 157'",
			"echo '150 145 154 154 157' | ",
			"base8 decode < encoded.txt",
		}},
		{[]string{"oct", "--help"}, []string{
			"oct encode hello",
			"echo hello | ",
			"echo '150 145 154 154 157' | ",
			"oct encode < notes.txt",
			"oct decode < encoded.txt",
			"from a pipe or redirect",
		}},
		{[]string{"oct", "encode", "--help"}, []string{
			"oct encode hello",
			"echo hello | ",
			"oct encode < notes.txt",
		}},
		{[]string{"oct", "decode", "--help"}, []string{
			"oct decode '150 145 154 154 157'",
			"echo '150 145 154 154 157' | ",
			"oct decode < encoded.txt",
		}},
		{[]string{"hex", "--help"}, []string{
			"hex encode hello",
			"echo hello | ",
			"echo 68656c6c6f | ",
			"hex encode < notes.txt",
			"hex decode < encoded.txt",
			"from a pipe or redirect",
		}},
		{[]string{"hex", "encode", "--help"}, []string{
			"hex encode hello",
			"echo hello | ",
			"hex encode < notes.txt",
		}},
		{[]string{"hex", "decode", "--help"}, []string{
			"hex decode 68656c6c6f",
			"echo 68656c6c6f | ",
			"hex decode < encoded.txt",
		}},
		{[]string{"base16", "--help"}, []string{
			"base16 encode hello",
			"echo hello | ",
			"echo 68656c6c6f | ",
			"base16 encode < notes.txt",
			"base16 decode < encoded.txt",
			"from a pipe or redirect",
		}},
		{[]string{"base16", "encode", "--help"}, []string{
			"base16 encode hello",
			"echo hello | ",
			"base16 encode < notes.txt",
		}},
		{[]string{"base16", "decode", "--help"}, []string{
			"base16 decode 68656c6c6f",
			"echo 68656c6c6f | ",
			"base16 decode < encoded.txt",
		}},
		{[]string{"base32", "--help"}, []string{
			"base32 encode hello",
			"echo hello | ",
			"echo NBSWY3DP | ",
			"base32 encode < notes.txt",
			"base32 decode < encoded.txt",
			"from a pipe or redirect",
		}},
		{[]string{"base32", "encode", "--help"}, []string{
			"base32 encode hello",
			"echo hello | ",
			"base32 encode < notes.txt",
		}},
		{[]string{"base32", "decode", "--help"}, []string{
			"base32 decode NBSWY3DP",
			"echo NBSWY3DP | ",
			"base32 decode < encoded.txt",
		}},
		{[]string{"base64", "--help"}, []string{
			"base64 encode hello",
			"echo hello | ",
			"echo aGVsbG8= | ",
			"base64 encode < notes.txt",
			"base64 decode < encoded.txt",
			"from a pipe or redirect",
		}},
		{[]string{"base64", "encode", "--help"}, []string{
			"base64 encode hello",
			"echo hello | ",
			"base64 encode < notes.txt",
		}},
		{[]string{"base64", "decode", "--help"}, []string{
			"base64 decode aGVsbG8=",
			"echo aGVsbG8= | ",
			"base64 decode < encoded.txt",
		}},
		{[]string{"base64url", "--help"}, []string{
			"URL-safe Base64",
			"base64url encode 'https://example.com/?q=hello world'",
			"echo 'https://example.com/?q=hello world' | ",
			"echo aHR0cHM6Ly9leGFtcGxlLmNvbS8_cT1oZWxsbyB3b3JsZA== | ",
			"base64url encode < notes.txt",
			"base64url decode < encoded.txt",
			"from a pipe or redirect",
		}},
		{[]string{"base64url", "encode", "--help"}, []string{
			"base64url encode 'https://example.com/?q=hello world'",
			"echo 'https://example.com/?q=hello world' | ",
			"base64url encode < notes.txt",
		}},
		{[]string{"base64url", "decode", "--help"}, []string{
			"base64url decode aHR0cHM6Ly9leGFtcGxlLmNvbS8_cT1oZWxsbyB3b3JsZA==",
			"echo aHR0cHM6Ly9leGFtcGxlLmNvbS8_cT1oZWxsbyB3b3JsZA== | ",
			"base64url decode < encoded.txt",
		}},
		{[]string{"url", "--help"}, []string{
			"url encode 'hello?'",
			"url decode 'hello%3F'",
			"echo 'hello?' | ",
			"echo 'hello%3F' | ",
			"url encode < notes.txt",
			"url decode < encoded.txt",
			"from a pipe or redirect",
		}},
		{[]string{"url", "encode", "--help"}, []string{
			"url encode 'hello?'",
			"url encode --keep-reserved 'https://example.com/a b'",
			"url encode --form 'hello world'",
			"--keep-reserved",
			"--form",
			"RFC 3986",
			"echo 'hello?' | ",
			"url encode < notes.txt",
		}},
		{[]string{"url", "decode", "--help"}, []string{
			"url decode 'hello%3F'",
			"url decode --form 'hello+world'",
			"--form",
			"leaves + unchanged",
			"echo 'hello%3F' | ",
			"url decode < encoded.txt",
		}},
	}
	for _, tc := range helpCases {
		var helpOut bytes.Buffer
		if err := ExecuteWriters(tc.args, &helpOut, &errBuf); err != nil {
			t.Fatalf("args=%v err=%v", tc.args, err)
		}
		for _, want := range tc.want {
			if !strings.Contains(helpOut.String(), want) {
				t.Fatalf("args=%v help missing %q: %s", tc.args, want, helpOut.String())
			}
		}
	}

	for _, args := range [][]string{
		{"--help"},
		{"base2", "--help"},
		{"base2", "encode", "--help"},
		{"base2", "decode", "--help"},
		{"bin", "--help"},
		{"bin", "encode", "--help"},
		{"bin", "decode", "--help"},
		{"base8", "--help"},
		{"base8", "encode", "--help"},
		{"base8", "decode", "--help"},
		{"oct", "--help"},
		{"oct", "encode", "--help"},
		{"oct", "decode", "--help"},
		{"hex", "--help"},
		{"hex", "encode", "--help"},
		{"hex", "decode", "--help"},
		{"base16", "--help"},
		{"base16", "encode", "--help"},
		{"base16", "decode", "--help"},
		{"base32", "--help"},
		{"base32", "encode", "--help"},
		{"base32", "decode", "--help"},
		{"base64", "--help"},
		{"base64", "encode", "--help"},
		{"base64", "decode", "--help"},
		{"base64url", "--help"},
		{"base64url", "encode", "--help"},
		{"base64url", "decode", "--help"},
		{"url", "--help"},
		{"url", "encode", "--help"},
		{"url", "decode", "--help"},
		{"json", "--help"},
		{"json", "format", "--help"},
		{"yaml", "--help"},
		{"yaml", "format", "--help"},
	} {
		var helpOut bytes.Buffer
		if err := ExecuteWriters(args, &helpOut, &errBuf); err != nil {
			t.Fatalf("args=%v err=%v", args, err)
		}
		if !strings.Contains(helpOut.String(), "from a pipe or redirect") {
			t.Fatalf("args=%v help missing pipe/redirect wording: %s", args, helpOut.String())
		}
	}
}

func TestCLI_NoArgsHelp(t *testing.T) {
	var out, errBuf bytes.Buffer
	if err := ExecuteWriters(nil, &out, &errBuf); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "Usage:") || !strings.Contains(out.String(), "base64") {
		t.Fatalf("help=%s", out.String())
	}
}

func TestCLI_ParentNoSubcommandHelp(t *testing.T) {
	cases := []struct {
		args []string
		want []string
	}{
		{[]string{"base2"}, []string{"encode", "decode"}},
		{[]string{"bin"}, []string{"encode", "decode"}},
		{[]string{"base8"}, []string{"encode", "decode"}},
		{[]string{"oct"}, []string{"encode", "decode"}},
		{[]string{"hex"}, []string{"encode", "decode"}},
		{[]string{"base16"}, []string{"encode", "decode"}},
		{[]string{"base32"}, []string{"encode", "decode"}},
		{[]string{"base64"}, []string{"encode", "decode"}},
		{[]string{"base64url"}, []string{"encode", "decode"}},
		{[]string{"url"}, []string{"encode", "decode"}},
		{[]string{"json"}, []string{"format"}},
		{[]string{"yaml"}, []string{"format"}},
	}
	for _, tc := range cases {
		var out, errBuf bytes.Buffer
		if err := ExecuteWriters(tc.args, &out, &errBuf); err != nil {
			t.Fatalf("args=%v err=%v", tc.args, err)
		}
		for _, want := range tc.want {
			if !strings.Contains(out.String(), want) {
				t.Fatalf("args=%v help=%s", tc.args, out.String())
			}
		}
	}
}

// TestCLI_Manifest covers CD2.
func TestCLI_Manifest(t *testing.T) {
	var out, errBuf bytes.Buffer
	if err := ExecuteWriters([]string{aitplugin.ManifestArg}, &out, &errBuf); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), `"binary": "aitcoder"`) {
		t.Fatalf("manifest=%s", out.String())
	}
	if toolname.Coder != "coder" || toolname.AITCoder != "aitcoder" {
		t.Fatalf("names %s %s", toolname.Coder, toolname.AITCoder)
	}
}

// TestCLI_Base64RoundTrip covers CD3 and CD4.
func TestCLI_Base64RoundTrip(t *testing.T) {
	var encoded, errBuf bytes.Buffer
	if err := ExecuteWriters([]string{"base64", "encode", "hello"}, &encoded, &errBuf); err != nil {
		t.Fatal(err)
	}
	if encoded.String() != "aGVsbG8=\n" {
		t.Fatalf("encoded=%q", encoded.String())
	}

	var decoded bytes.Buffer
	if err := ExecuteWriters([]string{"base64", "decode", strings.TrimSpace(encoded.String())}, &decoded, &errBuf); err != nil {
		t.Fatal(err)
	}
	if decoded.String() != "hello" {
		t.Fatalf("decoded=%q", decoded.String())
	}
}

// TestCLI_Base2RoundTrip covers CD16 and CD17.
func TestCLI_Base2RoundTrip(t *testing.T) {
	assertEncodeDecodeRoundTrip(t, "base2", "hello", "01101000 01100101 01101100 01101100 01101111\n")
}

// TestCLI_Base8RoundTrip covers CD16 and CD17.
func TestCLI_Base8RoundTrip(t *testing.T) {
	assertEncodeDecodeRoundTrip(t, "base8", "hello", "150 145 154 154 157\n")
}

// TestCLI_AliasMatchesPrimary covers CD16 for bin, oct, and hex aliases.
func TestCLI_AliasMatchesPrimary(t *testing.T) {
	assertEncodeDecodeRoundTrip(t, "bin", "hello", "01101000 01100101 01101100 01101100 01101111\n")
	assertEncodeDecodeRoundTrip(t, "oct", "hello", "150 145 154 154 157\n")
	assertEncodeDecodeRoundTrip(t, "hex", "hello", "68656c6c6f\n")

	for _, tc := range []struct {
		alias   string
		primary string
	}{
		{"bin", "base2"},
		{"oct", "base8"},
		{"hex", "base16"},
	} {
		var out, errBuf bytes.Buffer
		if err := ExecuteWriters([]string{tc.alias, "--help"}, &out, &errBuf); err != nil {
			t.Fatal(err)
		}
		text := out.String()
		if !strings.Contains(text, toolname.CoderCLI(tc.alias+" [command]")) {
			t.Fatalf("%s help missing alias usage: %s", tc.alias, text)
		}
		if strings.Contains(text, toolname.CoderCLI(tc.primary+" [command]")) {
			t.Fatalf("%s help used primary usage %s: %s", tc.alias, tc.primary, text)
		}
	}
}

func TestCLI_Base2CompactDecode(t *testing.T) {
	var out, errBuf bytes.Buffer
	if err := ExecuteWriters([]string{"base2", "decode", "0110100001100101011011000110110001101111"}, &out, &errBuf); err != nil {
		t.Fatal(err)
	}
	if out.String() != "hello" {
		t.Fatalf("decoded=%q", out.String())
	}
}

// TestCLI_PrefixedDecode covers CD19.
func TestCLI_PrefixedDecode(t *testing.T) {
	cases := []struct {
		args []string
		want string
	}{
		{[]string{"hex", "decode", "0xfa"}, string([]byte{0xfa})},
		{[]string{"base16", "decode", "0x68656c6c6f"}, "hello"},
		{[]string{"hex", "decode", "0x68 0x65 0x6c 0x6c 0x6f"}, "hello"},
		{[]string{"base2", "decode", "0b01101000"}, "h"},
		{[]string{"bin", "decode", "0b01101000 0b01100101"}, "he"},
		{[]string{"base8", "decode", "0o150"}, "h"},
		{[]string{"oct", "decode", "0o150 0o145"}, "he"},
	}
	for _, tc := range cases {
		var out, errBuf bytes.Buffer
		if err := ExecuteWriters(tc.args, &out, &errBuf); err != nil {
			t.Fatalf("args=%v err=%v", tc.args, err)
		}
		if out.String() != tc.want {
			t.Fatalf("args=%v got=%q", tc.args, out.String())
		}
	}
}

// TestCLI_Base16RoundTrip covers CD13 and CD14.
func TestCLI_Base16RoundTrip(t *testing.T) {
	assertEncodeDecodeRoundTrip(t, "base16", "hello", "68656c6c6f\n")
}

// TestCLI_Base32RoundTrip covers CD13 and CD14.
func TestCLI_Base32RoundTrip(t *testing.T) {
	assertEncodeDecodeRoundTrip(t, "base32", "hello", "NBSWY3DP\n")
}

// TestCLI_Base64URLRoundTrip covers CD13 and CD14.
func TestCLI_Base64URLRoundTrip(t *testing.T) {
	assertEncodeDecodeRoundTrip(
		t,
		"base64url",
		"https://example.com/?q=hello world",
		"aHR0cHM6Ly9leGFtcGxlLmNvbS8_cT1oZWxsbyB3b3JsZA==\n",
	)
}

func assertEncodeDecodeRoundTrip(t *testing.T, cmd, plain, encodedWant string) {
	t.Helper()
	var encoded, errBuf bytes.Buffer
	if err := ExecuteWriters([]string{cmd, "encode", plain}, &encoded, &errBuf); err != nil {
		t.Fatal(err)
	}
	if encoded.String() != encodedWant {
		t.Fatalf("encoded=%q", encoded.String())
	}

	var decoded bytes.Buffer
	if err := ExecuteWriters([]string{cmd, "decode", strings.TrimSpace(encoded.String())}, &decoded, &errBuf); err != nil {
		t.Fatal(err)
	}
	if decoded.String() != plain {
		t.Fatalf("decoded=%q", decoded.String())
	}
}

// TestCLI_JSONPrettyAndMinify covers CD5.
func TestCLI_JSONPrettyAndMinify(t *testing.T) {
	var pretty, errBuf bytes.Buffer
	if err := ExecuteWriters([]string{"json", "format", `{"b":1,"a":2}`}, &pretty, &errBuf); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(pretty.String(), "\n") || !strings.HasSuffix(pretty.String(), "\n") {
		t.Fatalf("pretty=%q", pretty.String())
	}

	var compact bytes.Buffer
	if err := ExecuteWriters([]string{"json", "format", "--minify", `{"b":1,"a":2}`}, &compact, &errBuf); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(strings.TrimSpace(compact.String()), "\n") {
		t.Fatalf("minify=%q", compact.String())
	}

	var assigned bytes.Buffer
	if err := ExecuteWriters([]string{"json", "format", "--minify=true", `{"b":1,"a":2}`}, &assigned, &errBuf); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(strings.TrimSpace(assigned.String()), "\n") {
		t.Fatalf("minify=true=%q", assigned.String())
	}
}

// TestCLI_YAMLFormat covers CD6.
func TestCLI_YAMLFormat(t *testing.T) {
	var out, errBuf bytes.Buffer
	if err := ExecuteWriters([]string{"yaml", "format", "b: 1\na: 2"}, &out, &errBuf); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "a:") || !strings.HasSuffix(out.String(), "\n") {
		t.Fatalf("yaml=%q", out.String())
	}
}

// TestCLI_InvalidInput covers CD7.
func TestCLI_InvalidInput(t *testing.T) {
	cases := [][]string{
		{"base2", "decode", "1101000"},
		{"base2", "decode", "0110100a"},
		{"base8", "decode", "77"},
		{"base8", "decode", "400"},
		{"base8", "decode", "18"},
		{"hex", "decode", "!!!!"},
		{"hex", "decode", "68 65 6c 6c 6f"},
		{"base16", "decode", "!!!!"},
		{"base16", "decode", "68656c6c6"},
		{"base32", "decode", "!!!!"},
		{"base32", "decode", "nbswy3dp"},
		{"base32", "decode", "MY"},
		{"base64", "decode", "!!!!"},
		{"base64", "decode", "aGVsbG8_"},
		{"base64url", "decode", "!!!!"},
		{"base64url", "decode", "aGVsbG8/"},
		{"url", "decode", "%"},
		{"url", "decode", "%2"},
		{"url", "decode", "%GG"},
		{"url", "encode", "--form", "--keep-reserved", "hello"},
		{"json", "format", "{]"},
		{"yaml", "format", "["},
	}
	for _, args := range cases {
		var out, errBuf bytes.Buffer
		err := ExecuteWriters(args, &out, &errBuf)
		if err == nil {
			t.Fatalf("args=%v expected error, out=%q", args, out.String())
		}
		if out.Len() != 0 {
			t.Fatalf("args=%v wrote partial output %q", args, out.String())
		}
		if !strings.Contains(err.Error(), "Try:") {
			t.Fatalf("args=%v err=%v", args, err)
		}
	}
}

// TestCLI_TTYRejectsMissingArg covers CD8.
func TestCLI_TTYRejectsMissingArg(t *testing.T) {
	var out, errBuf bytes.Buffer
	err := ExecuteWriters([]string{"yaml", "format"}, &out, &errBuf)
	if err == nil || !strings.Contains(err.Error(), "Try:") {
		t.Fatalf("err=%v", err)
	}
	if !strings.Contains(err.Error(), "yaml format") {
		t.Fatalf("err=%v", err)
	}
	if strings.Contains(err.Error(), "base64 encode hello") {
		t.Fatalf("yaml TTY error cited base64: %v", err)
	}
	if !strings.Contains(err.Error(), "argument") || !strings.Contains(err.Error(), "pipe or redirect") {
		t.Fatalf("missing input explain: %v", err)
	}
}

// TestCLI_PipeStdin covers CD9.
func TestCLI_PipeStdin(t *testing.T) {
	withPipeStdin(t, `{"a":1}`)
	var out, errBuf bytes.Buffer
	if err := ExecuteWriters([]string{"json", "format", "--minify"}, &out, &errBuf); err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(out.String()) != `{"a":1}` {
		t.Fatalf("out=%q", out.String())
	}
}

func TestCLI_YAMLPipeStdin(t *testing.T) {
	withPipeStdin(t, "b: 1\na: 2\n")
	var out, errBuf bytes.Buffer
	if err := ExecuteWriters([]string{"yaml", "format"}, &out, &errBuf); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "a:") || !strings.HasSuffix(out.String(), "\n") {
		t.Fatalf("yaml=%q", out.String())
	}
}

func TestCLI_EncodePipeStdin(t *testing.T) {
	withPipeStdin(t, "hello\n")
	var out, errBuf bytes.Buffer
	if err := ExecuteWriters([]string{"base64", "encode"}, &out, &errBuf); err != nil {
		t.Fatal(err)
	}
	if out.String() != "aGVsbG8K\n" {
		t.Fatalf("encoded=%q", out.String())
	}
}

func TestCLI_LeafHelpIsInput(t *testing.T) {
	var out, errBuf bytes.Buffer
	if err := ExecuteWriters([]string{"base64", "encode", "help"}, &out, &errBuf); err != nil {
		t.Fatal(err)
	}
	if out.String() != "aGVscA==\n" {
		t.Fatalf("encoded=%q", out.String())
	}
}

func TestCLI_DecodePipeStdin(t *testing.T) {
	withPipeStdin(t, "aGVsbG8=\n")
	var out, errBuf bytes.Buffer
	if err := ExecuteWriters([]string{"base64", "decode"}, &out, &errBuf); err != nil {
		t.Fatal(err)
	}
	if out.String() != "hello" {
		t.Fatalf("decoded=%q", out.String())
	}
}

func TestCLI_Base2PipeRoundTrip(t *testing.T) {
	var encoded, errBuf bytes.Buffer
	if err := ExecuteWriters([]string{"base2", "encode", "hello"}, &encoded, &errBuf); err != nil {
		t.Fatal(err)
	}
	withPipeStdin(t, encoded.String())
	var decoded bytes.Buffer
	if err := ExecuteWriters([]string{"base2", "decode"}, &decoded, &errBuf); err != nil {
		t.Fatal(err)
	}
	if decoded.String() != "hello" {
		t.Fatalf("decoded=%q", decoded.String())
	}
}

func TestCLI_Base8PipeRoundTrip(t *testing.T) {
	var encoded, errBuf bytes.Buffer
	if err := ExecuteWriters([]string{"base8", "encode", "hello"}, &encoded, &errBuf); err != nil {
		t.Fatal(err)
	}
	withPipeStdin(t, encoded.String())
	var decoded bytes.Buffer
	if err := ExecuteWriters([]string{"base8", "decode"}, &decoded, &errBuf); err != nil {
		t.Fatal(err)
	}
	if decoded.String() != "hello" {
		t.Fatalf("decoded=%q", decoded.String())
	}
}

func TestCLI_UnknownCommand(t *testing.T) {
	var out, errBuf bytes.Buffer
	err := ExecuteWriters([]string{"nope"}, &out, &errBuf)
	if err == nil || !strings.Contains(err.Error(), "unknown command") {
		t.Fatalf("err=%v", err)
	}
	if !strings.Contains(err.Error(), "Try:") || !strings.Contains(err.Error(), toolname.CoderCLI("--help")) {
		t.Fatalf("err=%v", err)
	}
}

// TestCLI_UnknownNestedCommand covers CD15 for new encodings and json.
func TestCLI_UnknownNestedCommand(t *testing.T) {
	cases := []struct {
		args []string
		want string
	}{
		{[]string{"json", "nope"}, "json format"},
		{[]string{"base2", "nope"}, "base2 encode hello"},
		{[]string{"bin", "nope"}, "bin encode hello"},
		{[]string{"base8", "nope"}, "base8 encode hello"},
		{[]string{"oct", "nope"}, "oct encode hello"},
		{[]string{"hex", "nope"}, "hex encode hello"},
		{[]string{"base16", "nope"}, "base16 encode hello"},
		{[]string{"base32", "nope"}, "base32 encode hello"},
		{[]string{"base64url", "nope"}, "base64url encode 'https://example.com/?q=hello world'"},
		{[]string{"url", "nope"}, "url encode 'hello?'"},
	}
	for _, tc := range cases {
		var out, errBuf bytes.Buffer
		err := ExecuteWriters(tc.args, &out, &errBuf)
		if err == nil {
			t.Fatalf("args=%v expected nested unknown command error", tc.args)
		}
		if !strings.Contains(err.Error(), "unknown command") {
			t.Fatalf("args=%v err=%v", tc.args, err)
		}
		if !strings.Contains(err.Error(), "Try:") || !strings.Contains(err.Error(), toolname.CoderCLI("--help")) {
			t.Fatalf("args=%v err=%v", tc.args, err)
		}
		if !strings.Contains(err.Error(), tc.want) {
			t.Fatalf("args=%v nested unknown command Try missing %q: %v", tc.args, tc.want, err)
		}
		if strings.Contains(err.Error(), "base64 encode") {
			t.Fatalf("args=%v nested unknown command cited base64: %v", tc.args, err)
		}
	}
}

func TestCLI_UnknownFlag(t *testing.T) {
	cases := [][]string{
		{"json", "format", "--nope"},
		{"yaml", "format", "--nope"},
		{"base2", "encode", "--nope"},
		{"base2", "decode", "--nope"},
		{"bin", "encode", "--nope"},
		{"bin", "decode", "--nope"},
		{"base8", "encode", "--nope"},
		{"base8", "decode", "--nope"},
		{"oct", "encode", "--nope"},
		{"oct", "decode", "--nope"},
		{"hex", "encode", "--nope"},
		{"hex", "decode", "--nope"},
		{"base16", "encode", "--nope"},
		{"base16", "decode", "--nope"},
		{"base32", "encode", "--nope"},
		{"base32", "decode", "--nope"},
		{"base64", "encode", "--nope"},
		{"base64", "decode", "--nope"},
		{"base64url", "encode", "--nope"},
		{"base64url", "decode", "--nope"},
		{"url", "encode", "--nope"},
		{"url", "decode", "--nope"},
		{"url", "decode", "--keep-reserved"},
	}
	for _, args := range cases {
		var out, errBuf bytes.Buffer
		err := ExecuteWriters(args, &out, &errBuf)
		if err == nil {
			t.Fatalf("args=%v expected unknown flag error", args)
		}
		if strings.Contains(err.Error(), "Unrecognized aitcoder command.") {
			t.Fatalf("args=%v unknown flag labeled as unknown command: %v", args, err)
		}
		if !strings.Contains(err.Error(), "unknown flag") {
			t.Fatalf("args=%v err=%v", args, err)
		}
		if !strings.Contains(err.Error(), "Try:") {
			t.Fatalf("args=%v err=%v", args, err)
		}
	}
}

func TestCLI_TooManyArgs(t *testing.T) {
	var out, errBuf bytes.Buffer
	err := ExecuteWriters([]string{"base64", "encode", "a", "b"}, &out, &errBuf)
	if err == nil {
		t.Fatal("expected too many args error")
	}
	if strings.Contains(err.Error(), "Unrecognized aitcoder command.") {
		t.Fatalf("too many args labeled as unknown command: %v", err)
	}
	if !strings.Contains(err.Error(), "Try:") || !strings.Contains(err.Error(), "base64 encode") {
		t.Fatalf("err=%v", err)
	}
}

func TestCLI_ParentHelpArgUnknown(t *testing.T) {
	var out, errBuf bytes.Buffer
	err := ExecuteWriters([]string{"json", "help"}, &out, &errBuf)
	if err == nil || !strings.Contains(err.Error(), "unknown command") {
		t.Fatalf("err=%v", err)
	}
	if strings.Contains(out.String(), "Usage:") {
		t.Fatalf("json help printed help: %s", out.String())
	}
	if !strings.Contains(err.Error(), "json format") {
		t.Fatalf("json help Try missing json format: %v", err)
	}
}

func TestCLI_VersionExtraArgs(t *testing.T) {
	var out, errBuf bytes.Buffer
	err := ExecuteWriters([]string{"version", "extra"}, &out, &errBuf)
	if err == nil {
		t.Fatal("expected version extra args error")
	}
	if strings.Contains(err.Error(), "Unrecognized aitcoder command.") {
		t.Fatalf("version extra args labeled as unknown command: %v", err)
	}
	if strings.Contains(err.Error(), "unknown command") {
		t.Fatalf("version extra args first line still unknown command: %v", err)
	}
	if !strings.Contains(err.Error(), "too many arguments") {
		t.Fatalf("err=%v", err)
	}
	if !strings.Contains(err.Error(), "Try:") || !strings.Contains(err.Error(), "version") {
		t.Fatalf("err=%v", err)
	}
}

func TestCLI_YAMLNull(t *testing.T) {
	var out, errBuf bytes.Buffer
	if err := ExecuteWriters([]string{"yaml", "format", "null"}, &out, &errBuf); err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(out.String()) != "null" {
		t.Fatalf("yaml=%q", out.String())
	}
}

func TestCLI_YAMLListArg(t *testing.T) {
	var out, errBuf bytes.Buffer
	if err := ExecuteWriters([]string{"yaml", "format", "- a"}, &out, &errBuf); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "- a") {
		t.Fatalf("yaml=%q", out.String())
	}
}

func TestCLI_JSONNegativeArg(t *testing.T) {
	var out, errBuf bytes.Buffer
	if err := ExecuteWriters([]string{"json", "format", "-1"}, &out, &errBuf); err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(out.String()) != "-1" {
		t.Fatalf("json=%q", out.String())
	}
}

func TestCLI_EncodeDashArg(t *testing.T) {
	var out, errBuf bytes.Buffer
	if err := ExecuteWriters([]string{"base64", "encode", "-n"}, &out, &errBuf); err != nil {
		t.Fatal(err)
	}
	if out.String() != "LW4=\n" {
		t.Fatalf("encoded=%q", out.String())
	}
}

func TestCLI_EncodeLiteralDashDash(t *testing.T) {
	var out, errBuf bytes.Buffer
	if err := ExecuteWriters([]string{"base64", "encode", "--", "--"}, &out, &errBuf); err != nil {
		t.Fatal(err)
	}
	if out.String() != "LS0=\n" {
		t.Fatalf("encoded=%q", out.String())
	}
}

func TestCLI_YAMLDocumentMarker(t *testing.T) {
	var out, errBuf bytes.Buffer
	if err := ExecuteWriters([]string{"yaml", "format", "---"}, &out, &errBuf); err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(out.String()) != "null" {
		t.Fatalf("yaml=%q", out.String())
	}
}

func TestCLI_Version(t *testing.T) {
	var out, errBuf bytes.Buffer
	if err := ExecuteWriters([]string{"version"}, &out, &errBuf); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "Version:") {
		t.Fatalf("%q", out.String())
	}
}

func TestCLI_VersionFlag(t *testing.T) {
	var out, errBuf bytes.Buffer
	if err := ExecuteWriters([]string{"-V"}, &out, &errBuf); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "Version:") {
		t.Fatalf("%q", out.String())
	}
}

// TestCLI_URLRoundTrip covers CD18 default encode and decode.
func TestCLI_URLRoundTrip(t *testing.T) {
	var encoded, errBuf bytes.Buffer
	if err := ExecuteWriters([]string{"url", "encode", "hello?"}, &encoded, &errBuf); err != nil {
		t.Fatal(err)
	}
	if encoded.String() != "hello%3F\n" {
		t.Fatalf("encoded=%q", encoded.String())
	}

	var decoded bytes.Buffer
	if err := ExecuteWriters([]string{"url", "decode", strings.TrimSpace(encoded.String())}, &decoded, &errBuf); err != nil {
		t.Fatal(err)
	}
	if decoded.String() != "hello?" {
		t.Fatalf("decoded=%q", decoded.String())
	}

	var marks bytes.Buffer
	if err := ExecuteWriters([]string{"url", "encode", "!'()*"}, &marks, &errBuf); err != nil {
		t.Fatal(err)
	}
	if marks.String() != "%21%27%28%29%2A\n" {
		t.Fatalf("marks=%q", marks.String())
	}

	var tilde bytes.Buffer
	if err := ExecuteWriters([]string{"url", "encode", "~"}, &tilde, &errBuf); err != nil {
		t.Fatal(err)
	}
	if tilde.String() != "~\n" {
		t.Fatalf("tilde=%q", tilde.String())
	}

	var plus bytes.Buffer
	if err := ExecuteWriters([]string{"url", "decode", "a+b"}, &plus, &errBuf); err != nil {
		t.Fatal(err)
	}
	if plus.String() != "a+b" {
		t.Fatalf("plus=%q", plus.String())
	}

	var slash bytes.Buffer
	if err := ExecuteWriters([]string{"url", "decode", "foo%2Fbar"}, &slash, &errBuf); err != nil {
		t.Fatal(err)
	}
	if slash.String() != "foo/bar" {
		t.Fatalf("slash=%q", slash.String())
	}

	var lower bytes.Buffer
	if err := ExecuteWriters([]string{"url", "decode", "hello%3f"}, &lower, &errBuf); err != nil {
		t.Fatal(err)
	}
	if lower.String() != "hello?" {
		t.Fatalf("lower=%q", lower.String())
	}

	var kept bytes.Buffer
	if err := ExecuteWriters([]string{"url", "decode", "hello%3F\n"}, &kept, &errBuf); err != nil {
		t.Fatal(err)
	}
	if kept.String() != "hello?\n" {
		t.Fatalf("kept newline=%q", kept.String())
	}
}

// TestCLI_URLKeepReserved covers CD18 --keep-reserved encode and decode.
func TestCLI_URLKeepReserved(t *testing.T) {
	var encoded, errBuf bytes.Buffer
	args := []string{"url", "encode", "--keep-reserved", "https://example.com/a b"}
	if err := ExecuteWriters(args, &encoded, &errBuf); err != nil {
		t.Fatal(err)
	}
	if encoded.String() != "https://example.com/a%20b\n" {
		t.Fatalf("encoded=%q", encoded.String())
	}

	var ipv6 bytes.Buffer
	if err := ExecuteWriters([]string{"url", "encode", "--keep-reserved", "http://[::1]/a b"}, &ipv6, &errBuf); err != nil {
		t.Fatal(err)
	}
	if ipv6.String() != "http://[::1]/a%20b\n" {
		t.Fatalf("ipv6=%q", ipv6.String())
	}

	var decoded bytes.Buffer
	decodeArgs := []string{"url", "decode", strings.TrimSpace(encoded.String())}
	if err := ExecuteWriters(decodeArgs, &decoded, &errBuf); err != nil {
		t.Fatal(err)
	}
	if decoded.String() != "https://example.com/a b" {
		t.Fatalf("decoded=%q", decoded.String())
	}

	var formOff bytes.Buffer
	offArgs := []string{"url", "encode", "--form=false", "--keep-reserved", "https://example.com/a b"}
	if err := ExecuteWriters(offArgs, &formOff, &errBuf); err != nil {
		t.Fatal(err)
	}
	if formOff.String() != "https://example.com/a%20b\n" {
		t.Fatalf("form=false=%q", formOff.String())
	}
}

// TestCLI_URLForm covers CD18 --form encode and decode.
func TestCLI_URLForm(t *testing.T) {
	var encoded, errBuf bytes.Buffer
	if err := ExecuteWriters([]string{"url", "encode", "--form", "hello world"}, &encoded, &errBuf); err != nil {
		t.Fatal(err)
	}
	if encoded.String() != "hello+world\n" {
		t.Fatalf("encoded=%q", encoded.String())
	}

	var decoded bytes.Buffer
	if err := ExecuteWriters([]string{"url", "decode", "--form", strings.TrimSpace(encoded.String())}, &decoded, &errBuf); err != nil {
		t.Fatal(err)
	}
	if decoded.String() != "hello world" {
		t.Fatalf("decoded=%q", decoded.String())
	}

	var tilde bytes.Buffer
	if err := ExecuteWriters([]string{"url", "encode", "--form", "~*"}, &tilde, &errBuf); err != nil {
		t.Fatal(err)
	}
	if tilde.String() != "%7E*\n" {
		t.Fatalf("tilde=%q", tilde.String())
	}

	var eq bytes.Buffer
	if err := ExecuteWriters([]string{"url", "encode", "--form", "a=1"}, &eq, &errBuf); err != nil {
		t.Fatal(err)
	}
	if eq.String() != "a%3D1\n" {
		t.Fatalf("eq=%q", eq.String())
	}

	var plus bytes.Buffer
	if err := ExecuteWriters([]string{"url", "decode", "--form", "%2B"}, &plus, &errBuf); err != nil {
		t.Fatal(err)
	}
	if plus.String() != "+" {
		t.Fatalf("plus=%q", plus.String())
	}

	var after bytes.Buffer
	if err := ExecuteWriters([]string{"url", "encode", "hello?", "--form"}, &after, &errBuf); err != nil {
		t.Fatal(err)
	}
	if after.String() != "hello%3F\n" {
		t.Fatalf("flag after text=%q", after.String())
	}
}
