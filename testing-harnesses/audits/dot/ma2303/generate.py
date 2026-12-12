from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (b *packBuilder) Finish(');z=s.index('\n// Abort closes',a);q=s[a:z]
x=q.index('\tindex := make(');y=q.index('\n\tif err := b.w.Flush()',x)
old=q[x:y]
assert 'putPackIndexEntry' in old
q=q[:x]+''' var crc uint32
 if ma2303Batched.Load() && len(b.entries)>=256 {
  const entriesPerBlock=128
  var block [entriesPerBlock*packIndexEntrySize]byte
  for start:=0;start<len(b.entries);start+=entriesPerBlock{
   n:=min(entriesPerBlock,len(b.entries)-start)
   index:=block[:n*packIndexEntrySize]
   for i,e:=range b.entries[start:start+n]{
    putPackIndexEntry(index[i*packIndexEntrySize:],e)
   }
   crc=crc32.Update(crc,packCRC,index)
   b.w.Write(index)
  }
 }else{
'''+old+'''
 crc=crc32.Checksum(index,packCRC)
 }'''+q[y:]
q=q.replace('b.off, bodySHA, crc32.Checksum(index, packCRC), b.v2','b.off, bodySHA, crc, b.v2')
p.write_text(s[:a]+'var ma2303Batched atomic.Bool\n'+q+s[z:])
