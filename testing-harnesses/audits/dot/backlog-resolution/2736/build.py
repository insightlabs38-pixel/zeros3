from pathlib import Path
import sys,difflib
p=Path(sys.argv[1]);base=p.read_text()
needle='\tkin, err := g.nominate(ctx, outside)\n\tif err != nil {\n\t\treturn nil, err\n\t}\n'
assert base.count(needle)==1
replacement=needle+'''\t// Named model peers are a bounded extension of internal scheduled slices,
\t// not a broader public prefix. Charge them against the remaining
\t// ordinary sibling/kin nomination budget.
\tvar modelRoom int64 = optSiblingBytes
\tfor _, d := range near {
\t\tmodelRoom = max(0, modelRoom-d.bytes)
\t}
\tfor _, lm := range kin {
\t\tmodelRoom = max(0, modelRoom-lm.man.TotalLength)
\t}
\tmodelKin, err := g.nominateModelKin(ctx, outside, kin, modelRoom)
\tif err != nil {
\t\treturn nil, err
\t}
\tkin = append(kin, modelKin...)
\tg.nominated += len(modelKin)
'''
s=base.replace(needle,replacement)
anchor='// nominate returns the manifests of outside contents that the slice\'s arrivals resemble more than anything it models.\n'
assert s.count(anchor)==1
helper=r'''// Model nomination is advisory: read only bounded native Safetensors headers,
// never infer ancestry from a shared layout. The existing optimizer still
// validates candidate bodies and decides whether any representation pays.
const optModelHeaderMax = 1 << 20
const optModelHeaderBudget = 16 << 20
const optModelHeaderProbes = 64

func optModelKey(key string) bool {
	return strings.HasSuffix(strings.ToLower(key), ".safetensors")
}

func (s *Store) optModelSignature(ctx context.Context, man manifestV1, budget *int64) ([32]byte, bool) {
	var zero [32]byte
	if man.TotalLength < zn7MinObject || *budget < 8 || ctx.Err() != nil {
		return zero, false
	}
	r := s.newAuthObjAt(man)
	r.ctx = ctx
	defer r.close()
	var pre [8]byte
	*budget -= 8
	if n, err := r.ReadAt(pre[:], 0); err != nil || n != len(pre) {
		return zero, false
	}
	length := binary.LittleEndian.Uint64(pre[:])
	if length < 2 || length > optModelHeaderMax || length > uint64(*budget) || length > uint64(man.TotalLength-8) {
		return zero, false
	}
	*budget -= int64(length)
	f, err := repSTParse(r, man.TotalLength, repSTOptions{MaxHeader: optModelHeaderMax, AllowUnknownDType: true})
	if err != nil || len(f.Tensors) == 0 {
		return zero, false
	}
	h := sha256.New()
	var nbuf [8]byte
	put := func(v uint64) {
		binary.LittleEndian.PutUint64(nbuf[:], v)
		h.Write(nbuf[:])
	}
	str := func(v string) {
		put(uint64(len(v)))
		h.Write([]byte(v))
	}
	useful := false
	put(uint64(len(f.Tensors)))
	for _, t := range f.Tensors {
		str(t.Name)
		str(t.DType)
		put(uint64(len(t.Shape)))
		for _, d := range t.Shape {
			put(uint64(d))
		}
		useful = useful || t.DType == "F32" || t.DType == "F16" || t.DType == "BF16"
	}
	if !useful {
		return zero, false
	}
	var sum [32]byte
	h.Sum(sum[:0])
	return sum, true
}

func (g *rgGraph) nominateModelKin(ctx context.Context, outside, kin []liveMan, room int64) ([]liveMan, error) {
	pol := g.pol
	if len(pol.scopes) == 0 || !pol.AllowDelta || pol.NoZN7 || pol.noKin || pol.SparseFiles || pol.MaxTargets > 0 || room < zn7MinObject {
		return nil, nil
	}
	mine := make(map[[32]byte]bool)
	type modelCandidate struct {
		bucket string
		when time.Time
		signature [32]byte
	}
	var models []modelCandidate
	budget := int64(optModelHeaderBudget)
	probes := 0
	for _, nd := range g.nodes {
		mine[nd.sha] = true
		if nd.obj == nil || nd.fixed || !nd.live || nd.size < zn7MinObject || !optModelKey(nd.obj.key) || probes >= optModelHeaderProbes/2 || budget < 8 {
			continue
		}
		probes++
		if sig, ok := g.s.optModelSignature(ctx, nd.obj.man, &budget); ok {
			models = append(models, modelCandidate{nd.obj.bucket, nd.obj.t, sig})
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(models) == 0 {
		return nil, nil
	}
	for _, lm := range kin {
		if sha, err := decodeHexSHA256(lm.man.ObjectSHA256); err == nil {
			mine[sha] = true
		}
	}
	type peer struct {
		index int
		dt time.Duration
	}
	comparePeer := func(a,b peer) int {
		x,y:=outside[a.index],outside[b.index]
		return cmp.Or(cmp.Compare(a.dt,b.dt),y.man.CreatedAt.Compare(x.man.CreatedAt),cmp.Compare(x.bucket,y.bucket),cmp.Compare(x.key,y.key),cmp.Compare(x.man.ManifestUUID,y.man.ManifestUUID))
	}
	var peers []peer
	for i, lm := range outside {
		if lm.man.TotalLength < zn7MinObject || lm.man.TotalLength > room || !optModelKey(lm.key) {
			continue
		}
		sha, err := decodeHexSHA256(lm.man.ObjectSHA256)
		if err != nil || mine[sha] {
			continue
		}
		dt := time.Duration(math.MaxInt64)
		matched := false
		for _, m := range models {
			if lm.bucket != m.bucket {
				continue
			}
			d := lm.man.CreatedAt.Sub(m.when)
			if d < 0 {
				if d == time.Duration(math.MinInt64) {
					d = time.Duration(math.MaxInt64)
				} else {
					d = -d
				}
			}
			dt = min(dt, d)
			matched = true
		}
		if matched {
			c:=peer{i,dt}
			at,_:=slices.BinarySearchFunc(peers,c,comparePeer)
			if at<optModelHeaderProbes {
				peers=slices.Insert(peers,at,c)
				peers=peers[:min(len(peers),optModelHeaderProbes)]
			}
		}
	}
	var out []liveMan
	probed:=map[string]bool{}
	for _, q := range peers {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if probes >= optModelHeaderProbes || budget < 8 || len(out) >= optSiblingDirs || room < zn7MinObject {
			break
		}
		lm := outside[q.index]
		sha, _ := decodeHexSHA256(lm.man.ObjectSHA256)
		probeKey:=lm.bucket+"\x00"+string(sha[:])
		if mine[sha] || probed[probeKey] || lm.man.TotalLength > room {
			continue
		}
		probed[probeKey]=true
		probes++
		sig, ok := g.s.optModelSignature(ctx, lm.man, &budget)
		if !ok || !slices.ContainsFunc(models, func(m modelCandidate) bool {return m.bucket == lm.bucket && m.signature == sig}) {
			continue
		}
		mine[sha]=true
		out = append(out, lm)
		room -= lm.man.TotalLength
		if g.pc != nil {
			if sc:=optScopeOf(nsKey(lm.bucket,lm.key)); !slices.Contains(g.pc.near,sc) {
				g.pc.near=append(g.pc.near,sc)
			}
		}
	}
	return out, nil
}

'''
s=s.replace(anchor,helper+anchor)
# gofmt the inserted code only using gofmt on whole source, existing owner is gofmt clean
Path('/workspace/scratch/59970b1bf780/zs-2736-candidate.go').write_text(s)
import subprocess
subprocess.run(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt','-w','/workspace/scratch/59970b1bf780/zs-2736-candidate.go'],check=True)
s=Path('/workspace/scratch/59970b1bf780/zs-2736-candidate.go').read_text()
Path('studies/2736/native.patch').write_text(''.join(difflib.unified_diff(base.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
