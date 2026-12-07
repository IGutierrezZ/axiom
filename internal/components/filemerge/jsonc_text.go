package filemerge

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Edición de texto JSONC: localizar, sustituir y retirar miembros de primer nivel
// conservando el resto de bytes del documento (comentarios, comas finales y
// formato). Las fusiones de json_merge.go la usan para no reescribir lo que no tocan.

// topLevelJSONCKeyCount counts exact top-level object keys without normalizing
// the document. It is intentionally narrow: callers only need to reject a
// duplicate key they are about to rewrite, while untouched duplicate keys remain
// user-owned and are left byte-for-byte intact.
func topLevelJSONCKeyCount(content, key string) int {
	count := 0
	inString, escaped, lineComment, blockComment := false, false, false, false
	depth := 0
	for i := 0; i < len(content); i++ {
		ch := content[i]
		if lineComment {
			if ch == '\n' {
				lineComment = false
			}
			continue
		}
		if blockComment {
			if ch == '*' && i+1 < len(content) && content[i+1] == '/' {
				blockComment = false
				i++
			}
			continue
		}
		if inString {
			if escaped {
				escaped = false
			} else if ch == '\\' {
				escaped = true
			} else if ch == '"' {
				inString = false
			}
			continue
		}
		if ch == '/' && i+1 < len(content) {
			if content[i+1] == '/' {
				lineComment = true
				i++
				continue
			}
			if content[i+1] == '*' {
				blockComment = true
				i++
				continue
			}
		}
		if ch == '"' {
			if depth == 1 && strings.HasPrefix(content[i:], strconvQuote(key)) {
				end := i + len(strconvQuote(key))
				if end < len(content) && (isJSONWhitespace(content[end]) || content[end] == ':' || content[end] == '/') {
					end = scanJSONCWhitespaceAndComments(content, end)
					if end < len(content) && content[end] == ':' {
						count++
					}
				}
			}
			inString = true
			continue
		}
		if ch == '{' || ch == '[' {
			depth++
		} else if ch == '}' || ch == ']' {
			depth--
		}
	}
	return count
}

func upsertTopLevelJSONCValue(content, key, encodedValue string) string {
	if start, end, ok := topLevelJSONCValueRange(content, key); ok {
		return content[:start] + indentJSONCValue(encodedValue, valueIndent(content, start)) + content[end:]
	}
	insert := topLevelJSONCObjectEnd(content)
	if insert < 0 {
		return content
	}
	prefix := content[:insert]
	suffix := content[insert:]
	trimmedPrefix := strings.TrimRight(prefix, " \t\r\n")
	commentStrippedPrefix := strings.TrimSpace(string(stripJSONComments([]byte(trimmedPrefix))))
	needsComma := commentStrippedPrefix != "{" && !strings.HasSuffix(commentStrippedPrefix, ",")
	if needsComma {
		withComma := addCommaBeforeTrailingLineComment(trimmedPrefix)
		if withComma != trimmedPrefix {
			needsComma = false
		}
		trimmedPrefix = withComma
	}
	var b strings.Builder
	b.WriteString(trimmedPrefix)
	if needsComma && !strings.HasSuffix(trimmedPrefix, ",") {
		b.WriteString(",")
	}
	b.WriteString("\n  ")
	b.WriteString(strconvQuote(key))
	b.WriteString(": ")
	b.WriteString(indentJSONCValue(encodedValue, "  "))
	b.WriteString("\n")
	b.WriteString(suffix)
	return b.String()
}

// RemoveTopLevelJSONCValue removes a single top-level JSON/JSONC object member
// while preserving unrelated bytes. If the key is absent, raw is returned.
func RemoveTopLevelJSONCValue(raw []byte, key string) []byte {
	content := string(raw)
	nameStart, valueEnd, ok := topLevelJSONCPropertyRange(content, key)
	if !ok {
		return raw
	}
	start := nameStart
	for start > 0 && (content[start-1] == ' ' || content[start-1] == '\t') {
		start--
	}
	if lineStart := strings.LastIndex(content[:start], "\n") + 1; strings.TrimSpace(content[lineStart:start]) == "" {
		start = lineStart
	}
	end := valueEnd
	for end < len(content) && isJSONWhitespace(content[end]) {
		end++
	}
	if end < len(content) && content[end] == ',' {
		end++
		if end < len(content) && content[end] == '\n' {
			end++
		}
		return []byte(content[:start] + content[end:])
	}
	comma := start - 1
	for comma >= 0 && isJSONWhitespace(content[comma]) {
		comma--
	}
	if comma >= 0 && content[comma] == ',' {
		start = comma
	}
	return []byte(content[:start] + content[end:])
}

