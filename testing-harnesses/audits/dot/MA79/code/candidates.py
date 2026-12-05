#!/usr/bin/env python3
"""Derive independently testable ZN7 admission patches from closed DF40."""
import sys
from pathlib import Path
s=Path(sys.argv[1]).read_text()
def rep(a,b):
 global s
 if s.count(a)!=1:raise RuntimeError((s.count(a),a))
 s=s.replace(a,b,1)

def eligible():
 rep("""// tryZN7 plans (and, when applying, commits) a ZN7 container for a model file whose earlier versions or float""","""// A matching name is not sufficient for the planner's numeric encoder.
func authZN7Compatible(t,b ncNumcoreTensor) bool {
	if t.DT==ncNumcoreDRaw||b.DT==ncNumcoreDRaw {return false}
	if t.DT.IsFloat() {
		w:=int64(b.DT.Width())
		return b.DT.IsFloat() && b.Len%w==0 && b.Len/w==t.Len/int64(t.DT.Width())
	}
	if b.DT==t.DT&&b.Len==t.Len { return true } // existing copy/opaque lane
	if t.DT.IsQuant()&&b.DT.IsFloat() {
		_,_,_,n,_,_,ok:=ncNumcore_qgeom(&t)
		w:=int64(b.DT.Width())
		return ok && b.Len%w==0 && b.Len/w==n
	}
	return false
}

// tryZN7 plans (and, when applying, commits) a ZN7 container for a model file whose earlier versions or float""")
 rep("ok && t.DT != ncNumcoreDRaw && binfo.lay.T[k].DT != ncNumcoreDRaw {", "ok && authZN7Compatible(t,binfo.lay.T[k]) {")

def aliases():
 rep("""	hfNames map[string]int
}

var zn7LlamaLayerNames""","""	hfNames map[string]int
	aliases map[string]string // immutable validated target aliases; absent key is no match
}

var zn7LlamaLayerNames""")
 rep("""		alias := zn7LlamaHFName(t.Name)
		if alias == "" {""","""		alias:=target.aliases[t.Name]
		if target.aliases==nil {
			alias=zn7LlamaHFName(t.Name)
		}
		if alias == "" {""")
 rep("""			info = &authZN7Info{lay: lay, name: map[string]int{}}
			if lay.llamaNames {
				info.hfNames = map[string]int{}
			}""","""			info = &authZN7Info{lay: lay, name: make(map[string]int,len(lay.T))}
			if lay.llamaNames {
				info.hfNames = make(map[string]int,len(lay.T))
				info.aliases = make(map[string]string,len(lay.T))
			}""")
 rep("""					if alias := zn7LlamaHFName(tensor.Name); alias != "" {
						info.hfNames[alias] = k
					}""","""					if alias := zn7LlamaHFName(tensor.Name); alias != "" {
						info.hfNames[alias] = k
						info.aliases[tensor.Name]=alias
					}""")

def top():
 rep("""	type bc struct {
		j      int
		shared int64
	}
	var cs []bc
	for _, j := range m.done {""","""	limit:=min(pol.MaxBases,3)
	var fixed [3]authZN7Score
	cs:=fixed[:0]
	for _, j := range m.done {""")
 rep("""			cs = append(cs, bc{j, shared})
		}
	}
	if len(cs) == 0 {
		return false, nil
	}
	sort.Slice(cs, func(a, b int) bool {
		return cmp.Or(cmp.Compare(cs[b].shared, cs[a].shared), cmp.Compare(cs[b].j, cs[a].j)) < 0
	})
	if len(cs) > min(pol.MaxBases, 3) {
		cs = cs[:min(pol.MaxBases, 3)]
	}""","""			cs=authZN7Rank(cs,limit,authZN7Score{j,shared})
		}
	}
	if len(cs) == 0 {
		return false, nil
	}""")
 rep("""// tryZN7 plans (and, when applying, commits) a ZN7 container for a model file whose earlier versions or float""","""type authZN7Score struct { j int; shared int64 }

// Hold just the existing highest-scoring slots. Equal scores still prefer
// the newest canonical order index, exactly like the full prior sort.
func authZN7Rank(cs []authZN7Score,limit int,next authZN7Score) []authZN7Score {
	i:=0
	for i<len(cs) && (cs[i].shared>next.shared || (cs[i].shared==next.shared && cs[i].j>=next.j)) {i++}
	if i>=limit {return cs}
	if len(cs)<limit {cs=append(cs,authZN7Score{})}
	copy(cs[i+1:],cs[i:])
	cs[i]=next
	return cs
}

// tryZN7 plans (and, when applying, commits) a ZN7 container for a model file whose earlier versions or float""")

