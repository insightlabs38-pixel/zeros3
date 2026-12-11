from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1257/src/zeros3.go').read_text()
i=s.index('func checkRemoteStub(')
j=s.index('// allocatedBytes',i)
g=s[i:j].replace('func checkRemoteStub(path string, body *remoteBody, want packIndexIdentity) error {',
'''func ma1280CheckRemoteStub(path string,body *remoteBody,want packIndexIdentity, original []packEntry) error {''',1)
a='''entries, _, err := readPackLayout(pf, body.side.Size)
	if err != nil {
		return err
	}'''
assert g.count(a)==1
g=g.replace(a,'''var seen uint64
 _,err=scanPackLayout(pf,body.side.Size,nil,nil,func(i uint64,e *packEntry)error{
   if i>=uint64(len(original)) || *e!=original[i]{
     return fmt.Errorf("remote: staged row %d differs from validated original",i)
   }
   seen++
   return nil
 })
 if err!=nil{return err}
 if seen!=uint64(len(original)){return fmt.Errorf("remote: staged inventory size differs")}''')
g=g.replace('if len(entries) > 0 {\n\t\te := entries[0]','if len(original)>0{\n e:=original[0]')
assert 'e:=original[0]' in g
t=(p/'fixture.go.txt').read_text().replace('// INSERT CHECKER HERE',g)
(p/'src/ma1280_test.go').write_text(t)
(p/'src/zeros3.go').write_text(s)
