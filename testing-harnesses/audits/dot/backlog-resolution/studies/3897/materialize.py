from pathlib import Path
import sys,subprocess,difflib
p=Path(__file__).parent;old=Path(sys.argv[1]).read_text();s=old
# Separate wire serializer so the ordinary single-proof path remains byte-identical.
a=s.index('\tif uint64(len(p.pieces)) > math.MaxUint32 {',s.index('func (s *Store) FileTreeRangeProof('))
b=s.index('\n}\n',a)
wire=s[a:b].replace('root.raw','p.root.raw')
s=s[:a]+'\treturn p.wire(prefix)'+s[b:]
marker='// VerifyFileTreeRangeProof checks one complete byte envelope against an'
assert s.count(marker)==1
extra='''func (p *ftRangeProof) wire(prefix []byte)([]byte,error){
'''+wire+'''
}

var errFTProofWireBudget=errors.New("tree proof: wire budget")

// FileTreeRangeProofBatches emits ordinary canonical range-proof envelopes for
// contiguous indivisible input groups. It holds one exact source generation
// across callbacks. Each envelope has maxWire and maxOutput budgets, not a
// total stream/RSS guarantee. The caller supplies separately trusted root
// identity and verifies the flattened range list for each [first,last) group
// interval. Successful callbacks are counted; on late error the completed
// prefix remains delivered. No callback runs under the store read boundary.
// This is a local streaming API, not a network or authorization mechanism.
func (s *Store) FileTreeRangeProofBatches(tree string,gen uint64,groups [][]FileTreeProofRange,maxWire,maxOutput int64,emit func(first,last int,wire []byte)error)(completed int,err error){
 if emit==nil{return 0,fmt.Errorf("tree proof: missing emitter")}
 if _,e:=ftProofRequest(nil,maxWire,maxOutput);e!=nil{return 0,e}
 rd,e:=s.FileTreeOpenReader(tree,gen);if e!=nil{return 0,e};defer rd.Close()
 root:=rd.root
 fixed:=int64(len(root.raw))+20
 if root.woven||uint64(len(root.raw))>math.MaxUint32||fixed>maxWire{return 0,fmt.Errorf("tree proof: unsupported root or wire budget")}
 var p *ftRangeProof;var flat []FileTreeProofRange;var output int64
 reset:=func(){p=&ftRangeProof{root:root,pieces:map[[32]byte][]byte{},nodes:map[[32]byte]*ftNode{},load:s.casRead,used:fixed,limit:maxWire};flat=nil;output=0}
 reset()
 flush:=func(end int)error{
  prefix,e:=ftProofRequest(flat,maxWire,maxOutput);if e!=nil{return e}
  wire,e:=p.wire(prefix);if e!=nil{return e}
  if e=emit(completed,end,wire);e!=nil{return e}
  completed=end;reset();return nil
 }
 for at:=0;at<len(groups);{
  group:=groups[at];prefix,e:=ftProofRequest(group,maxWire,maxOutput);if e!=nil{return completed,e}
  header:=int64(len(prefix)-12);var requested int64;for _,r:=range group{requested+=r.Len}
  // A pending batch is flushed only when the next indivisible group cannot fit.
  cannot:=header>maxWire-p.used||requested>maxOutput-output||uint64(len(flat))+uint64(len(group))>math.MaxUint32
  if cannot{if at==completed{return completed,errFTProofWireBudget};if e=flush(at);e!=nil{return completed,e};continue}
  before:=p.used;p.used+=header;var added [][32]byte;p.newPieces=&added
  e=func()error{defer s.beginRead()();for _,r:=range group{if _,_,e:=p.read(r.Path,r.Off,r.Len);e!=nil{return e}};return nil}()
  p.newPieces=nil
  if e!=nil{
   for _,id:=range added{delete(p.pieces,id);delete(p.nodes,id)};p.used=before
   if !errors.Is(e,errFTProofWireBudget)||at==completed{return completed,e}
   if e=flush(at);e!=nil{return completed,e};continue
  }
  flat=append(flat,group...);output+=requested;at++
 }
 if completed<len(groups){if e=flush(len(groups));e!=nil{return completed,e}}
 return completed,nil
}

'''
s=s.replace(marker,extra+marker)
a=s.index('type ftRangeProof struct {');b=s.index('\n}',a)
s=s[:b]+'\n\tnewPieces *[][32]byte // nonnil only while staging a tentative batch group'+s[b:]
a=s.index('func (p *ftRangeProof) getPiece(');b=s.index('func (p *ftRangeProof) node(',a)
h=s[a:b];assert h.count('fmt.Errorf("tree proof: wire budget")')==1;h=h.replace('fmt.Errorf("tree proof: wire budget")','errFTProofWireBudget')
assert h.count('p.pieces[sum] = b')==1;h=h.replace('p.pieces[sum] = b','p.pieces[sum] = b\n if p.newPieces!=nil{*p.newPieces=append(*p.newPieces,sum)}')
s=s[:a]+h+s[b:]
# Format precisely the newly added section and modified helper, not the owner engine.
a=s.index('// FileTreeProofRange is an ordered');b=s.index('func (s *Store) ftOpenView(',a)
part=subprocess.check_output(['gofmt'],input=('package main\n\n'+s[a:b]).encode()).decode().split('package main\n',1)[1]
new=s[:a]+part+s[b:]
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),new.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