def guarded():
 rep("""	var usedAux []int
	var added int64
	if c := pol.cache; c != nil && !pol.CompactNumericBases && c.znAdded[o.sha] != 0 {
		added = c.znAdded[o.sha]""","""	var usedAux []int
	var added int64
	var priceKey [32]byte
	if pol.cache!=nil&&!pol.CompactNumericBases {
		priceKey=authZN7PriceKey(o.sha,bases,aux,opts)
	}
	if c := pol.cache; c != nil && !pol.CompactNumericBases && c.znAdded[priceKey] != 0 {
		added = c.znAdded[priceKey]""")
 rep("c.znAdded[o.sha] = added","c.znAdded[priceKey] = added")
 rep("""// tryZN7 plans (and, when applying, commits) a ZN7 container for a model file whose earlier versions or float""","""// A replay cost is valid only for exactly these ordered encoder inputs.
func authZN7PriceKey(id [32]byte,bases []ncNumcoreBaseIn,aux []ncNumcoreAuxIn,opt ncNumcoreEncOpts) [32]byte {
	q:=make([]byte,0,64+40*len(bases)+40*len(aux))
	q=append(q,0x5a,0x37,1)
	q=append(q,id[:]...)
	q=binary.AppendUvarint(q,uint64(len(bases)))
	for _,x:=range bases {
		q=append(q,x.ID[:]...)
		q=binary.AppendUvarint(q,uint64(x.Len))
	}
	q=binary.AppendUvarint(q,uint64(len(aux)))
	for _,x:=range aux {
		q=append(q,x.ID[:]...)
		q=binary.AppendUvarint(q,uint64(len(x.Data)))
	}
	q=binary.AppendUvarint(q,uint64(opt.Workers))
	q=binary.AppendUvarint(q,uint64(opt.Window))
	q=binary.AppendUvarint(q,uint64(opt.MaxStruct))
	q=binary.AppendUvarint(q,uint64(opt.SampleEl))
	var flag byte
	for i,yes:=range []bool{opt.NoNarrow,opt.Structured,opt.Exhaustive,opt.NoVerify,opt.CompactBases} {
		if yes {flag|=1<<i}
	}
	q=append(q,flag)
	return sha256.Sum256(q)
}

// tryZN7 plans (and, when applying, commits) a ZN7 container for a model file whose earlier versions or float""")

def capture():
 rep("""	var usedAux []int
	var added int64""","""	var usedAux []int
	var added int64
	var witness []byte""")
 rep("""		var cw authCountWriter
		stats, err := ncNumcoreEncode(m.ctx, &cw, tgt, tinfo.lay, bases, cands, aux, opts)
		if err != nil {
			return false, nil // not codable as a container: the generic paths decide
		}
		added = cw.n + 96 + 160""","""		cw:=authZN7Capture{keep:pol.Apply}
		stats, err := ncNumcoreEncode(m.ctx, &cw, tgt, tinfo.lay, bases, cands, aux, opts)
		if err != nil {
			return false, nil // not codable as a container: the generic paths decide
		}
		added = cw.n + 96 + 160
		if cw.keep {witness=cw.buf}""")
 rep("""	if _, err := ncNumcoreEncode(m.ctx, pw, tgt, tinfo.lay, bases, cands, aux, opts); err != nil {
		if storeErr := cmp.Or(pw.err, m.ctx.Err()); storeErr != nil {""","""	var encErr error
	if witness!=nil {
		encErr=authZN7WriteCaptured(m.ctx,pw,witness)
	} else {
		_,encErr=ncNumcoreEncode(m.ctx, pw, tgt, tinfo.lay, bases, cands, aux, opts)
	}
	if encErr!=nil {
		if storeErr := cmp.Or(pw.err, m.ctx.Err()); storeErr != nil {""")
 rep("""const authZN7MaxRefs = 8""","""// Count every byte. Keep at most one bounded, fully checked candidate in
// memory and publish nothing from it until the normal admission succeeds.
const authZN7CaptureCap=1<<20
type authZN7Capture struct {
	n int64
	keep bool
	buf []byte
}
func (c *authZN7Capture) Write(p []byte) (int,error) {
	c.n+=int64(len(p))
	if c.keep {
		if c.n>authZN7CaptureCap {
			c.buf=nil
			c.keep=false
		} else {
			if next:=len(c.buf)+len(p);next>cap(c.buf) {
				q:=make([]byte,len(c.buf),min(authZN7CaptureCap,max(next,max(4096,2*cap(c.buf)))))
				copy(q,c.buf)
				c.buf=q
			}
			c.buf=append(c.buf,p...)
		}
	}
	return len(p),nil
}

func authZN7WriteCaptured(ctx context.Context,w io.Writer,data []byte) error {
	for len(data)>0 {
		if err:=ctx.Err();err!=nil{return err}
		n:=min(len(data),xdPieceSize)
		got,err:=w.Write(data[:n])
		if err!=nil{return err}
		if got!=n{return io.ErrShortWrite}
		data=data[n:]
	}
	return nil
}

const authZN7MaxRefs = 8""")

