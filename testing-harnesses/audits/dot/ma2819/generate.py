from pathlib import Path
import sys
src,dst=sys.argv[1:]
s=Path(src).read_text()
lo=s.index('func verifyPackFileSeed(')
hi=s.index('\n}\n',lo)+3
f=s[lo:hi]
old='''	payload := make([]byte, maxPackedChunkBytes)
	var decoded []byte'''
new='''	maxStored, maxDecoded := maxPackedChunkBytes, maxPackedChunkBytes
	if ma2819Bounds {
		// These are the validated index rows, not unverified header lengths.
		maxStored, maxDecoded = 0, 0
		for i := range entries {
			e := &entries[i]
			maxStored = max(maxStored, int(e.stored))
			if e.codec != packCodecRaw {
				maxDecoded = max(maxDecoded, int(e.logical))
			}
		}
	}
	payload := make([]byte, maxStored)
	var decoded []byte'''
assert f.count(old)==1 and f.count('decoded = make([]byte, maxPackedChunkBytes)')==1
f=f.replace(old,new).replace('decoded = make([]byte, maxPackedChunkBytes)','decoded = make([]byte, maxDecoded)')
f+='\n\nvar ma2819Bounds = os.Getenv("MA2819_MODE") == "sized"\n'
Path(dst).write_text(s[:lo]+f+s[hi:])
