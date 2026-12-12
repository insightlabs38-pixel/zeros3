from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func readBundle(')
b=s.index('// inspectBundleHeader',a)
v=s[a:b].replace('readBundle(r io.Reader, sink bundleSink)','ma1961ReadBundle(r io.Reader,sink bundleSink,mode int)',1)
old='hr := &bundleHashReader{r: bufio.NewReaderSize(r, 1<<20), h: sha256.New()}'
assert v.count(old)==1
v=v.replace(old,'''readBuffer:=1<<20
 if mode&4!=0{readBuffer=64<<10}
 hr:=&bundleHashReader{r:bufio.NewReaderSize(r,readBuffer),h:sha256.New()}''')
old='''var uniqueBytes int64
	for _, c := range plan {
		uniqueBytes += int64(c.length)
	}'''
assert v.count(old)==1
v=v.replace(old,'''var uniqueBytes int64
 var maxChunk uint32
 for _,c:=range plan{
  uniqueBytes+=int64(c.length)
  maxChunk=max(maxChunk,c.length)
 }''')
old='''payload := make([]byte, cdcMaxChunkSize)
	decoded := make([]byte, cdcMaxChunkSize)'''
assert v.count(old)==1
v=v.replace(old,'''bufferBytes:=cdcMaxChunkSize
 if mode&2!=0{bufferBytes=int(maxChunk)}
 payload:=make([]byte,bufferBytes)
 var decoded []byte
 if mode&2==0{decoded=make([]byte,bufferBytes)}''')
old='''if err := bundleReadFull(hr, payload[:stored], fmt.Sprintf("chunk %x payload", sum)); err != nil {
			return BundleStats{}, err
		}'''
assert v.count(old)==1
v=v.replace(old,'''if mode&1==0{
   if err:=bundleReadFull(hr,payload[:stored],fmt.Sprintf("chunk %x payload",sum));err!=nil{return BundleStats{},err}
  }else if _,err:=io.ReadFull(hr,payload[:stored]);err!=nil{
   if err==io.EOF||err==io.ErrUnexpectedEOF{return BundleStats{},bundleErr("truncated chunk %x payload",sum)}
   return BundleStats{},err
  }
  if mode&2!=0&&decoded==nil&&codec!=bundleCodecRaw{decoded=make([]byte,bufferBytes)}''')
p.write_text(s[:b]+v+s[b:])
