from pathlib import Path
import sys
probe,build,dest=sys.argv[1:]
s=Path(probe).read_text()
a=s.index("func TestMA2783TierOrder(")
b=s.index("func TestMA2783ReadPackBytes",a)
s=s[:a]+s[b:]
s=s.replace('"slices"\n','')
s=s.replace('if m.Runs < 3 {','if os.Getenv("MA2785_SINGLE")=="1" && len(w.packSnap().levels)!=1 { t.Fatal("wrong single level path") }\n\tif os.Getenv("MA2785_SINGLE")!="1" && m.Runs < 3 {')
s=s.replace("""	if ma2783Count {
		rounds = 2048
	}
""","").replace("\t\tl0 := ma2783Levels.Load()\n","").replace("\t\tlevels := ma2783Levels.Load() - l0\n","")
s=s.replace("TestMA2783ReadPackBytes","TestMA2785ReadPackBytes").replace("MA2783 shape=","MA2785 shape=")
s=s.replace("count=%t ","").replace(" levels=%d","").replace("ma2783Count, ","").replace("digest, levels, reads","digest, reads")
assert "ma2783Count" not in s and "ma2783Levels" not in s
Path(dest).write_text(s)
p=Path(build).read_text()
p=p.replace('defer w.Close()', 'defer w.Close()\n\tmustOK(t,w.prepareTier(tierCold))\n\tmustOK(t,w.ensureStoreFormat(storeFormatVersionTiers))')
p=p.replace('TestMA2777BuildArchivePacks','TestMA2785BuildColdPacks').replace('tierHot','tierCold')
p=p.replace('os.Getenv("MA2777_BUILD")','os.Getenv("MA2785_BUILD")')
Path(dest).with_name('cold_corpus_test.go').write_text(p)
