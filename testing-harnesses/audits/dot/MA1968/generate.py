from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
needle='// readBundle fully parses and verifies one bundle'
helper='''// bundlePayloadScratch is private to one validated bundle walk. Allocate
// only after seeing a body record, so a delta with only base references
// needs neither buffer. Raw records never need an inflate buffer.
type bundlePayloadScratch struct{payload,decoded []byte}

func(x *bundlePayloadScratch) read(r io.Reader, bound uint32, codec byte, stored,logical uint32,sum [32]byte)([]byte,error){
 if x.payload==nil{x.payload=make([]byte,bound)}
 if _,err:=io.ReadFull(r,x.payload[:stored]);err!=nil{
  if err==io.EOF||err==io.ErrUnexpectedEOF{return nil,bundleErr("truncated chunk %x payload",sum)}
  return nil,err
 }
 if codec!=bundleCodecRaw&&x.decoded==nil{x.decoded=make([]byte,bound)}
 data,err:=decodePackPayload(codec,x.payload[:stored],logical,sum,x.decoded)
 if err!=nil{return nil,bundleErr("%v",err)}
 return data,nil
}

'''
assert s.count(needle)==1
s=s.replace(needle,helper+needle,1)
for start,end in [('func readBundle(', '// inspectBundleHeader'),('func readDeltaBundleWithBase(','\n}')]:
 a=s.index(start)
 b=s.index(end,a)+ (2 if end=='\n}' else 0)
 v=s[a:b]
 old='''var uniqueBytes int64
	for _, c := range plan {
		uniqueBytes += int64(c.length)
	}'''
 assert v.count(old)==1,start
 v=v.replace(old,'''var uniqueBytes int64
 var largest uint32
 for _,c:=range plan{uniqueBytes+=int64(c.length);largest=max(largest,c.length)}''')
 old='''payload := make([]byte, cdcMaxChunkSize)
	decoded := make([]byte, cdcMaxChunkSize)'''
 assert v.count(old)==1
 v=v.replace(old,'var scratch bundlePayloadScratch')
 old='''if err := bundleReadFull(hr, payload[:stored], fmt.Sprintf("chunk %x payload", sum)); err != nil {
			return BundleStats{}, err
		}
		data, err := decodePackPayload(codec, payload[:stored], logical, sum, decoded)
		if err != nil {
			return BundleStats{}, bundleErr("%v", err)
		}'''
 assert v.count(old)==1,start
 v=v.replace(old,'''data,err:=scratch.read(hr,largest,codec,stored,logical,sum)
  if err!=nil{return BundleStats{},err}''')
 s=s[:a]+v+s[b:]
p.write_text(s)
