from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text().replace("TestMA2576PresetWorkspaceNative","TestMA2580PresetWorkspaceProcess").replace("ma2576Read","ma2580Read").replace("ma2576Archive","ma2580Archive").replace("ma2576Row","ma2580Row")
s=s.replace('\n\t"runtime"','\n\t"runtime"\n\t"strconv"\n\t"syscall"')
a=s.index("\tcontrols := make(");b=s.index("\n\t\t\tcomp := newPackCompressor()",a)
s=s[:a]+'''	mode, err := strconv.Atoi(os.Getenv("MA2580_ARM"))
	mustOK(t, err)
	if mode < 0 || mode > 2 {
		t.Fatal("unknown arm")
	}
	sums := sha256.New()
	{
		{
			arm := mode'''+s[b:]
start=s.index("\t\t\tfor j, rows := range chunks")
end=s.index("\n\t\t\truntime.ReadMemStats(&end)",start)
frag=s[start:end].replace("for j, rows := range chunks","for _, rows := range chunks")
i=frag.index("\t\t\t\tif rep == 0");j=frag.index("\n\t\t\t\tallocated",i)
frag=frag[:i]+"\t\t\t\tsums.Write(sum[:])"+frag[j:]
s=s[:start]+frag+s[end:]
a=s.index('\t\t\tt.Logf("MA2576 arm=')
b=s.index("\n",a)
s=s[:a]+'''			var peak syscall.Rusage
			mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &peak))
			t.Logf("MA2580 arm=%d cap=%s packs=%d presets=%d pack_bytes=%d alloc=%d encode_ns=%d retained=%d peak_kib=%d proof=%x", arm, os.Getenv("GOMEMLIMIT"), len(chunks), presets, allocated, end.TotalAlloc-begin.TotalAlloc, ns, retained, peak.Maxrss, sums.Sum(nil))'''+s[b:]
Path(sys.argv[2]).write_text(s)