// RemoveJSONCObjectMember retira parent.member de un documento JSON/JSONC y conserva
// el texto del resto de miembros de primer nivel, comentarios incluidos. Si parent
// queda vacío, lo retira también. Un miembro ausente devuelve raw sin cambios; un
// documento ilegible o con parent duplicado es un error y raw no se toca.
func RemoveJSONCObjectMember(raw []byte, parent, member string) ([]byte, bool, error) {
	root, err := unmarshalJSONObject(raw)
	if err != nil {
		return raw, false, err
	}
	container, ok := root[parent].(map[string]any)
	if !ok {
		return raw, false, nil
	}
	if _, declared := container[member]; !declared {
		return raw, false, nil
	}
	if topLevelJSONCKeyCount(string(raw), parent) > 1 {
		return raw, false, fmt.Errorf("refuse to edit jsonc with duplicate top-level key %q", parent)
	}
	delete(container, member)
	if len(container) == 0 {
		return RemoveTopLevelJSONCValue(raw, parent), true, nil
	}
	encoded, err := MarshalJSONPreservingPermissions(raw, root)
	if err != nil {
		return raw, false, err
	}
	var members map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &members); err != nil {
		return raw, false, err
	}
	updated := upsertTopLevelJSONCValue(string(raw), parent, string(members[parent]))
	if !strings.HasSuffix(updated, "\n") {
		updated += "\n"
	}
	return []byte(updated), true, nil
}

func topLevelJSONCPropertyRange(content, key string) (int, int, bool) {
	nameStart, _, end, ok := topLevelJSONCPropertyValueRange(content, key)
	if ok {
		return nameStart, end, true
	}
	return 0, 0, false
}

func topLevelJSONCObjectEnd(content string) int {
	inString, escaped, lineComment, blockComment := false, false, false, false
	depth := 0
	for i := 0; i < len(content); i++ {
		ch := content[i]
		if lineComment {
			if ch == '\n' {
				lineComment = false
			}
			continue
		}
		if blockComment {
			if ch == '*' && i+1 < len(content) && content[i+1] == '/' {
				blockComment = false
				i++
			}
			continue
		}
		if inString {
			if escaped {
				escaped = false
				continue
			}
			if ch == '\\' {
				escaped = true
				continue
			}
			if ch == '"' {
				inString = false
			}
			continue
		}
		if ch == '/' && i+1 < len(content) {
			if content[i+1] == '/' {
				lineComment = true
				i++
				continue
			}
			if content[i+1] == '*' {
				blockComment = true
				i++
				continue
			}
		}
		if ch == '"' {
			inString = true
			continue
		}
		if ch == '{' || ch == '[' {
			depth++
			continue
		}
		if ch == '}' || ch == ']' {
			depth--
			if depth == 0 && ch == '}' {
				return i
			}
		}
	}
	return -1
}

func addCommaBeforeTrailingLineComment(content string) string {
	commentStart := trailingLineCommentStart(content)
	if commentStart < 0 {
		return content
	}
	left := strings.TrimRight(content[:commentStart], " \t")
	if strings.HasSuffix(left, ",") {
		return content
	}
	return left + "," + content[len(left):]
}

func trailingLineCommentStart(content string) int {
	inString, escaped, lineComment, blockComment := false, false, false, false
	commentStart := -1
	for i := 0; i < len(content); i++ {
		ch := content[i]
		if lineComment {
			if ch == '\n' {
				lineComment = false
				commentStart = -1
			}
			continue
		}
		if blockComment {
			if ch == '*' && i+1 < len(content) && content[i+1] == '/' {
				blockComment = false
				i++
			}
			continue
		}
		if inString {
			if escaped {
				escaped = false
				continue
			}
			if ch == '\\' {
				escaped = true
				continue
			}
			if ch == '"' {
				inString = false
			}
			continue
		}
		if ch == '/' && i+1 < len(content) {
			if content[i+1] == '/' {
				lineComment = true
				commentStart = i
				i++
				continue
			}
			if content[i+1] == '*' {
				blockComment = true
				i++
				continue
			}
		}
		if ch == '"' {
			inString = true
		}
	}
	return commentStart
}

