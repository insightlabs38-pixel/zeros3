from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func buildRemoteReadIndex(');z=s.index('// parseRemoteReadIndex validates',a);q=s[a:z]
x=q.index('cited := map[[32]byte]bool{}')
y=q.index('\n\tvar data, buf []byte',x)
q=q[:x]+'''cited := map[[32]byte]bool{}
 // A dictionary-free pack does not need a block-header prepass. Otherwise
 // the same header read can supply the block count used to copy the table.
 var blockCounts []uint16
 for _,e:=range entries{
  if e.codec==packCodecDict||e.codec==packCodecNativeDict{
   blockCounts=make([]uint16,len(entries))
   break
  }
 }
 if blockCounts!=nil{
  for i,e:=range entries{
   if isBlockedCodec(e.codec)&&e.stored>=packBlockHeader{
    var bh [packBlockHeader]byte
    if _,err:=f.ReadAt(bh[:],int64(e.off));err!=nil{return nil,err}
    cited[[32]byte(bh[4:36])]=true
    blockCounts[i]=binary.LittleEndian.Uint16(bh[2:4])
   }
  }
 }'''+q[y:]
old='''count := 0
	for _, e := range entries {'''
assert q.count(old)==1
q=q.replace(old,'''count := 0
 for i,e := range entries {''')
old='''var bh [packBlockHeader]byte
			if _, err := f.ReadAt(bh[:], int64(e.off)); err != nil {
				return nil, err
			}
			n := int(binary.LittleEndian.Uint16(bh[2:4]))'''
assert q.count(old)==1
q=q.replace(old,'''var n int
   if blockCounts!=nil&&e.stored>=packBlockHeader{
    n=int(blockCounts[i])
   }else{
    var bh [packBlockHeader]byte
    if _,err:=f.ReadAt(bh[:],int64(e.off));err!=nil{return nil,err}
    n=int(binary.LittleEndian.Uint16(bh[2:4]))
   }''')
p.write_text(s[:a]+q+s[z:])
