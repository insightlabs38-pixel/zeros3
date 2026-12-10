from pathlib import Path
p=Path("ma748/source/zeros3.go")
s=p.read_text()
a="func graphSnapPrint(sn *snapshotDescriptorV1) [32]byte {\n"
assert s.count(a)==1
s=s.replace(a,'''var ma748Size int

func ma748GraphPrint(sn *snapshotDescriptorV1,buf []byte)[32]byte{
	h:=sha256.New()
	n:=0
	w:=func(s string){
		for len(s)>=len(buf)-n {
			k:=copy(buf[n:],s)
			h.Write(buf)
			s=s[k:]
			n=0
		}
		n+=copy(buf[n:],s)
		buf[n]=0
		n++
	}
	w(sn.SnapshotID)
	w(sn.SourceBucket)
	for _,e:=range sn.Entries { w(e.Key);w(e.ManifestUUID);w(e.ManifestSHA256) }
	if n!=0 { h.Write(buf[:n]) }
	return [32]byte(h.Sum(nil))
}

'''+a+'''	switch ma748Size {
	case 256: var b [256]byte; return ma748GraphPrint(sn,b[:])
	case 1024: var b [1024]byte; return ma748GraphPrint(sn,b[:])
	case 4096: var b [4096]byte; return ma748GraphPrint(sn,b[:])
	}
''')
p.write_text(s)
