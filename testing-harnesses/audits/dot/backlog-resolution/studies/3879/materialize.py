from pathlib import Path
import sys,difflib,subprocess
p=Path(__file__).parent
old=Path(sys.argv[1]).read_text()
s=Path('studies/3839/regression_test.go').read_text()
a=s.index('type treeProof1707 struct');b=s.index('func proofOpen1707(',a)
h=s[a:b].replace('treeProof1707','ftRangeProof')
h=h.replace('mapBytes, dataBytes int64','used, limit int64')
h=h.replace('func (p *ftRangeProof) getPiece(sum [32]byte, n int, mapPiece bool) ([]byte, error) {','func (p *ftRangeProof) getPiece(sum [32]byte, n int, _ bool) ([]byte, error) {\n if n<=0||n>cdcMaxChunkSize{return nil,fmt.Errorf("tree proof: piece length")}')
h=h.replace('b, e := p.load(sum)','if int64(n)+36>p.limit-p.used{return nil,fmt.Errorf("tree proof: wire budget")}\n b, e := p.load(sum)')
h=h.replace('if mapPiece {\n\t\tp.mapBytes += int64(n)\n\t} else {\n\t\tp.dataBytes += int64(n)\n\t}','p.used+=int64(n)+36')
a=h.index('func (p *ftRangeProof) node(');b=h.index('func (p *ftRangeProof) key(',a)
h=h[:a]+'''func (p *ftRangeProof) node(ref volRef) (*ftNode,error) {
 b,e:=p.getPiece(ref.sum,int(ref.n),true)
 if e!=nil{return nil,e}
 if n:=p.nodes[ref.sum];n!=nil {
  if n.level!=int(ref.level){return nil,fmt.Errorf("tree proof: node level")}
  return n,nil
 }
 n,e:=parseFTNode(b,ref.level)
 if e==nil{p.nodes[ref.sum]=n}
 return n,e
}
'''+h[b:]
a=h.index('\tfor ref := p.root.tree; ref.n > 0; {');b=h.index('\n\treturn nil, false, nil\n}',a)
h=h[:a]+''' lower,upper:="",""
 for ref:=p.root.tree;ref.n>0;{
  n,e:=p.node(ref);if e!=nil{return nil,false,e}
  if len(n.keys)==0||(lower!=""&&n.keys[0]!=lower)||(upper!=""&&n.keys[len(n.keys)-1]>=upper){return nil,false,fmt.Errorf("tree proof: path interval")}
  if ref.level==0 {
   if j,ok:=slices.BinarySearch(n.keys,key);ok{return n.vals[j],n.vals[j]!=nil,nil};break
  }
  if key<n.keys[0]{break}
  j:=n.at(key);lower=n.keys[j]
  if j+1<len(n.keys){upper=n.keys[j+1]}
  ref=n.kids[j]
 }'''+h[b:]
