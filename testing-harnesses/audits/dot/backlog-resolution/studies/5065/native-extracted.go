package main

import "strings"

func streamPlain(b []byte) bool {
	for _, c := range b {
		if c == '\\' || c == '"' || c >= 0x80 || c < 0x20 {
			return false
		}
	}
	return true
}

// streamMember is the value of the last member called name of the valid JSON value b (nil: none, or b is no object).
// ok is false when a member's name would have to be decoded to be compared.
func streamMember(b []byte, name string) (v []byte, ok bool) {
	if !streamPlain([]byte(name)) {
		return nil, false
	}
	i := streamSpace(b, 0)
	if i >= len(b) || b[i] != '{' {
		return nil, true
	}
	i = streamSpace(b, i+1)
	for i < len(b) && b[i] == '"' {
		end := streamValueEnd(b, i)
		key := b[i+1 : end-1]
		if !streamPlain(key) {
			return nil, false
		}
		i = streamSpace(b, end)
		i = streamSpace(b, i+1) // the colon
		end = streamValueEnd(b, i)
		if string(key) == name {
			v = b[i:end]
		}
		i = streamSpace(b, end)
		if i < len(b) && b[i] == ',' {
			i = streamSpace(b, i+1)
		}
	}
	return v, true
}

func streamSpace(b []byte, i int) int {
	for i < len(b) && (b[i] == ' ' || b[i] == '\t' || b[i] == '\n' || b[i] == '\r') {
		i++
	}
	return i
}

// streamValueEnd is where the valid JSON value that begins at i ends.
func streamValueEnd(b []byte, i int) int {
	switch b[i] {
	case '"':
		for i++; i < len(b); i++ {
			switch b[i] {
			case '\\':
				i++
			case '"':
				return i + 1
			}
		}
		return len(b)
	case '{', '[':
		depth := 0
		for ; i < len(b); i++ {
			switch b[i] {
			case '"':
				i = streamValueEnd(b, i) - 1
			case '{', '[':
				depth++
			case '}', ']':
				if depth--; depth == 0 {
					return i + 1
				}
			}
		}
		return len(b)
	}
	for i < len(b) && !strings.ContainsRune(",}] \t\r\n", rune(b[i])) {
		i++
	}
	return i
}
