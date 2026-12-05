"""Build independent MA65 candidates against pinned source, never a live tree."""
from pathlib import Path
import sys
src,dst,variant=sys.argv[1:]
s=Path(src).read_text()
modes={
 "stock":(),"status":("status",),"positions":("positions",),"inventory":("inventory",),
 "pieces":("pieces",),"sources":("sources",),"hybrid":("hybrid",),"meta":("meta",),"selected":("status","positions","inventory","pieces","sources"),
}
def ed(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b,1)
for mode in modes[variant]:
 if mode=='status':
  ed("""	state := map[int32]string{}
	setStatus := func(v int32, st string) {
		state[v] = st
		hx := hex.EncodeToString(g.nodes[v].sha[:])
		for k := range rep.Changes {
			if rep.Changes[k].SHA == hx {
				rep.Changes[k].Status = st
			}
		}
	}
""","""	state := map[int32]string{}
 status := rgApplyStatusIndex(rep.Changes)
	setStatus := func(v int32, st string) {
		state[v] = st
  status.set(rep.Changes, g.nodes[v].sha, st)
	}
""")
  ed("func (g *rgGraph) apply(ctx context.Context, e *rgEval, rep *OptimizeReport) error {", """// rgApplyStatus retains the incumbent scan for small reports; a linked row chain
// per SHA makes the general case linear even if a caller repeats a row.
type rgApplyStatus struct {
 rows map[string]int
 next []int
}

func rgApplyStatusIndex(changes []OptimizeChange) (x rgApplyStatus) {
 if len(changes) < 16 { return }
 x.rows=make(map[string]int,len(changes))
 x.next=make([]int,len(changes))
 for i:=range changes {
  sha:=changes[i].SHA
  x.next[i],x.rows[sha]=x.rows[sha],i+1
 }
 return
}

func (x rgApplyStatus) set(changes []OptimizeChange, sha [32]byte, status string) {
 if x.rows==nil {
  hx:=hex.EncodeToString(sha[:])
  for i:=range changes {
   if changes[i].SHA==hx {changes[i].Status=status}
  }
  return
 }
 var hexSHA [64]byte
 hex.Encode(hexSHA[:],sha[:])
 for v:=x.rows[string(hexSHA[:])];v!=0;v=x.next[v-1] {
  changes[v-1].Status=status
 }
}

func (g *rgGraph) apply(ctx context.Context, e *rgEval, rep *OptimizeReport) error {""")
 elif mode=='positions':
  ed('run := func(v int32) error {\n\t\tnd, o := g.nodes[v], e.opt(v)','run := func(v int32, pos int) error {\n\t\tnd, o := g.nodes[v], e.opt(v)')
  ed('g.prepareDeltas(ctx, e, changed, v, state)','g.prepareDeltas(ctx, e, changed, v, pos, state)')
  ed('var blocked [][2]int32\n\t\tfor _, v := range changed {','var blocked [][2]int32\n\t\tfor pos, v := range changed {')
  ed('if err := run(v); err != nil {','if err := run(v, pos); err != nil {')
  ed('changed []int32, v int32, state map[int32]string) {','changed []int32, v int32, start int, state map[int32]string) {')
  ed('start := slices.Index(changed, v)\n\tfor _, u := range changed[max(start, 0):] {','for _, u := range changed[start:] {')
 elif mode=='inventory':
  ed('deps := map[[32]byte]map[[32]byte]bool{}\n\trecs := map[[32]byte]*authRecord{}','deps := map[[32]byte]map[[32]byte]bool{}\n\trecs := make(map[[32]byte]*authRecord,len(files))')
  ed('var changed []int32\n\tisChanged := map[int32]bool{}','changed := make([]int32,0,len(rep.Changes))\n\tisChanged := make(map[int32]bool,len(rep.Changes))')
  ed('state := map[int32]string{}\n','state := make(map[int32]string,len(changed))\n')
 elif mode=='pieces':
  p=s.index('func (g *rgGraph) writeBlob(')
  q=s.index('\n}',p)
  a='defer b.Abort()\n\tvar ps []authPiece\n\toff := 0'
  assert s[p:q].count(a)==1
  s=s[:p]+s[p:q].replace(a,'defer b.Abort()\n\tvar ps []authPiece\n\tif len(ends)>1 {ps=make([]authPiece,0,len(ends))}\n\toff := 0',1)+s[q:]

 elif mode=='meta':
  p0=s.index('func (g *rgGraph) deltaShell(')
  q0=s.index('\n}',p0)
  a=s.index('\trec := authRecord{',p0,q0)
  b=s.index('\to.write += o.meta',a,q0)
  s=s[:a]+""" n,err:=g.deltaMetadataLen(nd.size,o.bases,ps)
 if err!=nil {return err}
 o.meta=g.roundMeta(n)
"""+s[b:]
  ed('func (g *rgGraph) deltaShell(', """// deltaMetadataLen prices the exact Delta authority record emitted by deltaShell
// (generation one and the 16-word sketch), without materializing its digest,
// hashes, zero sketch or CRC. The actual publication still marshals the record.
func (g *rgGraph) deltaMetadataLen(size int64,bases []int32,pieces []authPiece) (int64,error) {
 if size<1 || len(bases)>xdMaxBases || len(pieces)>authMaxPieces {return 0,errAuthLimit}
 bytes:=func(v uint64) int {return max(1,(bits.Len64(v)+6)/7)}
 n:=len(authMagic)+3+32+bytes(uint64(size))+1+1+16*8+1+bytes(uint64(len(pieces)))+4
 for _,b:=range bases {n+=32+bytes(uint64(g.nodes[b].size))}
 for _,p:=range pieces {n+=32+bytes(uint64(p.Len))}
 return int64(n),nil
}

func (g *rgGraph) deltaShell(""")
 elif mode=='hybrid':
  ed('if _, ok := g.prep[e.opt(v)]; ok || g.pol.FastReencode || g.pol.RetainDeltaPlans || g.planWorkers() <= 1 {',
     'if o := e.opt(v); g.plans[o.sum] != nil || g.pol.FastReencode || g.planWorkers() <= 1 {\n  return\n }\n if _, ok := g.prep[e.opt(v)];ok {')
  ed('if state[u] != "" || o.kind != rgDelta || o.win {',
     'if state[u] != "" || o.kind != rgDelta || o.win || g.plans[o.sum]!=nil {')
 elif mode=='sources':
  ed('out := make([]rgPrepared, len(batch))\n\trgParallel','sources:=g.preparedSources(e,batch)\n\tout := make([]rgPrepared, len(batch))\n\trgParallel')
  ed('out[i].blob, out[i].err = g.encodeBlob(ctx, g.nodes[u], e.opt(u), nil)','out[i].blob, out[i].err = g.encodeBlobWith(ctx, g.nodes[u], e.opt(u), nil,sources)')
  ed('func (g *rgGraph) encodeBlob(ctx context.Context, nd *rgNode, o *rgOpt, rep *OptimizeReport) ([]byte, error) {\n\ts := g.s\n\ttarget, err := s.manifestBytes(nd.obj.man)','''func (g *rgGraph) encodeBlob(ctx context.Context, nd *rgNode, o *rgOpt, rep *OptimizeReport) ([]byte, error) {
 return g.encodeBlobWith(ctx,nd,o,rep,nil)
}

// rgPrepSource shares immutable logical source bytes only within one preparation
// batch. A read error is not retained: other jobs still get their own attempt.
type rgPrepSource struct {
 mu sync.Mutex
 data []byte
 loaded bool
}

func (p *rgPrepSource) load(read func() ([]byte,error)) ([]byte,error) {
 p.mu.Lock()
 defer p.mu.Unlock()
 if p.loaded {return p.data,nil}
 b,err:=read()
 if err==nil {p.data,p.loaded=b,true}
 return b,err
}

// Bind only repeated source nodes from this batch, in deterministic plan order.
// Reserve at most one quarter of batch budget for held shared materialization.
func (g *rgGraph) preparedSources(e *rgEval,batch []int32) map[*rgNode]*rgPrepSource {
 remaining:=min(rgPrepBytes/4,64<<20)
 if remaining<8192 {return nil}
 seen:=make(map[*rgNode]bool,len(batch))
 var shared map[*rgNode]*rgPrepSource
 add:=func(nd *rgNode) {
  if nd.size<8192 || nd.size>remaining || nd.obj==nil || shared[nd]!=nil {return}
  if seen[nd] {
   if shared==nil {shared=make(map[*rgNode]*rgPrepSource)}
   shared[nd]=new(rgPrepSource)
   remaining-=nd.size
  } else {seen[nd]=true}
 }
 for _,v:=range batch {
  add(g.nodes[v])
  o:=e.opt(v)
  order:=o.enc
  if order==nil {order=o.bases}
  for _,u:=range order {add(g.nodes[u])}
 }
 return shared
}

func (g *rgGraph) encodeBlobWith(ctx context.Context, nd *rgNode, o *rgOpt, rep *OptimizeReport, shared map[*rgNode]*rgPrepSource) ([]byte, error) {
 s:=g.s
 read:=func(n *rgNode)([]byte,error){
  if p:=shared[n];p!=nil {return p.load(func()([]byte,error){return s.manifestBytes(n.obj.man)})}
  return s.manifestBytes(n.obj.man)
 }
 target, err := read(nd)''')
  ed('bb, err := s.manifestBytes(g.nodes[b].obj.man)\n\t\tif err != nil {','bb, err := read(g.nodes[b])\n\t\tif err != nil {')
Path(dst).write_text(s)
