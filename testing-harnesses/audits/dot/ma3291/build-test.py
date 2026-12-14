from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
s=s.replace("func TestMA3279AppliedProofPhase(t *testing.T) {","func TestMA3291ActualProofPhase(t *testing.T) {")
s=s.replace('arm := os.Getenv("MA3279_ARM")','arm := os.Getenv("MA3279_ARM")\nma3291Direct.Store(arm=="1")\ndefer ma3291Direct.Store(false)')
s=s.replace("MA3279 exact corpus=","MA3291 exact corpus=")
b.write_text(s)
