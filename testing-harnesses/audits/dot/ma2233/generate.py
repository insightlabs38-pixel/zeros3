from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1])
subprocess.run([sys.executable,'ma2230/generate.py',str(p)],check=True)
s=p.read_text()
a=s.index('func buildRemoteReadIndex(');z=s.index('// parseRemoteReadIndex validates',a);q=s[a:z]
old='''tbl := make([]byte, packBlockHeader+n*packBlockEntry)
			if len(tbl) > int(e.stored) {
				return nil, fmt.Errorf("remote: pack %s record %x has a truncated block table", id, e.sha[:6])
			}'''
assert q.count(old)==1
q=q.replace(old,'''tableBytes := packBlockHeader+n*packBlockEntry
   if tableBytes>int(e.stored){
    return nil,fmt.Errorf("remote: pack %s record %x has a truncated block table",id,e.sha[:6])
   }
   data = slices.Grow(data,tableBytes)[:len(data)+tableBytes]
   tbl := data[start:]''')
old='data = append(data, tbl...)'
assert q.count(old)==1
q=q.replace(old,'')
old='''rec := make([]byte, e.stored)
			if _, err := f.ReadAt(rec, int64(e.off)); err != nil {
				return nil, err
			}
			data = append(data, rec...)'''
assert q.count(old)==1
q=q.replace(old,'''n:=int(e.stored)
   data=slices.Grow(data,n)[:len(data)+n]
   if _,err:=f.ReadAt(data[start:],int64(e.off));err!=nil{return nil,err}''')
p.write_text(s[:a]+q+s[z:])
