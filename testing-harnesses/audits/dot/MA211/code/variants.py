from pathlib import Path

s=Path("base/zeros3.go").read_text()
a=s.index("func (s *Store) nsWriteGeneration(")
b=s.index("// ---- generation file: reader",a)
f=s[a:b]

def bounded(f,n):
    orig="bw: bufio.NewWriterSize(f, journalReadBuffer)"
    assert f.count(orig)==1
    return f.replace(orig,f"bw: bufio.NewWriterSize(f, {n}<<10)")

def lazy(f):
    init="	dict := newNSDict(baseStrs)"
    assert f.count(init)==1
    f=f.replace(init,"""	var dict *nsDict
	writeDict := func() *nsDict {
		if dict == nil {
			dict = newNSDict(baseStrs)
		}
		return dict
	}""")
    f=f.replace("dict.appendObject(", "writeDict().appendObject(").replace("dict.appendHistory(", "writeDict().appendHistory(")
    end="	meta.Obj, meta.Hist, meta.Strings = ow.dir, hw.dir, dict.strs"
    assert f.count(end)==1
    old_instance="strs: dict.strs, meta: meta, private: !snap.publish"
    assert f.count(old_instance)==1
    f=f.replace(old_instance,"strs: meta.Strings, meta: meta, private: !snap.publish")
    return f.replace(end,"""	meta.Obj, meta.Hist, meta.Strings = ow.dir, hw.dir, baseStrs
	if dict != nil {
		meta.Strings = dict.strs
	}""")

for name,text in [("small",bounded(f,64)),("mid",bounded(f,256)),("lazy",lazy(f)),("both",bounded(lazy(f),64))]:
    Path(name,"zeros3.go").write_text(s[:a]+text+s[b:])
