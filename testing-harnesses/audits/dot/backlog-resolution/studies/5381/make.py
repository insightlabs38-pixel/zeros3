from pathlib import Path
import subprocess
p=Path('owner255/zeros3.go');s=p.read_text()
def one(old,new):
 global s
 assert s.count(old)==1,(old[:100],s.count(old))
 s=s.replace(old,new,1)
# Exact root flag/version and durable reader capability.
one('Vectors    bool      `json:"vectors,omitempty"` // a schema of it has, or had, a field of vectors (section 16zz10)','Vectors    bool      `json:"vectors,omitempty"` // a schema of it has, or had, a field of vectors (section 16zz10)\n VectorMixed bool `json:"vector_mixed,omitempty"` // this generation may contain mixed vector blocks')
one('recRootVersion+uint16(b2i(r.Schema > 0)+b2i(r.Vectors))','recRootVersion+uint16(b2i(r.Schema > 0)+b2i(r.Vectors)+b2i(r.VectorMixed))')
s=s.replace('version > recRootVersion+2','version > recRootVersion+3').replace('version, recRootVersion, recRootVersion+2','version, recRootVersion, recRootVersion+3')
one('r.Vectors = version == recRootVersion+2','r.Vectors = version >= recRootVersion+2\n r.VectorMixed = version == recRootVersion+3')
one('return s.ensureFeature(recFeature)\n}\n\nfunc (s *Store) recPublish','''if r.VectorMixed {
  if !r.Vectors || r.Schema==0 {return fmt.Errorf("%w: mixed vector root",errRecordsRoot)}
  if err:=s.ensureFeature(recVectorMixedFeature);err!=nil{return err}
 }
 return s.ensureFeature(recFeature)
}

func (s *Store) recPublish''')
assert s.count('x != recVectorFeature')==2
s=s.replace('x != recVectorFeature','x != recVectorFeature && x != recVectorMixedFeature')
one('recVectorFeature = "recordsvector"','recVectorFeature = "recordsvector"\n recVectorMixedFeature = "recordsvectormixed"')
one('vectors bool // it or a schema before it has vectors','vectors bool // it or a schema before it has vectors\n mixed bool // this generation may contain mixed vector blocks')
one('Schema: src.Schema, SchemaHash: src.SchemaHash, Rows: src.Rows, Vectors: src.Vectors}', 'Schema: src.Schema, SchemaHash: src.SchemaHash, Rows: src.Rows, Vectors: src.Vectors, VectorMixed:src.VectorMixed}')
one('Schema: r.Schema, SchemaHash: r.SchemaHash, Rows: r.Rows, Vectors: r.Vectors}', 'Schema: r.Schema, SchemaHash: r.SchemaHash, Rows: r.Rows, Vectors: r.Vectors, VectorMixed:r.VectorMixed}')
one('func (s *Store) typedAdmit(r, base *RecordsRoot) (*TypedCheckResult, error) {','''func (s *Store) typedAdmit(r, base *RecordsRoot) (*TypedCheckResult, error) {
 if base!=nil&&base.VectorMixed&&!r.VectorMixed {base=nil} // validate every block before accepting removal of its representation marker
'''.strip())
one('r.Schema, r.SchemaHash, r.Rows, r.Vectors = typed.schema, typed.hash, typed.rows, typed.vectors','r.Schema, r.SchemaHash, r.Rows, r.Vectors = typed.schema, typed.hash, typed.rows, typed.vectors\n r.VectorMixed = from.VectorMixed || typed.mixed')
one('&recTyped{1, first.hash, 0, first.vectors()}','&recTyped{1, first.hash, 0, first.vectors(), false}')
one('&recTyped{x.Number, x.hash, rows, head.Vectors || x.vectors()}','&recTyped{x.Number, x.hash, rows, head.Vectors || x.vectors(), head.VectorMixed}')
one('&recTyped{t.schema.Number, t.schema.hash, 0, t.rd.root.Vectors}','&recTyped{t.schema.Number, t.schema.hash, 0, t.rd.root.Vectors, t.rd.root.VectorMixed}')
one('rb.Ops = append(rb.Ops, ops...)\n\treturn rb, mark, res, err','rb.Ops = append(rb.Ops, ops...)\n for _,op:=range ops{if op.Op=="put"&&vecMixedBytes(op.Value){mark.mixed=true;break}}\n return rb, mark,res,err')
one('r.Schema, r.SchemaHash, r.Rows, r.Vectors = mark.schema, mark.hash, mark.rows, mark.vectors','r.Schema, r.SchemaHash, r.Rows, r.Vectors = mark.schema, mark.hash, mark.rows, mark.vectors\n r.VectorMixed = mark.mixed')
one('r.Schema, r.SchemaHash, r.Vectors = p.typed.schema.Number, p.typed.schema.hash, p.own.Vectors || p.other.Vectors','''r.Schema, r.SchemaHash, r.Vectors = p.typed.schema.Number, p.typed.schema.hash, p.own.Vectors || p.other.Vectors
 r.VectorMixed=p.own.VectorMixed||p.other.VectorMixed
 for i,v:=range p.typed.fresh{if strings.HasPrefix(rows[i].key,typedPartVector)&&vecMixedBytes(v){r.VectorMixed=true;break}}''')
