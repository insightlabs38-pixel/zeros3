from pathlib import Path
p=Path(__file__).resolve().parent/'src'/'zeros3.go'
s=p.read_text()
start=s.index('func buildRemoteReadIndex(')
end=s.index('// parseRemoteReadIndex validates',start)
f=s[start:end].replace('func buildRemoteReadIndex(f io.ReaderAt, size int64, id string, objectOffset int64)', 'func ma1577Build(f io.ReaderAt, size int64, id string, objectOffset int64, sizes bool)')
x='cited := map[[32]byte]bool{}\n\tfor _, e := range entries {'
assert f.count(x)==1
f=f.replace(x,'''cited := map[[32]byte]bool{}
	var tableCounts []uint16
	for i, e := range entries {''')
f=f.replace('cited[[32]byte(bh[4:36])] = true','''cited[[32]byte(bh[4:36])] = true
			if sizes {
				if tableCounts==nil { tableCounts=make([]uint16,len(entries)) }
				tableCounts[i]=binary.LittleEndian.Uint16(bh[2:4])
			}''')
f=f.replace('for _, e := range entries {\n\t\tvar kind byte','for i, e := range entries {\n\t\tvar kind byte')
a=f.index('\t\tcase isBlockedCodec(e.codec):')
b=f.index('\t\t\tkind = remoteReadTable',a)
f=f[:a]+'''		case isBlockedCodec(e.codec):
			var n int
			if sizes && e.stored>=packBlockHeader {
				n=int(tableCounts[i])
			} else {
				var bh [packBlockHeader]byte
				if _,err:=f.ReadAt(bh[:],int64(e.off));err!=nil{return nil,err}
				n=int(binary.LittleEndian.Uint16(bh[2:4]))
			}
			nb:=packBlockHeader+n*packBlockEntry
			if nb > int(e.stored) {
				return nil, fmt.Errorf("remote: pack %s record %x has a truncated block table", id, e.sha[:6])
			}
			data=slices.Grow(data,nb)[:len(data)+nb]
			tbl:=data[start:]
			if _,err:=f.ReadAt(tbl,int64(e.off));err!=nil{return nil,err}
			if _,err:=parsePackBlocksCodec(e.codec,tbl,int(e.stored),e.logical);err!=nil {
				return nil, fmt.Errorf("remote: pack %s record %x: %w", id, e.sha[:6], err)
			}
'''+f[b:]
x='''			rec := make([]byte, e.stored)
			if _, err := f.ReadAt(rec, int64(e.off)); err != nil {
				return nil, err
			}
			data = append(data, rec...)'''
assert f.count(x)==1
f=f.replace(x,'''			data=slices.Grow(data,int(e.stored))[:len(data)+int(e.stored)]
			if _,err:=f.ReadAt(data[start:],int64(e.off));err!=nil{return nil,err}''')
p.write_text(s[:end]+f+s[end:])
