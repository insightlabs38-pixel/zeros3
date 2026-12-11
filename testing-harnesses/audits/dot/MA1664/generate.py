from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (g *nsGen) decodeObject(');b=s.index('func (d *nsDict) appendHistory',a)
q=s[a:b]
x=q.index('\tr := nsReader')
body=q[x:].replace('e := &objectEntry{contentType: r.ref()}','*e = objectEntry{contentType: r.ref()}').replace('return nil, r.err','return r.err').replace('return nil, errNSCorrupt','return errNSCorrupt').replace('return e, nil','return nil')
s=s[:a]+'''func (g *nsGen) decodeObject(payload []byte) (*objectEntry, error) {
	e := new(objectEntry)
	if err:=g.decodeObjectInto(payload,e);err!=nil {return nil,err}
	return e,nil
}

func (g *nsGen) decodeObjectInto(payload []byte,e *objectEntry) error {
'''+body+s[b:]
a=s.index('func (s *Store) ListObjectsV2(');b=s.index('// 8. AWS SigV4',a)
q=s[a:b]
o='entry, err := view.value()'
assert q.count(o)==1 and 'var lastKey string' in q
q=q.replace('var lastKey string','var lastKey string\n\tvar decoded []objectEntry\n\tvar cursor int')
q=q.replace(o,'''var entry *objectEntry
		var err error
		if ma1663List&4!=0 && n>0 && cursor<n && view.from<0 {
			if decoded==nil {
				decoded=make([]objectEntry,n)
			}
			entry=&decoded[cursor]
			err=view.base.t.g.decodeObjectInto(view.payload,entry)
			cursor++
		} else {
			entry,err=view.value()
		}''')
s=s[:a]+q+s[b:]
p.write_text(s)