# Block format and two re-encoding modes.
one('vecF64 = 3','vecF64 = 3\n vecMixed = 4')
one('norms []atomic.Uint64 // the bits of |x| and 1 more; 0: not computed yet','norms []atomic.Uint64 // the bits of |x| and 1 more; 0: not computed yet\n mixed *vecMixedBlock\n mixedFrom int')
one('func (t TypedType) vecEncode(keys []string, vals [][]byte) []byte {','''type vecMixedBlock struct {
 tags []byte
 ranks []uint32 // count of narrow rows before each 64-row word
 narrow int // number of narrow element bytes
}
func vecMixedBytes(b []byte)bool{return len(b)>=12&&string(b[:4])==vecMagic&&b[4]==vecMixed}
func vecMixedSaving(n,dim,narrow int)bool{
 if narrow==0||narrow==n{return false}
 // Compare exact element representation bytes, including bitmap, not the
 // raw input size or compressed pack ratio.
 return uint64(narrow)*uint64(dim)*3>=uint64(n)*uint64(dim)*4/8+uint64((n+63)/64)*8
}
func (t TypedType) vecEncode(keys []string,vals [][]byte)[]byte{return t.vecEncodeChoice(keys,vals,true)}
func (t TypedType) vecEncodeChoice(keys []string, vals [][]byte,mix bool) []byte {''')
one('b := append(make([]byte, 0, size), vecMagic...)\n\tb = binary.LittleEndian.AppendUint32(append(b, code, 0, 0, 0), uint32(len(keys)))','''var tags []byte
 if mix&&code==vecF32&&t.Kind==TypedVector&&t.Elem==TypedFloat32{
  narrow:=0
  for i,v:=range vals{if t.vecLeast(v,vecU8)==vecU8{if tags==nil{tags=make([]byte,8*((len(vals)+63)/64))};tags[i/8]|=1<<uint(i%8);narrow++}}
  if vecMixedSaving(len(vals),int(t.Dim),narrow){code=vecMixed;size-=3*narrow*int(t.Dim);size+=len(tags)}
 }
 b := append(make([]byte, 0, size), vecMagic...)
 b = binary.LittleEndian.AppendUint32(append(b, code, 0, 0, 0), uint32(len(keys)))''')
one('\n\tfor _, v := range vals {\n\t\t_, elems, n := t.vecParts(v)\n\t\tswitch {','''
 if code==vecMixed {
  b=append(b,tags...)
  for i,v:=range vals{if tags[i/8]&(1<<uint(i%8))!=0{for j:=0;j<len(v);j+=4{b=append(b,byte(math.Float32frombits(binary.LittleEndian.Uint32(v[j:]))))}}}
  for i,v:=range vals{if tags[i/8]&(1<<uint(i%8))==0{b=append(b,v...)}}
  return b
 }
 for _, v := range vals {
  _, elems, n := t.vecParts(v)
  switch {''')
