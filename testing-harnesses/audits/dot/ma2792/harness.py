from pathlib import Path
import sys
for src,dst in zip(sys.argv[1::2],sys.argv[2::2]):
    s=Path(src).read_text().replace("TestMA2791","TestMA2792Signed")
    s=s.replace("s.SetAuthorityCache(0)","""s.SetAuthorityCache(0)
    trace := os.Getenv("MA2792_TRACE")=="1"
    ctr := new(packTrace)
    if trace {s.packTrace=ctr}""")
    s=s.replace("jobs := ma2791Jobs.Load()", """snapshot := func() [5]int64{return [5]int64{ctr.ReadAts.Load(),ctr.StoredBytes.Load(),ctr.WinReads.Load(),ctr.WinBytes.Load(),ctr.Opens.Load()}}
    var before [5]int64""")
    s=s.replace("var before [5]int64\n\t\truntime.GC()","before := snapshot()\n\t\truntime.GC()")
    if "var before [5]int64" in s:
        s=s.replace("r0 :=", "r0 :=")
        s=s.replace("for phase := 0; phase < 3; phase++ {","for phase := 0; phase < 3; phase++ {\n\t\tbefore=snapshot()")
        s=s.replace("\t\tj := ma2791Jobs.Load()\n","").replace("\t\tjobs = j\n","")
    a=s.index('\t\tt.Logf("MA2791 shape=')
    b=s.index('\n',a)
    kind="wide" if "shape=wide" in s[a:b] else "tiny"
    byteval="n" if kind=="wide" else "check"
    s=s[:a]+'''		after:=snapshot()
		for k:=range after{after[k]-=before[k]}
		t.Logf("MA2792 shape='''+kind+''' arm=%s budget=%s pair=%s phase=%d requests=%d bytes=%d trace=%t readats=%d stored=%d winreads=%d winbytes=%d opens=%d wall=%d cpu=%d alloc=%d",
			os.Getenv("MA2792_WINDOW"),os.Getenv("ZEROS3_CHUNK_CACHE_MIB"),os.Getenv("MA2792_PAIR"),phase,rounds,'''+byteval+''',trace,after[0],after[1],after[2],after[3],after[4],wall.Nanoseconds(),cpu.Nanoseconds(),b.TotalAlloc-a.TotalAlloc)
'''+s[b:]
    # The tiny harness declares the snapshot within the phase. The wide
    # harness declares it once outside both measured phases.
    assert "ma2791" not in s and "var before" not in s if kind=="tiny" else "ma2791" not in s
    Path(dst).write_text(s)
