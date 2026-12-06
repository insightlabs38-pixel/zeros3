from pathlib import Path
p=Path('strata/zeros3.go')
s=p.read_text()
assert s.count("var ma216Stamp, ma216ETag bool")==1
s=s.replace("var ma216Stamp, ma216ETag bool","var ma216Stamp, ma216ETag bool\nvar ma216Slots bool")
x="""	var haveStamp, haveETag bool
	render := func"""
assert s.count(x)==1
s=s.replace(x,"""	var haveStamp, haveETag bool
	var literals [8]struct{raw,quoted string}
	render := func""",1)
x='if ma216ETag {'
assert s.count(x)==1
s=s.replace(x,"""if ma216Slots {
			key:=obj.entry.etag
			var idx byte
			if len(key)>0 {idx=key[0]^key[len(key)-1]}
			cell:=&literals[idx&7]
			if cell.quoted==""||cell.raw!=key {
				cell.raw,cell.quoted=key,`"`+key+`"`
			}
			quoted=cell.quoted
		} else if ma216ETag {""",1)
p.write_text(s)
p=Path("strata/ma216_test.go");s=p.read_text()
x='unique := os.Getenv("MA216_UNIQUE") == "1"'
assert s.count(x)==1
s=s.replace(x,'shape := os.Getenv("MA216_UNIQUE")',1)
x="""if unique {
				body = []byte(fmt.Sprintf("independent payload %08d sample", i))
			}"""
assert s.count(x)==1
s=s.replace(x,"""switch shape {
			case "1": body = []byte(fmt.Sprintf("independent payload %08d sample", i))
			case "run": body = []byte(fmt.Sprintf("short run payload %08d",i/8))
			case "cycle": body=[]byte(fmt.Sprintf("striped payload %08d",i%8))
			}""",1)
a=s.index("type mode struct")
b=s.index("const runs",a)
s=s[:a]+'''type mode struct{etag,slots bool}
	modes:=[]mode{{false,false},{true,false},{false,true}}
	'''+s[b:]
s=s.replace("ma216Stamp, ma216ETag = m.stamp, m.etag","ma216ETag,ma216Slots=m.etag,m.slots")
s=s.replace("stamp=%v etag=%v","etag=%v slots=%v").replace("m.stamp, m.etag, rep","m.etag,m.slots,rep")
p.write_text(s)
