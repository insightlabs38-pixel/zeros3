from pathlib import Path
p=Path("work/zeros3.go");s=p.read_text()
a=s.index("func (g *nsGen) decodeObject(payload []byte)")
b=s.index("func (d *nsDict) appendHistory(",a)
f=s[a:b]
x="func (g *nsGen) decodeObject(payload []byte) (*objectEntry, error) {"
assert f.count(x)==1
f=f.replace(x,"func (g *nsGen) decodeObjectInto(payload []byte, e *objectEntry) error {")
f=f.replace("e := &objectEntry{contentType: r.ref()}","e.contentType = r.ref()")
f=f.replace("return nil, r.err","return r.err").replace("return nil, errNSCorrupt","return errNSCorrupt").replace("return e, nil","return nil")
wrapper="""func (g *nsGen) decodeObject(payload []byte) (*objectEntry, error) {
	e := new(objectEntry)
	if err := g.decodeObjectInto(payload, e); err != nil {
		return nil, err
	}
	return e, nil
}

"""
s=s[:a]+wrapper+f+s[b:]
a=s.index("func (s *Store) ListObjectsV2(")
b=s.index("// =============================================================================",a)
f=s[a:b]
x="var lastGroup, last []byte"
assert f.count(x)==1
f=f.replace(x,x+"""
	var slots []objectEntry
	persisted := 0""")
x="""		entry, err := view.value()
		if err != nil {"""
assert f.count(x)==1
f=f.replace(x,"""		var entry *objectEntry
		var err error
		if lr141Slots > 0 && view.from < 0 {
			persisted++
			if !lr141Adaptive || (persisted >= 5 && maxKeys > 8) {
				if len(slots) == 0 {
					remaining := maxKeys - len(page.contents) - len(page.commonPrefixes)
					slots = make([]objectEntry, min(remaining,lr141Slots))
				}
				entry = &slots[0]
				slots = slots[1:]
				err = view.base.t.g.decodeObjectInto(view.payload, entry)
			} else {
				entry, err = view.value()
			}
		} else {
			entry, err = view.value()
		}
		if err != nil {""")
s=s[:a]+"var lr141Slots int\nvar lr141Adaptive bool\n\n"+f+s[b:]
p.write_text(s)
p=Path("work/lab_test.go");s=p.read_text()
s=s.replace("func TestLR140Listing","func TestLR141Listing")
a=s.index("type mode struct")
b=s.index("var cursors",a)
s=s[:a]+'''type mode struct {slots int; adaptive bool}
	modes:=[]mode{{0,false},{8,false},{16,true},{32,false},{32,true}}
	'''+s[b:]
s=s.replace("lr140Threshold, lr140Reuse = 8, false","lr141Slots,lr141Adaptive=0,false")
s=s.replace("lr140Threshold, lr140Reuse = m.threshold, m.reuse","lr141Slots,lr141Adaptive=m.slots,m.adaptive")
s=s.replace("LR140 profile=","LR141 profile=").replace("threshold=%d reuse=%v","slots=%d adaptive=%v").replace("size, m.threshold, m.reuse, rep","size, m.slots, m.adaptive, rep")
p.write_text(s)
