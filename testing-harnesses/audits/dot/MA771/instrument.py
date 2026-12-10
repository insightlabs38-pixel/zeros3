from pathlib import Path
p=Path(__file__).parent/'source'/'zeros3.go';s=p.read_text()
i=s.index('func (g *nsGen) decodeObject(');j=s.index('func (d *nsDict) appendHistory(',i);old=s[i:j]
k=old.index('\tr := nsReader')
body=old[k:].replace('e := &objectEntry{contentType: r.ref()}','*e = objectEntry{contentType: r.ref()}').replace('return nil, r.err','return r.err').replace('return nil, errNSCorrupt','return errNSCorrupt').replace('return e, nil','return nil')
new='''var ma771Slab, ma771Arena bool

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
	if level == 0 && ma771Slab {
		objects = make([]objectEntry,count)
	}''').replace('''			e, err := g.decodeObject(value)
			if err != nil {
				return 0, nil, err
			}
			item.object = e''','''			if ma771Slab {
				e := &objects[i]
				if err := g.decodeObjectInto(value,e); err != nil {return 0,nil,err}
				item.object = e
			} else {
				e, err := g.decodeObject(value)
				if err != nil {return 0,nil,err}
				item.object = e
			}''')
assert new.count('if ma771Slab')==1
s=s[:i]+new+s[j:]

i=s.index('func decodeMetadataPage(');j=s.index('const (\n\tmetadataArchiveName',i)
old=s[i:j]
before='		key := append(bytes.Clone(last[:shared]), r.take(suffix)...)'
after='''		var key []byte
		if ma771Arena {
			raw := r.take(suffix)
			at := len(arena)
			arena = append(arena, last[:shared]...)
			arena = append(arena,raw...)
			key = arena[at:len(arena):len(arena)]
		} else {
			key = append(bytes.Clone(last[:shared]), r.take(suffix)...)
		}'''
assert old.count(before)==1
old=old.replace(before,after).replace('	var last []byte','''	var arena []byte
	if ma771Arena {
		arena=make([]byte, 0, min(len(data),count*48,8192))
	}
	var last []byte''')
s=s[:i]+old+s[j:]
p.unlink();p.write_text(s)