def aliasindex():
 # Depends on the preparation in aliases, but uses dense target ordinals
 # instead of a second alias map keyed by strings.
 rep("aliases map[string]string // immutable validated target aliases; absent key is no match","aliases []string // immutable prepared aliases indexed by target tensor")
 rep("""		alias:=target.aliases[t.Name]
		if target.aliases==nil {
			alias=zn7LlamaHFName(t.Name)
		}
		if alias == "" {""","""		alias := zn7LlamaHFName(t.Name)
		if alias == "" {""")
 rep("info.aliases = make(map[string]string,len(lay.T))","info.aliases = make([]string,len(lay.T))")
 rep("info.aliases[tensor.Name]=alias","info.aliases[k]=alias")
 rep("""func (m *authMigrator) zn7Info(j int) *authZN7Info {""","""func (target *authZN7Info) baseTensorIndex(i int,base *authZN7Info)(int,bool) {
	t:=target.lay.T[i]
	if len(target.aliases)!=len(target.lay.T)||!target.lay.llamaNames {
		return target.baseTensor(t,base)
	}
	if k,ok:=base.name[t.Name];ok {return k,true}
	a:=target.aliases[i]
	if a=="" {return 0,false}
	k,ok:=base.name[a]
	return k,ok
}

func (m *authMigrator) zn7Info(j int) *authZN7Info {""")
 rep("""		for _, t := range tinfo.lay.T {
			if k, ok := tinfo.baseTensor(t, binfo);""","""		for ti, t := range tinfo.lay.T {
			if k, ok := tinfo.baseTensorIndex(ti, binfo);""")
 rep("tinfo.baseTensor(tinfo.lay.T[ti], m.zn7Info(c.j))","tinfo.baseTensorIndex(ti, m.zn7Info(c.j))")

def capturechunks():
 rep("var witness []byte","var witness [][]byte")
 rep("if cw.keep {witness=cw.buf}","if cw.keep {witness=cw.pages}")
 rep("""		encErr=authZN7WriteCaptured(m.ctx,pw,witness)""","""		for _,page:=range witness {
			if encErr=authZN7WriteCaptured(m.ctx,pw,page);encErr!=nil {break}
		}""")
 rep("""	n int64
	keep bool
	buf []byte
}
func (c *authZN7Capture) Write(p []byte) (int,error) {
	c.n+=int64(len(p))
	if c.keep {
		if c.n>authZN7CaptureCap {
			c.buf=nil
			c.keep=false
		} else {
			if next:=len(c.buf)+len(p);next>cap(c.buf) {
				q:=make([]byte,len(c.buf),min(authZN7CaptureCap,max(next,max(4096,2*cap(c.buf)))))
				copy(q,c.buf)
				c.buf=q
			}
			c.buf=append(c.buf,p...)
		}
	}
	return len(p),nil
}""","""	n int64
	keep bool
	pages [][]byte
}
func (c *authZN7Capture) Write(p []byte) (int,error) {
	total:=len(p)
	c.n+=int64(total)
	if !c.keep {return total,nil}
	if c.n>authZN7CaptureCap {
		c.pages=nil
		c.keep=false
		return total,nil
	}
	const pageSize=64<<10
	for len(p)>0 {
		j:=len(c.pages)-1
		if j<0||len(c.pages[j])==pageSize {
			c.pages=append(c.pages,make([]byte,0,pageSize))
			j++
		}
		k:=min(len(p),pageSize-len(c.pages[j]))
		c.pages[j]=append(c.pages[j],p[:k]...)
		p=p[k:]
	}
	return total,nil
}""")

def capturesmall():
 # Keep the measured one-pass benefit without copying a large program's
 # first MiB merely to throw it away after the count.
 rep("cw:=authZN7Capture{keep:pol.Apply}","cw:=authZN7Capture{keep:pol.Apply&&o.man.TotalLength<=authZN7CaptureCap}")

for name in sys.argv[3].split(","):globals()[name]()
Path(sys.argv[2]).write_text(s)
