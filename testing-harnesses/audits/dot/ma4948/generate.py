from pathlib import Path
import sys
p,q=map(Path,sys.argv[1:]);s=p.read_text()
old='''			*scratch, err = historyRoots(payload, *scratch, strs, func([]byte, [32]byte) {})'''
assert s.count(old)==1
s=s.replace(old,'''			ma4948Rows.Add(1)
			if ma4948ValidateSizes.Load() {
				*scratch, err = historyRootsSizesMA4944(payload, *scratch, strs, func([]byte, [32]byte,int64) {})
			} else {
				*scratch, err = historyRoots(payload, *scratch, strs, func([]byte, [32]byte) {})
			}''')
q.write_text(s+"""
var ma4948Rows atomic.Int64
var ma4948ValidateSizes atomic.Bool
""")