# Full ordinary scope: existing native per-row parser and full extent interval.
api='''// FileTreeProofRange is an ordered physical byte-range request for an ordinary file.
type FileTreeProofRange struct { Path string; Off,Len int64 }

// FileTreeProofResult reports absence or the selected bytes, clipped at EOF.
type FileTreeProofResult struct { Found bool; Data []byte }

// ftProofRequest binds the caller's exact ordered request separately from the
// trusted immutable root. Budgets bound output and envelope bytes, not total RSS.
func ftProofRequest(q []FileTreeProofRange,maxWire,maxOutput int64)([]byte,error) {
 if maxWire<12||maxWire>int64(math.MaxInt)||maxOutput<0||maxOutput>int64(math.MaxInt)||uint64(len(q))>math.MaxUint32{return nil,fmt.Errorf("tree proof: invalid budget")}
 b:=[]byte("ZS3FTPR1");b=binary.LittleEndian.AppendUint32(b,uint32(len(q)))
 var total int64
 for _,r:=range q{
  if _,e:=ftSplit("proof",r.Path);e!=nil{return nil,e}
  if r.Off<0||r.Len<0||r.Len>maxOutput-total||uint64(len(r.Path))>math.MaxUint32||int64(len(r.Path))+20>maxWire-int64(len(b)){return nil,fmt.Errorf("tree proof: range budget")}
  total+=r.Len
  b=binary.LittleEndian.AppendUint32(b,uint32(len(r.Path)));b=append(b,r.Path...)
  b=binary.LittleEndian.AppendUint64(b,uint64(r.Off));b=binary.LittleEndian.AppendUint64(b,uint64(r.Len))
 }
 return b,nil
}

// FileTreeRangeProof creates a versioned local verification envelope for the
// requested ordinary ranges of one immutable native generation. The envelope
// may expose complete CAS bodies and adjacent map metadata; it is not a
// selective-disclosure mechanism. It does not authorize access or authenticate
// the root's origin. Unknown or woven layouts are refused. maxWire limits the
// envelope and maxOutput limits the total requested bytes, not process RSS.
func (s *Store) FileTreeRangeProof(tree string,gen uint64,q []FileTreeProofRange,maxWire,maxOutput int64)([]byte,error){
 prefix,e:=ftProofRequest(q,maxWire,maxOutput);if e!=nil{return nil,e}
 rd,e:=s.FileTreeOpenReader(tree,gen);if e!=nil{return nil,e};defer rd.Close()
 defer s.beginRead()()
 root:=rd.root
 if root.woven||uint64(len(root.raw))>math.MaxUint32||int64(len(root.raw))+8>maxWire-int64(len(prefix)){return nil,fmt.Errorf("tree proof: unsupported root or wire budget")}
 p:=&ftRangeProof{root:root,pieces:map[[32]byte][]byte{},nodes:map[[32]byte]*ftNode{},load:s.casRead,used:int64(len(prefix)+8+len(root.raw)),limit:maxWire}
 for _,r:=range q{if _,_,e=p.read(r.Path,r.Off,r.Len);e!=nil{return nil,e}}
 if uint64(len(p.pieces))>math.MaxUint32{return nil,fmt.Errorf("tree proof: piece count")}
 b:=binary.LittleEndian.AppendUint32(prefix,uint32(len(root.raw)));b=append(b,root.raw...)
 b=binary.LittleEndian.AppendUint32(b,uint32(len(p.pieces)))
 ids:=slices.Collect(maps.Keys(p.pieces));slices.SortFunc(ids,func(a,b [32]byte)int{return bytes.Compare(a[:],b[:])})
 for _,id:=range ids{v:=p.pieces[id];b=append(b,id[:]...);b=binary.LittleEndian.AppendUint32(b,uint32(len(v)));b=append(b,v...)}
 if int64(len(b))!=p.used{return nil,fmt.Errorf("tree proof: wire size")}
 return b,nil
}

// VerifyFileTreeRangeProof checks one complete byte envelope against an
// independently trusted immutable root identity and caller request. Neither
// the envelope nor a previous generation grants trust in the expected root.
func VerifyFileTreeRangeProof(tree string,gen uint64,commit [32]byte,q []FileTreeProofRange,wire []byte,maxWire,maxOutput int64)([]FileTreeProofResult,error){
 prefix,e:=ftProofRequest(q,maxWire,maxOutput);if e!=nil{return nil,e}
 if gen==0||int64(len(wire))>maxWire||!bytes.HasPrefix(wire,prefix){return nil,fmt.Errorf("tree proof: scope or envelope budget")}
 r:=wire[len(prefix):]
 take:=func(n uint64)([]byte,error){if n>uint64(len(r)){return nil,io.ErrUnexpectedEOF};b:=r[:int(n)];r=r[int(n):];return b,nil}
 num:=func()(uint64,error){b,e:=take(4);if e!=nil{return 0,e};return uint64(binary.LittleEndian.Uint32(b)),nil}
 n,e:=num();if e!=nil{return nil,e};raw,e:=take(n);if e!=nil{return nil,e}
 if sha256.Sum256(raw)!=commit{return nil,fmt.Errorf("tree proof: root commitment")}
 root,e:=parseFileTreeRoot(raw);if e!=nil{return nil,e}
 if root.Tree!=tree||root.Gen!=gen||root.woven{return nil,fmt.Errorf("tree proof: root identity or layout")}
 count,e:=num();if e!=nil||count>uint64(len(r))/36{return nil,fmt.Errorf("tree proof: piece count")}
 p:=&ftRangeProof{root:root,pieces:map[[32]byte][]byte{},nodes:map[[32]byte]*ftNode{}}
 var prior [32]byte
 for i:=uint64(0);i<count;i++{
  b,e:=take(32);if e!=nil{return nil,e};id:=[32]byte(b)
  if i>0&&bytes.Compare(prior[:],id[:])>=0{return nil,fmt.Errorf("tree proof: unordered or duplicate piece")}
  prior=id;n,e=num();if e!=nil||n==0||n>cdcMaxChunkSize{return nil,fmt.Errorf("tree proof: piece length")}
  v,e:=take(n);if e!=nil{return nil,e};if sha256.Sum256(v)!=id{return nil,fmt.Errorf("tree proof: piece digest")};p.pieces[id]=v
 }
 if len(r)!=0{return nil,fmt.Errorf("tree proof: trailing bytes")}
 out:=make([]FileTreeProofResult,0,len(q))
 for _,r:=range q{b,yes,e:=p.read(r.Path,r.Off,r.Len);if e!=nil{return nil,e};out=append(out,FileTreeProofResult{yes,b})}
 return out,nil
}

'''
part=subprocess.check_output(['gofmt'],input=('package main\n\n'+api+h).encode()).decode().split('package main\n\n',1)[1]
marker='func (s *Store) ftOpenView(r *FileTreeRoot) (ftView, error) {'
assert old.count(marker)==1
new=old.replace(marker,part+'\n'+marker)
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),new.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
