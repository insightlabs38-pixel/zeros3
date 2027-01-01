from pathlib import Path
import hashlib,sys
p=Path(sys.argv[1]);b=p.read_bytes();assert hashlib.sha256(b).hexdigest()=='ccdb3835d9f42aae611dfa615ffc2780602a20efdb2ee78041417eca52baf339';s=b.decode();a=s.index('func rskH64(');z=s.index('func rskCheck(',a)
x=s[:a]+'''// rskKey is scoped to one synchronous encoding/reconciliation. HMAC state
// is never shared between independent calls or stored globally.
type rskKey struct { h hash.Hash }
func newRskKey(k []byte)*rskKey{return &rskKey{hmac.New(sha256.New,k)}}
func rskH64(k *rskKey, tag string, x rskTuple, seq *uint64) uint64 {
 h:=k.h;h.Reset();h.Write([]byte(tag));h.Write(x[:])
 if seq!=nil {var b [8]byte;binary.BigEndian.PutUint64(b[:],*seq);h.Write(b[:])}
 var dst [32]byte
 return binary.BigEndian.Uint64(h.Sum(dst[:0])[:8])
}
'''+s[z:]
for fn in ['rskCheck','rskJump','rskMappings','rskNewEncoder']:
 old='func '+fn+'(k []byte';assert x.count(old)==1;x=x.replace(old,'func '+fn+'(k *rskKey')
old='type rskEncoder struct {\n\tk      []byte';assert x.count(old)==1;x=x.replace(old,'type rskEncoder struct {\n\tk      *rskKey')
old='rskNewEncoder(seed[:], a, uint64(cells))';assert x.count(old)==1;x=x.replace(old,'rskNewEncoder(newRskKey(seed[:]), a, uint64(cells))')
old='key, _ := decodeHexSHA256(h.Seed)';assert x.count(old)==1;x=x.replace(old,old+'\n\tkh:=newRskKey(key[:])')
for fn in ['rskNewEncoder','rskCheck','rskMappings']:
 x=x.replace(fn+'(key[:],',fn+'(kh,')
Path(sys.argv[2]).write_text(x)
