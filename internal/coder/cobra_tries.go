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

import "github.com/os-artificer/AiT/internal/pkg/toolname"

func cobraHelpTries(args []string) []string {
	help := toolname.CoderCLI(helpTry)
	if len(args) == 0 {
		return []string{help, toolname.CoderCLI(exampleEncodeCmd)}
	}
	switch args[0] {
	case cmdJSON:
		return []string{help, toolname.CoderCLI(exampleJSONFormat) + exampleJSONArg}
	case cmdYAML:
		return []string{help, toolname.CoderCLI(exampleYAMLFormat) + exampleYAMLArg}
	case cmdBase2:
		return encodeDecodeTries(help, args, exampleBase2Decode, exampleBase2Encode)
	case cmdBin:
		return encodeDecodeTries(help, args, exampleBinDecode, exampleBinEncode)
	case cmdBase8:
		return encodeDecodeTries(help, args, exampleBase8Decode, exampleBase8Encode)
	case cmdOct:
		return encodeDecodeTries(help, args, exampleOctDecode, exampleOctEncode)
	case cmdHex:
		return encodeDecodeTries(help, args, exampleHexDecode, exampleHexEncode)
	case cmdBase16:
		return encodeDecodeTries(help, args, exampleBase16Decode, exampleBase16Encode)
	case cmdBase32:
		return encodeDecodeTries(help, args, exampleBase32Decode, exampleBase32Encode)
	case cmdBase64:
		return encodeDecodeTries(help, args, exampleDecodeCmd, exampleEncodeHello)
	case cmdBase64url:
		return encodeDecodeTries(help, args, exampleBase64urlDec, exampleBase64urlEnc)
	case cmdURL:
		return encodeDecodeTries(help, args, exampleURLDecode, exampleURLEncode)
	case cmdVersion:
		return []string{help, toolname.CoderCLI(exampleVersion)}
	default:
		return []string{help, toolname.CoderCLI(exampleEncodeCmd)}
	}
}