func topLevelJSONCValueRange(content, key string) (int, int, bool) {
	_, start, end, ok := topLevelJSONCPropertyValueRange(content, key)
	return start, end, ok
}

func topLevelJSONCPropertyValueRange(content, key string) (int, int, int, bool) {
	target := strconvQuote(key)
	inString, escaped, lineComment, blockComment := false, false, false, false
	depth := 0
	for i := 0; i < len(content); i++ {
		ch := content[i]
		if lineComment {
			if ch == '\n' {
				lineComment = false
			}
			continue
		}
		if blockComment {
			if ch == '*' && i+1 < len(content) && content[i+1] == '/' {
				blockComment = false
				i++
			}
			continue
		}
		if inString {
			if escaped {
				escaped = false
				continue
			}
			if ch == '\\' {
				escaped = true
				continue
			}
			if ch == '"' {
				inString = false
			}
			continue
		}
		if ch == '/' && i+1 < len(content) {
			if content[i+1] == '/' {
				lineComment = true
				i++
				continue
			}
			if content[i+1] == '*' {
				blockComment = true
				i++
				continue
			}
		}
		if ch == '"' {
			if depth == 1 && strings.HasPrefix(content[i:], target) {
				j := i + len(target)
				j = scanJSONCWhitespaceAndComments(content, j)
				if j < len(content) && content[j] == ':' {
					start := j + 1
					for start < len(content) && isJSONWhitespace(content[start]) {
						start++
					}
					end := scanJSONCValueEnd(content, start)
					return i, start, end, true
				}
			}
			inString = true
			continue
		}
		if ch == '{' || ch == '[' {
			depth++
		} else if ch == '}' || ch == ']' {
			depth--
		}
	}
	return 0, 0, 0, false
}

func scanJSONCWhitespaceAndComments(content string, i int) int {
	for i < len(content) {
		if isJSONWhitespace(content[i]) {
			i++
			continue
		}
		if content[i] == '/' && i+1 < len(content) {
			switch content[i+1] {
			case '/':
				i += 2
				for i < len(content) && content[i] != '\n' {
					i++
				}
				continue
			case '*':
				i += 2
				for i+1 < len(content) && !(content[i] == '*' && content[i+1] == '/') {
					i++
				}
				if i+1 < len(content) {
					i += 2
				}
				continue
			}
		}
		return i
	}
	return i
}

func scanJSONCValueEnd(content string, start int) int {
	inString, escaped, lineComment, blockComment := false, false, false, false
	depth := 0
	for i := start; i < len(content); i++ {
		ch := content[i]
		if lineComment {
			if ch == '\n' {
				lineComment = false
			}
			continue
		}
		if blockComment {
			if ch == '*' && i+1 < len(content) && content[i+1] == '/' {
				blockComment = false
				i++
			}
			continue
		}
		if inString {
			if escaped {
				escaped = false
				continue
			}
			if ch == '\\' {
				escaped = true
				continue
			}
			if ch == '"' {
				inString = false
			}
			continue
		}
		if ch == '/' && i+1 < len(content) {
			if content[i+1] == '/' {
				lineComment = true
				i++
				continue
			}
			if content[i+1] == '*' {
				blockComment = true
				i++
				continue
			}
		}
		if ch == '"' {
			inString = true
			continue
		}
		if ch == '{' || ch == '[' {
			depth++
			continue
		}
		if ch == '}' || ch == ']' {
			if depth == 0 {
				return trimTrailingJSONWhitespace(content, start, i)
			}
			depth--
			continue
		}
		if depth == 0 && ch == ',' {
			return trimTrailingJSONWhitespace(content, start, i)
		}
	}
	return trimTrailingJSONWhitespace(content, start, len(content))
}

func valueIndent(content string, start int) string {
	lineStart := strings.LastIndex(content[:start], "\n") + 1
	indent := content[lineStart:start]
	return indent[:len(indent)-len(strings.TrimLeft(indent, " \t"))]
}

func indentJSONCValue(value, indent string) string {
	return strings.ReplaceAll(value, "\n", "\n"+indent)
}

func isJSONWhitespace(ch byte) bool { return ch == ' ' || ch == '\t' || ch == '\r' || ch == '\n' }

func trimTrailingJSONWhitespace(content string, start, end int) int {
	for end > start && isJSONWhitespace(content[end-1]) {
		end--
	}
	return end
}

func strconvQuote(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}