one('b[4] > vecF64 || b[5]|b[6]|b[7] != 0 || b[4] == vecF64 && t.Elem != TypedFloat64','b[4] > vecMixed || b[5]|b[6]|b[7] != 0 || b[4] == vecF64 && t.Elem != TypedFloat64 || b[4]==vecMixed&&(t.Kind!=TypedVector||t.Elem!=TypedFloat32)')
one('total := uint64(n) * uint64(t.Dim)\n\tif t.Kind == TypedSparse {','''total := uint64(n) * uint64(t.Dim)
 if x.code==vecMixed {
  words:=(n+63)/64;tags:=r.take(words*8)
  if r.bad||len(tags)!=words*8{return bad("mixed row bitmap")}
  ranks:=make([]uint32,words);narrow:=0
  for i:=0;i<words;i++{
   ranks[i]=uint32(narrow);word:=binary.LittleEndian.Uint64(tags[i*8:])
   if i==words-1&&n%64!=0&&word>>uint(n%64)!=0{return bad("mixed row padding")}
   narrow+=bits.OnesCount64(word)
  }
  if !vecMixedSaving(n,int(t.Dim),narrow)||total>uint64(len(r.b)){return bad("mixed row choice")}
  nb:=uint64(narrow)*uint64(t.Dim);want:=nb+4*(total-nb)
  if want!=uint64(len(r.b)){return bad("mixed row length")}
  x.mixed=&vecMixedBlock{tags:tags,ranks:ranks,narrow:int(nb)};x.elems=r.b
  x.cost+=int64(len(b))+int64(4*len(ranks)+8*n)+264
  return x,nil
 }
 if t.Kind == TypedSparse {''')
one('func (b *vecBlock) row(i int) (elems []byte, idx []uint32) {\n\tw := vecWidth(b.code)','''func (b *vecBlock) row(i int) (elems []byte,idx []uint32){e,x,_:=b.rowCode(i);return e,x}
func (b *vecBlock) rowCode(i int) (elems []byte, idx []uint32, code byte) {
 if b.mixed!=nil{
  j:=i+b.mixedFrom;m:=b.mixed;word:=binary.LittleEndian.Uint64(m.tags[(j/64)*8:])
  rank:=int(m.ranks[j/64])+bits.OnesCount64(word&((uint64(1)<<uint(j%64))-1));d:=int(b.typ.Dim)
  if word&(uint64(1)<<uint(j%64))!=0{off:=rank*d;return b.elems[off:off+d:off+d],nil,vecU8}
  off:=m.narrow+(j-rank)*d*4;return b.elems[off:off+d*4:off+d*4],nil,vecF32
 }
 w := vecWidth(b.code)''')
one('return b.elems[int(b.at[i])*w : int(b.at[i+1])*w], b.idx[b.at[i]:b.at[i+1]]','return b.elems[int(b.at[i])*w : int(b.at[i+1])*w], b.idx[b.at[i]:b.at[i+1]],b.code')
one('return b.elems[i*w : (i+1)*w : (i+1)*w], nil','return b.elems[i*w : (i+1)*w : (i+1)*w], nil,b.code')
# Code-specific existing methods narrowly rewrite.
def sub(start,end,mut):
 global s
 a=s.index(start);b=s.index(end,a);s=s[:a]+mut(s[a:b])+s[b:]
