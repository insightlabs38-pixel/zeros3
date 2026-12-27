from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
changes=[
("if chain.ab.shard == nil {\n\t\traw, err := src.readAt(0, src.size())\n\t\tif err != nil {\n\t\t\treturn err\n\t\t}\n\t\tvar key string", """if chain.ab.shard == nil {
		// Only a cache bound to this immutable source reader may serve a
		// verified decoded unit before reading its encoded bytes again.
		fixed := st.dec != nil && st.decFixed
		var raw []byte
		var err error
		if !fixed {
			if raw, err = src.readAt(0, src.size()); err != nil {
				return err
			}
		}
		var key string"""),
("if elems == nil {\n\t\t\tst.Bytes += int64(len(raw))", """if elems == nil {
			if fixed {
				if raw, err = src.readAt(0, src.size()); err != nil {
					return err
				}
			}
			st.Bytes += int64(len(raw))"""),
("dec     *arrayDecoded\n}", "dec     *arrayDecoded\n\tdecFixed bool // the cache belongs to this fixed source view, not an overlay\n}"),
("type arrayDecoded struct {\n\tm    map[string][]byte", "type arrayDecoded struct {\n\towner *FileTreeReader // immutable source view for an early decoded hit\n\tm    map[string][]byte"),
("st := ArrayReadStats{Shape: s.count, Region: s.String(), dec: f.dec}", "st := ArrayReadStats{Shape: s.count, Region: s.String(), dec: f.dec,\n\t\tdecFixed: f.dec != nil && f.rd != nil && f.dec.owner == f.rd && f.over == nil}"),
("src := &arrayFiles{rd: p.files.rd, dec: &arrayDecoded{m: map[string][]byte{}}}", "src := &arrayFiles{rd: p.files.rd, dec: &arrayDecoded{owner: p.files.rd, m: map[string][]byte{}}}"),
]
for a,b in changes:
 assert s.count(a)==1,(a,s.count(a));s=s.replace(a,b,1)
Path(sys.argv[2]).write_text(s)
