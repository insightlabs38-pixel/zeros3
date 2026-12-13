from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index("func TestMA2784BuildSignedPackedFixture")
b=s.index("func TestMA2784SignedPackedSelections",a)
s=s[:a]+s[b:]
s=s.replace("TestMA2784SignedPackedSelections","TestMA2786SignedPackedWindow")
s=s.replace("win0, l0 := ma2784WinHits.Load(), ma2783Levels.Load()","""probe := os.Getenv("MA2786_TRACE")=="1"
	if probe {s.packTrace=&packTrace{}}""")
a=s.index("\tlevels, windows :=")
b=s.index("\n}",a)
s=s[:a]+"""	var windows int64
	if probe {
		windows=s.packTrace.WinReads.Load()
		if authPackWindows && windows==0 {t.Fatal("expected native window fetches")}
		if !authPackWindows && windows!=0 {t.Fatal("unexpected window fetches")}
	}
	t.Logf("MA2786 lane=%s arm=%s pair=%s trace=%t requests=%d bytes=%d windows=%d wall=%d cpu=%d alloc=%d",
		os.Getenv("MA2784_LANE"),os.Getenv("MA2784_MODE"),os.Getenv("MA2784_PAIR"),probe,rounds,check,windows,wall.Nanoseconds(),cpu.Nanoseconds(),b.TotalAlloc-a.TotalAlloc)"""+s[b:]
s=s.replace('"crypto/md5"\n','').replace('"crypto/sha256"\n','').replace('"os/exec"\n','')
assert "ma2783" not in s and "ma2784WinHits" not in s
Path(sys.argv[2]).write_text(s)
