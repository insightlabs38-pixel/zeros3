from pathlib import Path
p=Path(__file__).parent/'source'/'zeros3.go';s=p.read_text()
i=s.index('func (g *nsGen) decodeObject(');j=s.index('func (d *nsDict) appendHistory(',i);old=s[i:j]
k=old.index('\tr := nsReader')
body=old[k:].replace('e := &objectEntry{contentType: r.ref()}','*e = objectEntry{contentType: r.ref()}').replace('return nil, r.err','return r.err').replace('return nil, errNSCorrupt','return errNSCorrupt').replace('return e, nil','return nil')
new='''var ma769Slab, ma769StackCompare bool

func (g *nsGen) decodeObject(payload []byte) (*objectEntry, error) {
	e := new(objectEntry)
	if err := g.decodeObjectInto(payload,e); err != nil {return nil,err}
	return e,nil
}

func (g *nsGen) decodeObjectInto(payload []byte,e *objectEntry) error {
'''+body
s=s[:i]+new+s[j:]
i=s.index('func decodeMetadataPage(');j=s.index('const (\n\tmetadataArchiveName',i);old=s[i:j]
new=old.replace('rows := make([]metadataPageEntry, 0, count)','''rows := make([]metadataPageEntry, 0, count)
	var objects []objectEntry
	if level == 0 && ma769Slab {
		objects = make([]objectEntry,count)
	}''').replace('''			e, err := g.decodeObject(value)
			if err != nil {
				return 0, nil, err
			}
			item.object = e''','''			if ma769Slab {
				e := &objects[i]
				if err := g.decodeObjectInto(value,e); err != nil {return 0,nil,err}
				item.object = e
			} else {
				e, err := g.decodeObject(value)
				if err != nil {return 0,nil,err}
				item.object = e
			}''')
assert new.count('if ma769Slab')==1
s=s[:i]+new+s[j:]
old='''		canonical, err := gen.decodeObject(it.payload)
		if err != nil || *canonical != *entry {
			return errors.New("metadata page row differs from the exact checkpoint")
		}'''
new='''		if ma769StackCompare {
			var canonical objectEntry
			if err := gen.decodeObjectInto(it.payload,&canonical); err != nil || canonical != *entry {
				return errors.New("metadata page row differs from the exact checkpoint")
			}
		} else {
'''+old+'''
		}'''
assert s.count(old)==1
p.unlink();p.write_text(s.replace(old,new))
