from pathlib import Path
p=Path("exact/zeros3.go")
s=p.read_text()
a=s.index("func encodeContinuationToken(")
b=s.index("// decodeContinuationToken",a)
t=s[a:b]
old="return base64.RawURLEncoding.EncodeToString([]byte(continuationTokenVersion + lastKey))"
assert t.count(old)==1
t=t.replace(old,"""const shortInput = 128
	if len(lastKey) <= shortInput-len(continuationTokenVersion) {
		var source [shortInput]byte
		var encoded [172]byte
		raw := append(source[:0], continuationTokenVersion...)
		raw = append(raw, lastKey...)
		out := encoded[:base64.RawURLEncoding.EncodedLen(len(raw))]
		base64.RawURLEncoding.Encode(out, raw)
		return string(out)
	}
	"""+old)
s=s[:a]+t+s[b:]
a=s.index("func (srv *Server) handleListObjectsV2(")
b=s.index("// =============================================================================",a)
t=s[a:b]
x="""	if page.truncated {
		result.NextContinuationToken = encodeContinuationToken(page.lastConsumedKey)
	}
"""
assert t.count(x)==2
i=t.rfind(x)
t=t[:i]+t[i+len(x):]
p.write_text(s[:a]+t+s[b:])
