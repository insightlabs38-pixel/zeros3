from pathlib import Path
p=Path("ma747/source/zeros3.go")
s=p.read_text()
a=s.index("func (r *graphSnapRoot) id()")
b=s.index("// graphSnapPrint fingerprints",a)
part=s[a:b]
old="return string(nsAppendUUID(nil, r.uuid[:]))"
assert part.count(old)==1
part=part.replace(old,'''if ma747Stack {
		var b [36]byte
		return string(nsAppendUUID(b[:0],r.uuid[:]))
	}
	'''+old)
old="ok && string(nsAppendUUID(nil, u[:])) == e.ManifestUUID"
assert part.count(old)==1
part=part.replace(old,"ok && (ma747Omit || string(nsAppendUUID(nil, u[:])) == e.ManifestUUID)")
p.write_text(s[:a]+"var ma747Omit,ma747Stack bool\n\n"+part+s[b:])
