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
	rootShort             = "Encode and format local text"
	rootHelpIntro         = "Encode Base64 and format JSON or YAML from an argument or piped stdin."
	rootLongFmt           = "Run '%s --help' for usage and examples."
	unknownCommandFmt     = "unknown command %q"
	unknownCommandExplain = "Unrecognized aitcoder command."
	unknownCommandPrefix  = "unknown command"
	invalidArgsExplain    = "Check the command flags and arguments."
	tryMarker             = "Try:"
	helpTry               = "--help"
	cmdJSON               = "json"
	cmdYAML               = "yaml"
	cmdBase64             = "base64"
	cmdVersion            = "version"
	nestedDecode          = "decode"
	exampleEncodeCmd      = "base64 encode"
	exampleDecodeCmd      = "base64 decode"
	exampleEncodeHello    = "base64 encode hello"
	exampleJSONFormat     = "json format"
	exampleJSONMinify     = "json format --minify"
	exampleJSONArg        = ` '{"a":1}'`
	exampleYAMLFormat     = "yaml format"
	exampleYAMLArg        = ` 'a: 1'`
	exampleVersion        = "version"
	pipeJSON              = `echo '{"a":1}' | `
	pipeYAML              = `echo 'a: 1' | `
	pipeEncode            = "echo hello | "
	stdinYAMLFile         = " < data.yaml"
	stdinJSONFile         = " < data.json"
	stdinNotesFile        = " < notes.txt"
	rootHelpUsage         = "[command]"
)
