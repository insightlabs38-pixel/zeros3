from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1])
subprocess.run([sys.executable,"ma1686/generate.py",str(p)],check=True)
s=p.read_text()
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
a=s.index('func (s *Store) ma1686CurrentSteps');b=s.index('func (s *Store) reachabilityScanOpts(',a)
q=s[a:b];o='''	for v.next(){
		e,err:=v.value()
		if err!=nil{return nil,s.nsFailed(err)}'''
assert q.count(o)==1
n='''	var row objectEntry
	for v.next(){
		var e *objectEntry
		if ma1694Stack && v.from<0 {
			err=v.base.t.g.decodeObjectInto(v.payload,&row)
			e=&row
		}else{
			e,err=v.value()
		}
		if err!=nil{return nil,s.nsFailed(err)}'''
s=s[:a]+'var ma1694Stack bool\n\n'+q.replace(o,n)+s[b:]
p.write_text(s)
