from pathlib import Path
import difflib
p=Path(__file__).resolve().parent
s=(p.parent/'df6566/pristine/zeros3.go').read_text()
a=s.index('func dwDcoreStats('); b=s.index('// RawProgramBytes',a)
stat='''func dwDcoreStats(ops []dwDcoreOp) dwDcoreProgStats {
 var s dwDcoreProgStats
 var small [8]int
 var overflow map[int]int
 for _, o := range ops {
  if o.Base < 0 {
   if n:=o.N; n>0 {
    s.LitBytes+=n
    full, tail:=n/dwDcoreLitSplit,n%dwDcoreLitSplit
    s.Lits+=int(full)
    s.LitProg+=full*(dwDcoreLitSplit+1+4)
    if tail!=0 { s.Lits++; s.LitProg+=tail+1+int64(dwDcore_uvLen(uint64(tail))) }
   }
   continue
  }
  var ord int
  if overflow != nil {
   var exists bool
   ord,exists=overflow[o.Base]
   if !exists { ord=s.Bases;overflow[o.Base]=ord;s.Bases++ }
  } else {
   for ord<s.Bases && small[ord]!=o.Base {ord++}
   if ord==s.Bases {
    if ord<len(small) {small[ord]=o.Base} else {
     overflow=make(map[int]int,len(small)*2)
     for i,x:=range small {overflow[x]=i}
     overflow[o.Base]=ord
    }
    s.Bases++
   }
  }
  s.Copies++
  s.CopyBytes += o.N
  s.CopyProg += 1 + int64(dwDcore_uvLen(uint64(ord))+dwDcore_uvLen(uint64(o.Off))+dwDcore_uvLen(uint64(o.N)))
 }
 return s
}

func dwDcoreLiteralBytes(ops []dwDcoreOp) int64 {
 var n int64
 for _,o:=range ops { if o.Base<0 && o.N>0 {n+=o.N} }
 return n
}

'''
sl=s[a:b]
mat=s[:a]+stat+s[b:]
needle='dwDcoreEstimateProgram(ops, dwDcoreEstimateOpts{}).Stats.LitBytes'
assert mat.count(needle)==1
mat=mat.replace(needle,'dwDcoreLiteralBytes(ops)')
needle='''		out := make([]byte, 0, total)
		for _, op := range ops {
			if op.Base < 0 {
				out = append(out, op.Lit...)
			}
		}
		return out'''
rep='''		// Estimation consumes the sample synchronously and never mutates it.
		// Keep the first borrowed span if the entire sample is contiguous.
		var out []byte
		var owned bool
		for _, op := range ops {
			if op.Base >= 0 || len(op.Lit) == 0 {
				continue
			}
			if out == nil {
				out = op.Lit
			} else {
				if !owned {
					b := make([]byte, 0, total)
					out = append(b, out...)
					owned = true
				}
				out = append(out, op.Lit...)
			}
		}
		return out'''
assert mat.count(needle)==1
mat=mat.replace(needle,rep)
(p/'src'/'zeros3.go').write_text(mat)
a=s.index('func dwDcore_sampleLiterals('); b=s.index('// ErrTooLarge',a)
ref=sl+s[a:b]
ref=ref.replace('dwDcoreStats','ma1031OldStats').replace('dwDcore_sampleLiterals','ma1031OldSample').replace('dwDcoreEstimateProgram','ma1031OldEstimate').replace('dwDcore_entropyRatio','ma1031OldEntropy')
(p/'src'/'ma1031_ref_test.go').write_text('package main\n\nimport "math"\n\n'+ref)