sub('func (b *vecBlock) bytes(', '// vecWeight',lambda x:x.replace('e, idx := b.row(i)','e, idx,code := b.rowCode(i)').replace('b.code','code'))
sub('func (b *vecBlock) norm(', 'func (b *vecBlock) dot(',lambda x:x.replace('e, idx := b.row(i)','e, idx,code := b.rowCode(i)').replace('b.code','code').replace('b.dot(s.f, e)','b.dot(code,s.f,e)'))
sub('func (b *vecBlock) dot(', '// distance compares',lambda x:x.replace('dot(q []float64, e []byte)','dot(code byte,q []float64,e []byte)').replace('b.code','code'))
sub('func (b *vecBlock) distance(', '\nfunc ',lambda x:x.replace('e, idx := b.row(i)','e, idx,code := b.rowCode(i)').replace('b.code','code').replace('b.dot(p.q, e)','b.dot(code,p.q,e)'))
one('e, idx := a.row(i)\n\t\tw := vecWeight(k, 4*len(idx)+len(e)/vecWidth(a.code)*a.typ.elemSize())','e, idx,code := a.rowCode(i)\n w:=vecWeight(k,4*len(idx)+len(e)/vecWidth(code)*a.typ.elemSize())')
one('func (r *VectorRows) Floats(i int) []float64 { e, _ := r.b.row(i); return vecFloats(nil, r.b.code, e) }','func (r *VectorRows) Floats(i int) []float64 {e,_,code:=r.b.rowCode(i);return vecFloats(nil,code,e)}')
one('if b.at != nil {\n\t\tx.at = b.at[n:]','if b.mixed != nil {x.mixed=b.mixed;x.mixedFrom=b.mixedFrom+n\n }else if b.at != nil {\n\t\tx.at = b.at[n:]')
# Independent canonical check of old and mixed forms, never reprice old data.
one('if err == nil && sha256.Sum256(typ.vecEncode(b.keys, vals)) != v.sum() {','''if b.mixed!=nil&&!c.t.rd.root.VectorMixed{return 0,nil,fmt.Errorf("mixed vector block without root marker")}
 if err == nil && sha256.Sum256(typ.vecEncodeChoice(b.keys, vals,b.mixed!=nil)) != v.sum() {''')
# Enforce marker on direct typed reads as well as deep verification.
one('typ    TypedType\n}\n\nfunc (t *TypedReader) vecIter','typ    TypedType\n mixed bool\n}\n\nfunc (t *TypedReader) vecIter')
one('vecKey(id, ""), typ}', 'vecKey(id, ""), typ,t.rd.root.VectorMixed}')
one('return x.s.vecBlockOf(x.it.key[len(x.prefix):], x.typ, x.it.val)','b,e:=x.s.vecBlockOf(x.it.key[len(x.prefix):], x.typ, x.it.val);if e==nil&&b.mixed!=nil&&!x.mixed{return nil,fmt.Errorf("%w: mixed vector root marker",errRecordsNode)};return b,e')
one('if b, err = t.rd.s.vecBlockOf(k[len(prefix):], typ, raw); err != nil {\n\t\t\t\treturn err\n\t\t\t}', 'if b, err = t.rd.s.vecBlockOf(k[len(prefix):], typ, raw); err != nil {return err};if b.mixed!=nil&&!t.rd.root.VectorMixed{return fmt.Errorf("%w: mixed vector root marker",errRecordsNode)}')
one('b, read, err := s.vecLoad(f.Type, &v)\n\t\t\tif err == nil && b.last() != x.last','b, read, err := s.vecLoad(f.Type, &v)\n if err==nil&&b.mixed!=nil&&!t.rd.root.VectorMixed{err=fmt.Errorf("%w: mixed vector root marker",errRecordsNode)}\n if err == nil && b.last() != x.last')
one('b, err := s.vecBlockOf(it.key[len(prefix):], r.typ, it.val)\n\tif err != nil {','b, err := s.vecBlockOf(it.key[len(prefix):], r.typ, it.val)\n if err==nil&&b.mixed!=nil&&!r.src.root.VectorMixed{err=fmt.Errorf("%w: mixed vector root marker",errRecordsNode)}\n if err != nil {')
one('x, err := s.vecBlockOf(key[len(prefix):], p.typ, raw)\n\t\t\tif err != nil {','x, err := s.vecBlockOf(key[len(prefix):], p.typ, raw)\n if err==nil&&x.mixed!=nil&&!(side==0&&from.rd.root.VectorMixed||side==1&&to.rd.root.VectorMixed){err=fmt.Errorf("%w: mixed vector root marker",errRecordsNode)}\n if err != nil {')
# Apply whole-file gofmt and diff from immutable DF255, no other patch.
tmp=Path('/tmp/zs-5381-candidate.go');tmp.write_text(s)
subprocess.run(['/tmp/zs-go1275/go/bin/gofmt','-w',str(tmp)],check=True)
r=subprocess.run(['diff','-u','--label','a/zeros3.go','--label','b/zeros3.go',str(p),str(tmp)],capture_output=True);assert r.returncode==1
Path('studies/5381/native.patch').write_bytes(r.stdout);tmp.unlink()
