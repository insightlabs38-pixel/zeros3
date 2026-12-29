from pathlib import Path
import sys,subprocess,difflib
p=Path(__file__).parent;old=Path(sys.argv[1]).read_text();s=p.joinpath('historical1701.go.txt').read_text()
h=s[s.index('type rangeProof1701 struct'):s.index('func proofWire1701(')].replace('rangeProof1701','volumeRangeProof')
h=h.replace('mapBytes, dataBytes int64','used, limit int64')
h=h.replace('func (p *volumeRangeProof) get(sum [32]byte, n int, mapPiece bool) ([]byte, error) {','func (p *volumeRangeProof) get(sum [32]byte, n int) ([]byte,error) {\n if n<=0||n>cdcMaxChunkSize{return nil,fmt.Errorf("volume proof: piece length")}')
h=h.replace('b, e := p.load(sum)','if int64(n)+36>p.limit-p.used{return nil,fmt.Errorf("volume proof: wire budget")}\n b,e:=p.load(sum)')
h=h.replace('if mapPiece {\n\t\tp.mapBytes += int64(len(b))\n\t} else {\n\t\tp.dataBytes += int64(len(b))\n\t}','p.used+=int64(n)+36')
a=h.index('func (p *volumeRangeProof) node(');b=h.index('func (p *volumeRangeProof) row(',a)
h=h[:a]+'''// Decode a base chain iteratively; each unique referenced body is charged to
// the proof envelope. Geometry and length are checked even on shared nodes.
func (p *volumeRangeProof) node(ref volRef)(*volNode,error){
 var chain []struct{ref volRef;n *volNode}
 pending:=map[[32]byte]bool{}
 var base *volNode
 for {
  raw,e:=p.get(ref.sum,int(ref.n));if e!=nil{return nil,e}
  if n:=p.nodes[ref.sum];n!=nil{
   if n.level!=int(ref.level)||n.geo!=p.root.geo{return nil,fmt.Errorf("volume proof: node geometry")}
   base=n;break
  }
  if pending[ref.sum]{return nil,fmt.Errorf("volume proof: repeated base")}
  pending[ref.sum]=true
  n,e:=parseVolNode(raw,p.root.geo,int(ref.level));if e!=nil{return nil,e}
  if n.base.n==0{p.nodes[ref.sum]=n;base=n;break}
  chain=append(chain,struct{ref volRef;n *volNode}{ref,n});ref=n.base
 }
 for i:=len(chain)-1;i>=0;i--{x:=chain[i];if e:=x.n.onto(base);e!=nil{return nil,e};p.nodes[x.ref.sum]=x.n;base=x.n}
 return base,nil
}
'''+h[b:]
h=h.replace('p.get(ref.sum, int(ref.n), true)','p.get(ref.sum, int(ref.n))').replace('p.get(r.sum, int(r.clen), false)','p.get(r.sum, int(r.clen))').replace('p.node(ref, 0)','p.node(ref)')
h=h.replace('rows := p.runs[ref.sum]\n\t\tif rows == nil {\n\t\t\tb, e := p.get(ref.sum, int(ref.n))\n\t\t\tif e != nil {\n\t\t\t\treturn volRow{}, e\n\t\t\t}', 'b,e:=p.get(ref.sum,int(ref.n));if e!=nil{return volRow{},e}\n rows:=p.runs[ref.sum]\n if rows==nil{')
# Validate run properties on each logical occurrence, not only the first decoded instance.
a=h.index('\t\t\tif len(rows) != p.root.rows[i]');b=h.index('\t\tif r, ok := volFind',a)
h=h[:a]+'''p.runs[ref.sum]=rows
 }
 if len(rows)==0||len(rows)!=p.root.rows[i]||rows[len(rows)-1].end()>p.root.geo.blocks(p.root.Size){return volRow{},fmt.Errorf("volume proof: run geometry")}
'''+h[b:]
h=h.replace('if off < 0 || n < 0 || off > p.root.Size {','if off<0||n<0{').replace('n = min(n, p.root.Size-off)','n=max(0,min(n,p.root.Size-off))')
api='''// VolumeProofRange is an ordered byte range of an immutable native volume.
type VolumeProofRange struct{Off,Len int64}

func volumeProofRequest(q []VolumeProofRange,maxWire,maxOutput int64)([]byte,error){
 if maxWire<12||maxWire>int64(math.MaxInt)||maxOutput<0||maxOutput>int64(math.MaxInt)||uint64(len(q))>math.MaxUint32||int64(len(q))>(maxWire-12)/16{return nil,fmt.Errorf("volume proof: budget")}
 b:=binary.LittleEndian.AppendUint32([]byte("ZS3VLPR1"),uint32(len(q)));var total int64
 for _,r:=range q{
  if r.Off<0||r.Len<0||r.Len>maxOutput-total{return nil,fmt.Errorf("volume proof: range budget")}
  total+=r.Len;b=binary.LittleEndian.AppendUint64(b,uint64(r.Off));b=binary.LittleEndian.AppendUint64(b,uint64(r.Len))
 }
 return b,nil
}

// VolumeRangeProof returns a versioned local proof of ordered ranges, clipped
// at EOF, against one held immutable volume generation. Full CAS bodies and
// adjacent map metadata may be present: no selective disclosure or authorization.
// maxWire and maxOutput bound envelope bytes and requested bytes, not total RSS.
func(s *Store) VolumeRangeProof(vol string,gen uint64,q []VolumeProofRange,maxWire,maxOutput int64)([]byte,error){
 prefix,e:=volumeProofRequest(q,maxWire,maxOutput);if e!=nil{return nil,e}
 rd,e:=s.VolumeOpenReader(vol,gen);if e!=nil{return nil,e};defer rd.Close();defer s.beginRead()()
 root:=rd.root
 if len(root.raw)>volRootMaxSize||int64(len(root.raw))+8>maxWire-int64(len(prefix)){return nil,fmt.Errorf("volume proof: root budget")}
 p:=&volumeRangeProof{root:root,pieces:map[[32]byte][]byte{},nodes:map[[32]byte]*volNode{},runs:map[[32]byte][]volRow{},load:s.casRead,used:int64(len(prefix)+8+len(root.raw)),limit:maxWire}
 for _,r:=range q{if _,e=p.read(r.Off,r.Len);e!=nil{return nil,e}}
 if uint64(len(p.pieces))>math.MaxUint32{return nil,fmt.Errorf("volume proof: piece count")}
 b:=binary.LittleEndian.AppendUint32(prefix,uint32(len(root.raw)));b=append(b,root.raw...);b=binary.LittleEndian.AppendUint32(b,uint32(len(p.pieces)))
 ids:=slices.Collect(maps.Keys(p.pieces));slices.SortFunc(ids,func(a,b [32]byte)int{return bytes.Compare(a[:],b[:])})
 for _,id:=range ids{v:=p.pieces[id];b=append(b,id[:]...);b=binary.LittleEndian.AppendUint32(b,uint32(len(v)));b=append(b,v...)}
 if int64(len(b))!=p.used{return nil,fmt.Errorf("volume proof: size")}
 return b,nil
}

// VerifyVolumeRangeProof requires separately trusted volume ID, nonzero
// generation, exact commitment and ordered caller-specified scope. It uses no
// Store or ambient cache; successful results are selected bytes, not a full
// source-image digest or authentication of its origin.
func VerifyVolumeRangeProof(vol string,gen uint64,commit [32]byte,q []VolumeProofRange,wire []byte,maxWire,maxOutput int64)([][]byte,error){
 prefix,e:=volumeProofRequest(q,maxWire,maxOutput);if e!=nil{return nil,e}
 if gen==0||int64(len(wire))>maxWire||!bytes.HasPrefix(wire,prefix){return nil,fmt.Errorf("volume proof: scope or envelope")}
 r:=wire[len(prefix):];take:=func(n uint64)([]byte,error){if n>uint64(len(r)){return nil,io.ErrUnexpectedEOF};b:=r[:int(n)];r=r[int(n):];return b,nil}
 num:=func()(uint64,error){b,e:=take(4);if e!=nil{return 0,e};return uint64(binary.LittleEndian.Uint32(b)),nil}
 n,e:=num();if e!=nil||n>volRootMaxSize{return nil,fmt.Errorf("volume proof: root length")};raw,e:=take(n);if e!=nil{return nil,e}
 if sha256.Sum256(raw)!=commit{return nil,fmt.Errorf("volume proof: root commitment")}
 root,e:=parseVolumeRoot(raw);if e!=nil{return nil,e}
 if root.Volume!=vol||root.Gen!=gen{return nil,fmt.Errorf("volume proof: root identity")}
 count,e:=num();if e!=nil||count>uint64(len(r))/36{return nil,fmt.Errorf("volume proof: piece count")}
 p:=&volumeRangeProof{root:root,pieces:map[[32]byte][]byte{},nodes:map[[32]byte]*volNode{},runs:map[[32]byte][]volRow{}}
 var prior [32]byte
 for i:=uint64(0);i<count;i++{b,e:=take(32);if e!=nil{return nil,e};id:=[32]byte(b);if i>0&&bytes.Compare(prior[:],id[:])>=0{return nil,fmt.Errorf("volume proof: piece order")};prior=id
 n,e:=num();if e!=nil||n==0||n>cdcMaxChunkSize{return nil,fmt.Errorf("volume proof: piece length")};v,e:=take(n);if e!=nil{return nil,e};if sha256.Sum256(v)!=id{return nil,fmt.Errorf("volume proof: piece digest")};p.pieces[id]=v}
 if len(r)!=0{return nil,fmt.Errorf("volume proof: trailing data")}
 out:=make([][]byte,0,len(q));for _,r:=range q{v,e:=p.read(r.Off,r.Len);if e!=nil{return nil,e};out=append(out,v)}
 return out,nil
}

'''
part=subprocess.check_output(['gofmt'],input=('package main\n\n'+api+h).encode()).decode().split('package main\n',1)[1]
marker='func (r *VolumeReader) Root() *VolumeRoot { return r.root }';assert old.count(marker)==1
new=old.replace(marker,part+'\n'+marker)
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),new.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
