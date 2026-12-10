from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma879/pristine/zeros3.go').read_text()
a=s.index('type repGTzreader struct {')
b=s.index('// InflateTo streams',a)
r=s[a:b]
def f(old,new):
 global r
 assert r.count(old)==1,old
 r=r.replace(old,new,1)
f('crc  uint32 // CRC-32 over the header bytes given to reset plus every consumed byte','crc  uint32 // CRC-32 over the header bytes given to reset plus every consumed byte\n inflater io.ReadCloser\n checksum interface{repGThashAdler;Reset()}')
f('fr := flate.NewReader(z)\n\tdefer fr.Close()\n\tsink := &repGTadlerSink{h: adler32.New()}', '''var fr io.ReadCloser
 mode:=ma937Mode.Load()
 if mode&1==0 {
  fr=flate.NewReader(z)
 } else {
  if z.inflater==nil {z.inflater=flate.NewReader(z)} else {
   if err:=z.inflater.(flate.Resetter).Reset(z,nil);err!=nil{return 0,repGTcorrupt("inflate reset: %v",err)}
  }
  fr=z.inflater
 }
 defer fr.Close()
 var checksum repGThashAdler
 if mode&2==0 {checksum=adler32.New()}else{
  if z.checksum==nil {z.checksum=adler32.New()}else{z.checksum.Reset()}
  checksum=z.checksum
 }
 sink:=&repGTadlerSink{h:checksum}''')
(p/'src/zeros3.go').write_text(s[:a]+r+s[b:])
