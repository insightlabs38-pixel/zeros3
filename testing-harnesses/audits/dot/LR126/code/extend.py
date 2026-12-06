from pathlib import Path
src=Path('work/lr7_test.go').read_text()
a=src.index('func lr7Build(')
b=src.index('\ntype lr7Pack',a)
s=src[a:b].replace('func lr7Build(t *testing.T, data []byte, profile int) *lr7Trace {','func lr126Build(t *testing.T, old, fresh []byte, profile int) *lr126Trace {')
s=s.replace('tr := new(lr7Trace)', '''env := &lr126Trace{lr7Trace:new(lr7Trace)}
	tr := env.lr7Trace''')
s=s.replace('body := lr7BodyFor(data, profile, tick, stream, object)','''data := old
			if tick >= lr7Ingest/2 && (profile==0 || (stream+tick)%4 != 0) { data=fresh }
			body := lr7BodyFor(data, profile, tick, stream, object)''')
s=s.replace('c := newCDCChunker', '''nominal := root.expiry
			if profile==1 && ttl>=5 && (tick+int(order))%9==1 && tick+25>root.expiry {
				root.expiry=min(root.expiry+6,tick+25)
			}
			c := newCDCChunker''',1)
s=s.replace('tr.roots[tick] = append(tr.roots[tick], root)','''tr.roots[tick] = append(tr.roots[tick], root)
			env.declared[tick] = append(env.declared[tick], nominal)
			if root.expiry > nominal {
				env.notice[tick+1] = append(env.notice[tick+1],root)
			}''')
s=s.replace('return tr','return env')
a=src.index('func lr7Sim(')
b=src.index('\nfunc TestLR7',a)
sim=src[a:b].replace('func lr7Sim(t *testing.T, tr *lr7Trace, mode string, target int64, deadPct int, packCheck bool) lr7Stats {','func lr126Sim(t *testing.T, env *lr126Trace, mode string, target int64, deadPct int, price int64, packCheck bool) lr126Stats {')
sim=sim.replace('knownEnd := make(','tr:=env.lr7Trace\n knownEnd := make(').replace('var s lr7Stats','var s lr126Stats')
sim=sim.replace('for tick := range lr7Ticks {','''for tick := range lr7Ticks {
		for _, root := range env.notice[tick] {
			for _, id := range root.ref { knownEnd[id] = max(knownEnd[id],root.expiry) }
		}''')
sim=sim.replace('for _, root := range tr.roots[tick] {','for j, root := range tr.roots[tick] {').replace('knownEnd[id] = max(knownEnd[id], root.expiry)','knownEnd[id] = max(knownEnd[id], env.declared[tick][j])')
sim=sim.replace('lr7Place(tr, moves, target, mode, score)','lr126Place(tr, moves, target, mode, score, deadPct, price, &s.merges)')
sim=sim.replace('s.packEpoch += int64(len(pack))','s.packEpoch += int64(len(pack))\n s.peakPacks=max(s.peakPacks,len(pack))')
sim=sim.replace('if packCheck && len(pack)', '''if os.Getenv("LR126_NATIVE") == "1" && tick==30 && target==512<<10 && deadPct==50 &&
			(mode=="arrival" || mode=="policy" || mode=="tail" && price==65536) {
			lr126Native(t,tr,tick,pack,mode,price)
		}
		if packCheck && len(pack)''')
header='''package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"math/rand/v2"
 "os"
	"slices"
	"testing"
)

type lr126Trace struct {
 *lr7Trace
 declared [lr7Ticks][]int
 notice [lr7Ticks][]lr7Root
}
type lr126Stats struct { lr7Stats; merges int64; peakPacks int }
'''
Path('work/lr126_generated_test.go').write_text(header+s+sim)
