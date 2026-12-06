from pathlib import Path
p=Path("token/zeros3.go");s=p.read_text()
x="func encodeContinuationToken(lastKey string) string {\n\treturn"
assert s.count(x)==1
s=s.replace(x,"""var ma215Token int

func encodeContinuationToken(lastKey string) string {
	if ma215Token == 2 && len(lastKey) <= 128-len(continuationTokenVersion) {
		var raw [128]byte
		var encoded [172]byte
		b := append(raw[:0], continuationTokenVersion...)
		b = append(b,lastKey...)
		out := encoded[:base64.RawURLEncoding.EncodedLen(len(b))]
		base64.RawURLEncoding.Encode(out,b)
		return string(out)
	}
	return""",1)
a=s.index("func (srv *Server) handleListObjectsV2(")
b=s.index("// =============================================================================",a)
f=s[a:b]
x="""if page.truncated {
		result.NextContinuationToken = encodeContinuationToken(page.lastConsumedKey)
	}"""
assert f.count(x)==2
i=f.rfind(x)
f=f[:i]+f[i:].replace("if page.truncated","if ma215Token == 0 && page.truncated",1)
p.write_text(s[:a]+f+s[b:])
p=Path("token/ma215_test.go");s=p.read_text()
a=s.index("type mode struct")
b=s.index("const runs",a)
s=s[:a]+'''modes := []int{0,1,2}
	'''+s[b:]
s=s.replace('lr141Slots, lr141Adaptive, ma215Cap = m.slot, true, m.cap','ma215Token=m')
s=s.replace("slot=%d cap=%v","token=%d").replace("m.slot, m.cap, rep", "m, rep").replace("func TestMA215SignedListOwnership","func TestMA215SignedCursorWork")
p.write_text(s)
