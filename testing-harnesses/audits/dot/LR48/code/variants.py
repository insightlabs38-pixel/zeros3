#!/usr/bin/env python3
"""Produce the selected narrow patches and test-only paired stock/candidate functions."""
import pathlib as p,sys
raw=p.Path(sys.argv[1]).read_text()
target=p.Path(sys.argv[2]); target.mkdir(parents=True,exist_ok=True)
start=raw.index('func hcBrotliz3Derive(')
stop=raw.index('\nfunc hcBrotliz3_lgBlockCandidates',start)
br=raw[start:stop]
old='\t\tfor stage := 0; stage < 2; stage++ {'
new='''        stages := 2
        // Below the smallest encoder input block, every nondefault lgblock is equivalent:
        // no auto-process, no ring wrap, no alternative finish, and flushes remain explicit.
        if len(body) < 1<<16 {
            stages = 1
        }
        for stage := 0; stage < stages; stage++ {'''
assert br.count(old)==1
brnew=br.replace(old,new)
ls=raw.index('func hcLz4z3Analyze('); lt=raw.index('\nfunc hcLz4z3_commonPrefix',ls)
selected=r'''func hcLz4z3Analyze(plain []byte, seqs []hcLz4z3Seq, independent bool) hcLz4z3Recipe {
    best := hcLz4z3Recipe{Kind: hcLz4z3KindExplicit, Seqs: seqs}
    if !independent { return best }
    vw := func(x int) int { return (bits.Len64(uint64(x)|1)+6)/7 }
    seqWidth := func(q hcLz4z3Seq, last bool) int {
        n := vw(q.Lit)
        if q.Match != 0 || !last { n += vw(q.Match-hcLz4z3_minMatch)+vw(q.Off) }
        return n
    }
    payload := 0
    for i,q := range seqs { payload += seqWidth(q,i+1==len(seqs)) }
    bestLen := 1+vw(len(seqs))+payload
    if bestLen <= 3 { return best }
    longest := 0
    probe := func(id, a int) bool {
        k,ok := hcLz4z3_predictPrefix(id,plain,a,seqs)
        if !ok {return false}
        if k == len(seqs) {
            n := 2+vw(a)
            if n < bestLen {
                bestLen,best = n,hcLz4z3Recipe{Kind:hcLz4z3KindPredicted,Pred:id,Accel:a}
            }
            return n == 3
        }
        if k == 0 || k < longest {return false}
        // Each removed nonterminal sequence costs at least three bytes. Growing the
        // prefix integer costs at most one per step; predictor arguments differ by
        // at most two bytes in the frozen sweep. A shorter prefix cannot improve cost.
        for i:=longest; i<k; i++ {payload -= seqWidth(seqs[i],false)}
        longest=k
        n := 2+vw(a)+vw(k)+vw(len(seqs)-k)+payload
        if n < bestLen {
            bestLen,best = n,hcLz4z3Recipe{Kind:hcLz4z3KindHybrid,Pred:id,Accel:a,Prefix:k,Seqs:seqs[k:]}
        }
        return false
    }
    for _,id:=range [...]int{hcLz4z3PredDefault,hcLz4z3PredContinue,hcLz4z3PredDefault5,hcLz4z3PredPierrec} {
        for _,a:=range hcLz4z3_accelSweep {
            if id == hcLz4z3PredPierrec && a != 1 { break }
            if probe(id,a) {return best}
        }
    }
    for a:=3;a<=12;a++ {if probe(hcLz4z3PredHC,a) {return best}}
    return best
}
'''
(target/'selected.go').write_text(raw[:start]+brnew+raw[stop:ls]+selected+raw[lt:])
stock=raw[ls:lt]
pair=[]
for src,name in [(br,'stockBR'),(brnew,'trialBR')]:
    pair.append(src.replace('hcBrotliz3Derive(payload','lr48'+name+'(attempts *int, payload',1).replace('if r.matches(payload','*attempts++\n                                if r.matches(payload'))
pair+=[stock.replace('hcLz4z3Analyze(', 'lr48StockLZ(',1),selected.replace('hcLz4z3Analyze(', 'lr48TrialLZ(',1)]
(target/'variants_test.go').write_text('package main\nimport ("slices";"math/bits")\n'+''.join(pair))
