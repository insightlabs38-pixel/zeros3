import pathlib,hashlib,sys
p=pathlib.Path(sys.argv[1]);b=p.read_bytes();assert hashlib.sha1(b'blob '+str(len(b)).encode()+b'\0'+b).hexdigest()=='6f5741f0d18cad7c1c7cc4a8ace186d51525c23b'
s=b.decode();i=s.index('func pqFlatChunk(');j=s.index('\n// ---- files of position deletes',i);x=s[i:j]
def rep(a,b):
 global x
 assert x.count(a)==1,(a[:100],x.count(a));x=x.replace(a,b)
rep('func pqFlatChunk(c *pqFlat, keep func(row int) bool, md *tcFields) ([]byte, *tcFields, error) {','''var pqFlatCodec5040 int64 // test-only independent encoding choice
func pqFlatChunk(c *pqFlat, keep func(row int) bool, md *tcFields) ([]byte, *tcFields, error) {''')
rep('var out []byte','var out []byte\n\tvar packErr error')
rep('body = append(body, vals...)\n\t\th := &tcFields{}','''body = append(body, vals...)
		payload := body
		switch pqFlatCodec5040 {
		case repPQCodecNone:
		case repPQCodecSnappy:
			payload=repSNEncodeFragments(body,repSNEncodeRef)
		case repPQCodecGzip:
			if payload,packErr = pqPack(pqFlatCodec5040,body);packErr!=nil{return}
		case repPQCodecZstd:
			payload=arrayZstd(body,true)
		default:
			packErr=errPQDamaged;return
		}
		h := &tcFields{}''')
rep('h.set(3, tcI32, int64(len(body)))','h.set(3, tcI32, int64(len(payload)))')
rep('out = append(append(out, head...), body...)','out = append(append(out, head...), payload...)')
rep('\tflush()\n\tm := &tcFields{}','\tflush()\n\tif packErr!=nil{return nil,nil,packErr}\n\tm := &tcFields{}')
rep('m.set(4, tcI32, int64(repPQCodecNone))','m.set(4, tcI32, pqFlatCodec5040)')
s=s[:i]+x+s[j:];pathlib.Path(sys.argv[2]).write_text(s)
