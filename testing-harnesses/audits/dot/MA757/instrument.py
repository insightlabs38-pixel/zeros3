from pathlib import Path
s=Path("ma754/source/zeros3.go").read_text()
a=s.index("func (s *Store) decodeStoredSnapshotMode(")
b=s.index("func (s *Store) publishSnapshot(",a)
part=s[a:b]
old="\trows, _, err := walkMetadataTree(i.root,"
assert part.count(old)==1
part=part.replace(old,"\tvar ma757Buffer bytes.Buffer\n"+old)
old='\t\treturn readBoundedFile(filepath.Join(dir, hex.EncodeToString(sum[:])), metaPageLimit)'
assert part.count(old)==1
part=part.replace(old,'''		path:=filepath.Join(dir,hex.EncodeToString(sum[:]))
		if !ma757Reuse {return readBoundedFile(path,metaPageLimit)}
		f,e:=os.Open(path)
		if e!=nil{return nil,e}
		defer f.Close()
		ma757Buffer.Reset()
		_,e=ma757Buffer.ReadFrom(io.LimitReader(f,metaPageLimit+1))
		return ma757Buffer.Bytes(),e''')
s=s[:a]+"var ma757Reuse bool\n\n"+part+s[b:]
Path("ma757/source/zeros3.go").write_text(s)
s=Path("ma753/source/ma753_test.go").read_text()
a=s.index("func TestMA753PortableDigest");b=s.index("func TestMA753NativeScanSnapshots")
s=(s[:a]+s[b:]).replace("ma753DigestOnly","ma757Reuse").replace("MA753","MA757")
pin="\t\tfor mode := range 2 {"
assert s.count(pin)==1
s=s.replace(pin,'''		if paged {
			dir:=filepath.Join(root,snapshotPagesDir)
			pages,e:=os.ReadDir(dir);mustOK(t,e)
			leaves,branches:=0,0
			for _,f:=range pages{
				raw,e:=os.ReadFile(filepath.Join(dir,f.Name()));mustOK(t,e)
				clone:=bytes.Clone(raw)
				l,old,e:=decodeMetadataPage(raw);mustOK(t,e)
				z,want,e:=decodeMetadataPage(clone);mustOK(t,e)
				if l!=z{t.Fatal("page level")}
				clear(raw)
				if !reflect.DeepEqual(old,want){t.Fatal("decoded data still aliases input bytes")}
				if l==0{leaves++}else{branches++}
			}
			if leaves==0||branches==0{t.Fatal("expected native leaf + branch ownership evidence")}
		}
'''+pin)
Path("ma757/source/ma757_test.go").write_text(s)
