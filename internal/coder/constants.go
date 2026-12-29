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

const (
	rootShort     = "Encode and format local text"
	rootHelpIntro = "Encode Base2, Base8, Base16, Base32, Base64, Base64url, or URL and format JSON or YAML " +
		"from an argument, or from a pipe or redirect. Output goes to stdout."
	rootLongFmt           = "Run '%s --help' for usage and examples."
	unknownCommandFmt     = "unknown command %q"
	unknownCommandExplain = "Unrecognized aitcoder command."
	unknownCommandPrefix  = "unknown command"
	invalidArgsExplain    = "Check the command flags and arguments."
	tryMarker             = "Try:"
	helpTry               = "--help"
	cmdJSON               = "json"
	cmdYAML               = "yaml"
	cmdBase2              = "base2"
	cmdBin                = "bin"
	cmdBase8              = "base8"
	cmdOct                = "oct"
	cmdHex                = "hex"
	cmdBase16             = "base16"
	cmdBase32             = "base32"
	cmdBase64             = "base64"
	cmdBase64url          = "base64url"
	cmdURL                = "url"
	cmdVersion            = "version"
	nestedDecode          = "decode"
	exampleEncodeCmd      = "base64 encode"
	exampleDecodeCmd      = "base64 decode"
	exampleEncodeHello    = "base64 encode hello"
	exampleDecodeHello    = "base64 decode aGVsbG8="
	exampleBase2Encode    = "base2 encode hello"
	exampleBase2Decode    = "base2 decode '01101000 01100101 01101100 01101100 01101111'"
	exampleBinEncode      = "bin encode hello"
	exampleBinDecode      = "bin decode '01101000 01100101 01101100 01101100 01101111'"
	exampleBase8Encode    = "base8 encode hello"
	exampleBase8Decode    = "base8 decode '150 145 154 154 157'"
	exampleOctEncode      = "oct encode hello"
	exampleOctDecode      = "oct decode '150 145 154 154 157'"
	exampleHexEncode      = "hex encode hello"
	exampleHexDecode      = "hex decode 68656c6c6f"
	exampleBase16Encode   = "base16 encode hello"
	exampleBase16Decode   = "base16 decode 68656c6c6f"
	exampleBase32Encode   = "base32 encode hello"
	exampleBase32Decode   = "base32 decode NBSWY3DP"
	exampleBase64urlEnc   = "base64url encode 'https://example.com/?q=hello world'"
	exampleBase64urlDec   = "base64url decode aHR0cHM6Ly9leGFtcGxlLmNvbS8_cT1oZWxsbyB3b3JsZA=="
	exampleURLEncode      = "url encode 'hello?'"
	exampleURLDecode      = "url decode 'hello%3F'"
	exampleJSONFormat     = "json format"
	exampleJSONMinify     = "json format --minify"
	exampleJSONArg        = ` '{"a":1}'`
	exampleYAMLFormat     = "yaml format"
	exampleYAMLArg        = ` 'a: 1'`
	exampleVersion        = "version"
	pipeJSON              = `echo '{"a":1}' | `
	pipeYAML              = `echo 'a: 1' | `
	pipeEncode            = "echo hello | "
	pipeDecode            = "echo aGVsbG8= | "
	stdinYAMLFile         = " < data.yaml"
	stdinJSONFile         = " < data.json"
	stdinNotesFile        = " < notes.txt"
	stdinEncodedFile      = " < encoded.txt"
	rootHelpUsage         = "[command]"
)
