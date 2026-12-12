from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('type ingestOptions struct');b=s.index('func (o ingestOptions) directPack()',a)
r=s[a:b]; assert r.count('size int64')==1
r=r.replace('size int64','ma1785UnknownPack bool // test-only bounded streaming probe\n size int64',1);s=s[:a]+r+s[b:]
a=s.index('func (s *Store) ingestStream('); b=s.index('case s.packFor(opt):',a)
q='''case s.packFor(opt) || opt.ma1785UnknownPack:
  size:=opt.size
  if opt.ma1785UnknownPack{size=ma1785Threshold}
  pack := s.newPackSink(size)'''
assert s[b:].startswith('case s.packFor(opt):\n\t\tpack := s.newPackSink(opt.size)')
s=s[:b]+s[b:].replace('case s.packFor(opt):\n\t\tpack := s.newPackSink(opt.size)',q,1)
a=s.index('func (srv *Server) ingestRequestBody('); b=s.index('// writeRequestError ',a)
r=s[a:b]
old='opt := ingestOptions{size: r.ContentLength, overlapFlush: overlap}'
assert r.count(old)==1
r=r.replace(old,old+'''
 if ma1785Probe && !part && r.ContentLength < 0 && srv.store.packFor(ingestOptions{size:ma1785Threshold}) {
  prefix:=bufio.NewReaderSize(body,ma1785Threshold)
  first,e:=prefix.Peek(ma1785Threshold)
  if e==nil{
   opt.ma1785UnknownPack=true
   body=prefix
  }else if e==io.EOF{
   body=bytes.NewReader(first)
  }else{return ingestResult{},e}
 }''')
s=s[:a]+r+'''
const ma1785Threshold = 256 << 10
var ma1785Probe bool

'''+s[b:]
p.write_text(s)
