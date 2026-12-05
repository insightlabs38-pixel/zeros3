from pathlib import Path
import sys
p=Path(sys.argv[1]); dst=Path(sys.argv[2])
s=p.read_text()
old='''buf, err = readPlain(poff, int(k.DecLen))
			if err != nil {
				return rs, err
			}'''
new='''// The warm-up window is separately owned by rf.hist.
			// Each decoded block and the synchronous writer finish using buf here.
			buf = repZSfitBuf(buf, int(k.DecLen))
			if _, err := plain.ReadAt(buf, poff); err != nil {
				return rs, fmt.Errorf("%w: semantic plaintext at %d: %v", repZSErrMismatch, poff, err)
			}'''
assert s.count(old)==1
dst.write_text(s.replace(old,new))
