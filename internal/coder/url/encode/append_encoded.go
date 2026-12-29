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

package encode

import "strings"

func appendEncoded(b *strings.Builder, c byte, keepReserved, form bool) {
	if form && c == spaceByte {
		b.WriteByte(plusByte)
		return
	}
	if shouldKeep(c, keepReserved, form) {
		b.WriteByte(c)
		return
	}
	b.WriteByte(percentByte)
	b.WriteByte(hexDigits[c>>hexShift])
	b.WriteByte(hexDigits[c&hexMask])
}

func shouldKeep(c byte, keepReserved, form bool) bool {
	if form {
		return isFormSafe(c)
	}
	if isUnreserved(c) {
		return true
	}
	return keepReserved && isReserved(c)
}

func isUnreserved(c byte) bool {
	return isAlphaNum(c) || strings.ContainsRune(unreservedMarks, rune(c))
}

func isReserved(c byte) bool {
	return strings.ContainsRune(reservedChars, rune(c))
}

func isFormSafe(c byte) bool {
	return isAlphaNum(c) || strings.ContainsRune(formSafeMarks, rune(c))
}

func isAlphaNum(c byte) bool {
	return (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9')
}
