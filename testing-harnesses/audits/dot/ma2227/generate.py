from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func parsePackBlocksCodec(');z=s.index('// decodeBlock decodes',a);q=s[a:z]
sig='func parsePackBlocksCodec(codec byte, stored []byte, storedLen int, logical uint32) (packBlocks, error) {'
assert q.count(sig)==1
q=q.replace(sig,sig+'''
 return ma2227ParsePackBlocks(codec,stored,storedLen,logical,false)
}

func ma2227ParsePackBlocks(codec byte,stored []byte,storedLen int,logical uint32,validateOnly bool)(packBlocks,error){''')
old='b.lens, b.sums, b.offs = make([]uint32, n), make([][32]byte, n), make([]int, n)'
assert q.count(old)==1
q=q.replace(old,'if !validateOnly{'+old+'}')
old='b.lens[i], b.sums[i], b.offs[i] = l, [32]byte(e[4:36]), off'
assert q.count(old)==1
q=q.replace(old,'if !validateOnly{'+old+'}')
s=s[:a]+q+s[z:]
a=s.index('func buildRemoteReadIndex(');z=s.index('// parseRemoteReadIndex validates',a);q=s[a:z]
old='''cited := map[[32]byte]bool{}
	for _, e := range entries {'''
assert q.count(old)==1
q=q.replace(old,'''mode:=ma2227Mode.Load()
 cited:=map[[32]byte]bool{}
 hasDict:=mode&2==0
 if !hasDict{
  for _,e:=range entries{if e.codec==packCodecDict||e.codec==packCodecNativeDict{hasDict=true;break}}
 }
 var blockCounts []uint16
 if hasDict&&mode&2!=0{blockCounts=make([]uint16,len(entries))}
 if hasDict{
 for i,e:=range entries {''')
old='''cited[[32]byte(bh[4:36])] = true
		}
	}
	var data, buf []byte
	count := 0
	for _, e := range entries {'''
assert q.count(old)==1
q=q.replace(old,'''cited[[32]byte(bh[4:36])] = true
   if blockCounts!=nil{blockCounts[i]=binary.LittleEndian.Uint16(bh[2:4])}
  }
 }
 }
 var data,buf []byte
 count:=0
 for i,e:=range entries{''')
old='''var bh [packBlockHeader]byte
			if _, err := f.ReadAt(bh[:], int64(e.off)); err != nil {
				return nil, err
			}
			n := int(binary.LittleEndian.Uint16(bh[2:4]))
			tbl := make([]byte, packBlockHeader+n*packBlockEntry)
			if len(tbl) > int(e.stored) {'''
assert q.count(old)==1
q=q.replace(old,'''var n int
   if blockCounts!=nil&&e.stored>=packBlockHeader{
    n=int(blockCounts[i])
   }else{
    var bh [packBlockHeader]byte
    if _,err:=f.ReadAt(bh[:],int64(e.off));err!=nil{return nil,err}
    n=int(binary.LittleEndian.Uint16(bh[2:4]))
   }
   tableSize:=packBlockHeader+n*packBlockEntry
   var tbl []byte
   if mode&1!=0 {
    data=slices.Grow(data,tableSize)[:len(data)+tableSize]
    tbl=data[start:]
   }else{tbl=make([]byte,tableSize)}
   if len(tbl) > int(e.stored) {''')
q=q.replace('parsePackBlocksCodec(e.codec, tbl, int(e.stored), e.logical)','ma2227ParsePackBlocks(e.codec,tbl,int(e.stored),e.logical,mode&1!=0)')
q=q.replace('data = append(data, tbl...)','if mode&1==0{data=append(data,tbl...)}')
old='''rec := make([]byte, e.stored)
			if _, err := f.ReadAt(rec, int64(e.off)); err != nil {
				return nil, err
			}
			data = append(data, rec...)'''
assert q.count(old)==1
q=q.replace(old,'''var rec []byte
   if mode&1!=0{
    data=slices.Grow(data,int(e.stored))[:len(data)+int(e.stored)]
    rec=data[start:]
   }else{rec=make([]byte,e.stored)}
   if _,err:=f.ReadAt(rec,int64(e.off));err!=nil{return nil,err}
   if mode&1==0{data=append(data,rec...)}''')
p.write_text(s[:a]+'''var ma2227Mode atomic.Int32

'''+q+s[z:])
