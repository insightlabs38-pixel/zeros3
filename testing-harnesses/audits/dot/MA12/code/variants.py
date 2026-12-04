from pathlib import Path
import sys
p=Path("zeros3.go")
s=p.read_text()
def edit(a,b):
    global s
    assert s.count(a)==1,a
    s=s.replace(a,b)
v=sys.argv[1]
if v=="pruneorder":
    edit("""	sorted := append([]*historyVersionEntry(nil), entries...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].seq < sorted[j].seq })
	eligible := len(sorted)
	if keepLast != nil {
		eligible = max(0, len(sorted)-*keepLast)
	}
	var out []*historyVersionEntry""","""	sorted := entries
	for i := 1; i < len(entries); i++ {
		if entries[i-1].seq >= entries[i].seq {
			// Preserve the existing ordering behavior even for tied input.
			sorted = slices.Clone(entries)
			sort.Slice(sorted, func(i, j int) bool { return sorted[i].seq < sorted[j].seq })
			break
		}
	}
	eligible := len(sorted)
	if keepLast != nil {
		eligible = max(0, len(sorted)-*keepLast)
	}
	if eligible == 0 {
		return nil
	}
	if cutoff == nil {
		return slices.Clone(sorted[:eligible])
	}
	var out []*historyVersionEntry""")
elif v=="list":
    a=s.index("func (s *Store) ListObjectsV2(")
    b=s.index("\n// =============================================================================",a)
    q=s[a:b]
    items=[
       ("var lastGroup, last []byte","var lastGroup, last string"),
       ("bytes.Equal(cp, lastGroup)","string(cp) == lastGroup"),
       ("nsPrefixEnd(string(cp))","nsPrefixEnd(lastGroup)"),
       ("page.commonPrefixes = append(page.commonPrefixes, string(cp))\n\t\t\t\tlastGroup = append(lastGroup[:0], cp...)","lastGroup = string(cp)\n\t\t\t\tpage.commonPrefixes = append(page.commonPrefixes, lastGroup)"),
       ("last = append(last[:0], cp...)","last = lastGroup"),
       ("last = append(last[:0], key...)","last = k"),
       ("page.lastConsumedKey = string(last)","page.lastConsumedKey = last")]
    for x,y in items:
        assert q.count(x)==1,x
        q=q.replace(x,y)
    s=s[:a]+q+s[b:]
elif v=="escape":
    edit("""func sigv4EncodeBytes(raw []byte) string {
	var sb strings.Builder
	for _, b := range raw {
		if isUnreservedByte(b) {
			sb.WriteByte(b)
		} else {
			fmt.Fprintf(&sb, "%%%02X", b)
		}
	}
	return sb.String()
}""","""func sigv4EncodeBytes(raw []byte) string {
	n := len(raw)
	for _, b := range raw {
		if !isUnreservedByte(b) {
			n += 2
		}
	}
	if n == len(raw) {
		return string(raw)
	}
	const upperHex = "0123456789ABCDEF"
	var sb strings.Builder
	sb.Grow(n)
	for _, b := range raw {
		if isUnreservedByte(b) {
			sb.WriteByte(b)
		} else {
			sb.WriteByte('%')
			sb.WriteByte(upperHex[b>>4])
			sb.WriteByte(upperHex[b&15])
		}
	}
	return sb.String()
}""")
elif v=="query":
    edit("""	out := make([]string, len(pairs))
	for i, p := range pairs {
		out[i] = p.k + "=" + p.v
	}
	return strings.Join(out, "&"), nil""","""	if len(pairs) == 0 {
		return "", nil
	}
	n := len(pairs)-1
	for _, p := range pairs {
		n += len(p.k)+1+len(p.v)
	}
	var out strings.Builder
	out.Grow(n)
	for i, p := range pairs {
		if i != 0 {
			out.WriteByte('&')
		}
		out.WriteString(p.k)
		out.WriteByte('=')
		out.WriteString(p.v)
	}
	return out.String(), nil""")
elif v=="whitespace":
    edit("""func collapseWhitespace(s string) string {
	var sb strings.Builder""","""func collapseWhitespace(s string) string {
	// Preserve the existing replacement-rune behavior on fallback input.
	if strings.IndexByte(s, '\\t') < 0 && !strings.Contains(s, "  ") && utf8.ValidString(s) {
		return s
	}
	var sb strings.Builder""")
else: raise ValueError(v)
p.write_text(s)
