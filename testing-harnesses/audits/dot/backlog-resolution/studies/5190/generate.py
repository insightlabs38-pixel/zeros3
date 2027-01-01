import pathlib,re,sys
s=pathlib.Path('studies/5186/reference.go').read_text();a=s.index('func h64(');b=s.index('func check(',a)
x=s[:a]+'''type keyedHash struct{ h hash.Hash }
func newKeyedHash(k []byte)*keyedHash{return &keyedHash{hmac.New(sha256.New,k)}}
func h64(k *keyedHash, tag string, x tuple, seq *uint64) uint64 {
  h:=k.h; h.Reset()
  h.Write([]byte(tag)); h.Write(x[:])
  if seq!=nil {var b [8]byte;binary.BigEndian.PutUint64(b[:],*seq);h.Write(b[:])}
  var dst [32]byte
  return binary.BigEndian.Uint64(h.Sum(dst[:0])[:8])
}
'''+s[b:]
x=x.replace('"math/bits"','"math/bits"\n"hash"')
for fn in ['check','jump','mappings','newEnc']:
 x=x.replace('func '+fn+'(k []byte','func '+fn+'(k *keyedHash')
x=x.replace('k      []byte','k      *keyedHash')
x=x.replace('func reconcile(a, b receipt, k []byte, flip int) result {','func reconcile(a,b receipt,key []byte,flip int)result {\nk:=newKeyedHash(key)')
# Separate named versions in one package; prefix only declared funcs/types and
# references, excluding struct field method names (methods keep names on renamed receiver types).
words=['tuple','cell','h64','check','isqrt','jump','mappings','item','items','enc','newEnc','wire','unwire','header','receipt','must','load','nativeExact','result','reconcile','keyedHash','newKeyedHash']
def make(t,p):
 t=t[:t.index('func main()')].replace('"fmt"','')
 pattern=r'("(?:\\.|[^"\\])*"|`[^`]*`)|\b('+'|'.join(words)+r')\b'
 t=re.sub(pattern,lambda m:m.group(0) if m.group(1) else p+m.group(2),t)
 return t
out=pathlib.Path(sys.argv[1]);out.mkdir(exist_ok=True,parents=True)
(out/'stock.go').write_text(make(s,'stock'))
(out/'reuse.go').write_text(make(x,'reuse'))
