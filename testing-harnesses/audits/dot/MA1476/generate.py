from pathlib import Path
p=Path(__file__).resolve().parent
b=(p.parent/'ma1474/src/zeros3.go').read_text().replace('ma1474','ma1476')
(p/'src/zeros3.go').write_text(b)
s=(p.parent/'ma1474/src/ma1474_test.go').read_text().replace('1474','1476').replace('NativePresetCachePressure','FullPresetCacheCapacity')
a='''b, e := os.ReadFile(x.path)
			mustOK(t, e)'''
assert s.count(a)==1
s=s.replace(a,'''st, e := os.Stat(x.path)
            mustOK(t,e)
            if st.Size()==0{t.Fatal("empty verified native source")}''')
s=s.replace('i < 8; i++','i < 80; i++')
s=s.replace('mustOK(t, os.WriteFile(y.path, b, 0600))','mustOK(t,os.Link(x.path,y.path))')
s=s.replace('ma1476Capacity = 8','ma1476Capacity = packDictCacheEntries')
s=s.replace('"fit", "scan", "cycle-9", "shift"','"fit", "scan", "cycle-65", "shift", "reuse-beyond-ghost"')
s=s.replace('seq[i] = rng.IntN(6)','seq[i] = rng.IntN(32)').replace('i/512*4 + rng.IntN(4)','rng.IntN(24)').replace('4 + i%12','24+i%136')
s=s.replace('case "cycle-9":\n\t\t\t\tseq[i] = i % 9','case "cycle-65":\n seq[i]=i%65\n case "reuse-beyond-ghost":\n seq[i]=i%160')
s=s.replace('base = 8','base = 80').replace('base + rng.IntN(4)','base + rng.IntN(48)').replace('seq[i] = rng.IntN(16)','seq[i] = rng.IntN(160)')
(p/'src/ma1476_test.go').write_text(s)
