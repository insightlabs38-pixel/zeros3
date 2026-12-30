import pathlib,sys,difflib
p=pathlib.Path(sys.argv[1]);old=p.read_text();s=old
a='''if sha256.Sum256(out) != expected {
		return nil, fmt.Errorf("meshopt filter: exact output identity")
	}'''
b='''if sha256.Sum256(out) != expected {
  if filter!="QUATERNION" || stride!=8 {return nil,fmt.Errorf("meshopt filter: exact output identity")}
  if e:=meshoptQuaternionFloat32(ctx,out,p);e!=nil{return nil,e}
  if sha256.Sum256(out)!=expected{return nil,fmt.Errorf("meshopt filter: exact output identity")}
 }'''
assert s.count(a)==1;s=s.replace(a,b)
s+='\n'+pathlib.Path(__file__).with_name('implementation.go.txt').read_text().strip()+'\n'
pathlib.Path(__file__).with_name(sys.argv[2] if len(sys.argv)>2 else 'native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
