from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
s=s.replace('var ma1785Probe bool','var ma1786Arm int')
o='if ma1785Probe && !part && r.ContentLength < 0 && srv.store.packFor(ingestOptions{size: ma1785Threshold}) {'
if o not in s:o=o.replace('size: ma1785Threshold','size:ma1785Threshold')
assert s.count(o)==1
s=s.replace(o,'''if ma1786Arm!=0 && !part && r.ContentLength<0 && srv.store.packFor(ingestOptions{size:ma1785Threshold}){
 if ma1786Arm==2{
  opt.ma1785UnknownPack=true
 }else{''')
o='\n\ting, err := srv.store.ingestStream(tap.wrap(body), true, opt)'
assert s.count(o)==1
s=s.replace(o,'\n }'+o)
a=s.index('func (s *Store) ingestStream(');b=s.index('func (s *Store) ingestPipelined',a)
t=s[a:b]
o='c := (*cdcChunker)(nil)'
assert t.count(o)==1
t=t.replace(o,o+'''
 if ma1786Arm==2 && opt.ma1785UnknownPack {
  c=newCDCChunker(r)
  defer c.release()
  if err:=c.ma1786Prefix(ma1785Threshold);err!=nil{return ingestResult{},fmt.Errorf("chunking failed: %w",err)}
  opt.ma1785UnknownPack=c.end>=ma1785Threshold
 }
''')
o='pack := s.newPackSink(size)'
assert t.count(o)==1
t=t.replace(o,o+'''
 if opt.ma1785UnknownPack&&ma1786Arm==2 {pack.ma1786RecordsHint=24}
''')
s=s[:a]+t+s[b:]
a=s.index('type packSink struct {')
s=s[:a]+s[a:].replace('type packSink struct {','type packSink struct {\n ma1786RecordsHint int',1)
a=s.index('func (p *packSink) Put(')
s=s[:a]+s[a:].replace('records := 1024 // a full pack of average CDC chunks','''records := 1024 // a full pack of average CDC chunks
 if p.ma1786RecordsHint>0{records=p.ma1786RecordsHint}''',1)
a=s.index('func (c *cdcChunker) nextView()')
s=s[:a]+'''// Test-only: fill the already allocated reusable chunker buffer, leaving
// its scanner untouched. This reads only a finite prefix and records the
// same terminal conditions as nextView.
func (c *cdcChunker) ma1786Prefix(n int) error {
 for empty:=0;c.end<n&&!c.eof;{
  m,e:=c.r.Read(c.buf[c.end:])
  c.end+=m
  switch{
  case e==io.EOF:c.eof=true
  case e!=nil:return e
  case m>0:empty=0
  case empty==99:return io.ErrNoProgress
  default:empty++
  }
 }
 return nil
}

'''+s[a:]
p.write_text(s)
