from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1268/src/zeros3.go').read_text().replace('ma1268','ma1271')
s=s.replace('mode == 0 || mode == 2 && size > 512<<10','mode == 0 || (mode == 2 || mode == 4) && size > 512<<10')
s=s.replace('if ma1271Mode.Load() == 3 && clipped != nil {','if mode := ma1271Mode.Load(); (mode == 3 || mode == 4) && clipped != nil {')
(p/'src/zeros3.go').write_text(s)
t=(p.parent/'ma1268/src/ma1268_test.go').read_text().replace('ma1268','ma1271').replace('MA1268','MA1271').replace('PoolShapePolicies','OrderedBurstPolicies')
t=t.replace('for _, shortOnly := range []bool{false, true} {\n\t\tt.Run(fmt.Sprint(shortOnly),','for _,layout:=range []string{"short-first","wide-first","short-only"}{\n t.Run(layout,')
t=t.replace('ma1271Mode.Store(int64(mode))','ma1271Mode.Store([... ]int64{0,1,3,4}[mode])')
t=t.replace('''if shortOnly {
							cohort = phases[0]
						}''','''if layout=="short-only"{cohort=phases[0]}else if layout=="wide-first"{cohort=phases[len(phases)-1-(phase%len(phases))]}''')
t=t.replace('short_only=%t','layout=%s').replace('shortOnly, pair, mode','layout, pair, mode')
assert 'shortOnly' not in t
(p/'src/ma1271_test.go').write_text(t)
