from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent
s=(q/'ma1378/src/zeros3.go').read_text()
a=s.index('func (s *Store) ListObjectsV2(')
b=s.index('// =============================================================================',a)
old=s[a:b]
new=old
x='''end := nsPrefixEnd(group)
			if end == "" {
				return page, nil
			}
			from = nsKey(bucket, end)'''
assert new.count(x)==1
new=new.replace(x,'''end := listKeyAfterPrefix(bucket,group)
 if end==""{return page,nil}
 from=end''')
x='end := nsPrefixEnd(lastGroup)'
assert new.count(x)==1
new=new.replace(x,'end := listKeyAfterPrefix(bucket,lastGroup)')
assert new.count('view.seek(nsKey(bucket, end))')==1
new=new.replace('view.seek(nsKey(bucket, end))','view.seek(end)')
helper='''// listKeyAfterPrefix computes the same delimiter seek bound as
// nsKey(bucket, nsPrefixEnd(prefix)) but builds only the final owned key.
func listKeyAfterPrefix(bucket,prefix string)string {
 for i:=len(prefix)-1;i>=0;i--{
   if prefix[i]!=0xff{
     return bucket+"\\x00"+prefix[:i]+string([]byte{prefix[i]+1})
   }
 }
 return ""
}

'''
(p/'src/zeros3.go').write_text(s[:a]+helper+new+s[b:])
(p/'src/ma1385_baseline_test.go').write_text('package main\nimport "bytes"\n'+old.replace(' ListObjectsV2(', ' listMA1385Baseline(',1))
t=(q/'ma1378/src/ma1378_cursor_copy_linux_test.go').read_text().replace('MA1378','MA1385').replace('ma1378','ma1385')
t+='''
func TestMA1385BoundIdentity(t *testing.T){
  for _,prefix:=range []string{"", "/", "bucket/", "a\\xff\\xff", "\\xff\\xff", "文/"}{
    want:=nsPrefixEnd(prefix)
    if want!=""{want=nsKey("b",want)}
    if got:=listKeyAfterPrefix("b",prefix);got!=want {t.Fatal("next bound differs",prefix,got,want)}
  }
}
'''
(p/'src/ma1385_cursor_copy_linux_test.go').write_text(t)
