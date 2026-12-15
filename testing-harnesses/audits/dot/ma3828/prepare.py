from pathlib import Path
import subprocess
import sys
owner,candidate,test_in,test_out=map(Path,sys.argv[1:])
subprocess.run([sys.executable,"ma3800/generate.py",str(owner),str(candidate)],check=True)
s=candidate.read_text()
# Preserve the byte-identical read work and use request size as an ownership
# guard, not a buffer sizing hint or a persistent cache policy.
s=s.replace("ma3800ReadRange(t, body, off, n, w, ma3800Reuse)","exeReadRangeWithScratch(t, body, off, n, w, true)")
s=s.replace("ma3800Scratch","exeRangeScratch").replace("ma3800ReadRange","exeReadRangeWithScratch").replace("ma3800ReadPcln","readPclnScratch").replace("ma3800ReadRegion","readRegionScratch")
assert s.count("if reuse { scratch = &exeRangeScratch{} }")==1
s=s.replace("if reuse { scratch = &exeRangeScratch{} }","if reuse && n >= 1<<20 { scratch = &exeRangeScratch{} }")
assert "ma3800" not in s
candidate.write_text(s)
q=test_in.read_text().replace("ma3800ReadRange","exeReadRangeWithScratch").replace("ma3800","ma3828").replace("MA3800","MA3828")
q=q.replace("var ma3828Reuse bool\n","")
test_out.write_text(q)
