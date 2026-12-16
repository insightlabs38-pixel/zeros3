from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text();start=s.index('func xmlAppendListKey(');end=s.index('// =============================================================================',start)
f=s[start:end]
x='\tb = sigv4AppendEncoded(b, key)'
assert f.count(x)==1
f=f.replace(x,'''	if len(key) >= 64 {
		b = xmlAppendListURLEncodedRuns(b, key)
	} else {
		b = sigv4AppendEncoded(b, key)
	}''')
f+='''// xmlAppendListURLEncodedRuns copies unreserved spans at once.
// The signer still uses the original byte encoder.
func xmlAppendListURLEncodedRuns(b []byte, key string) []byte {
	last := 0
	for i := 0; i < len(key); i++ {
		c := key[i]
		if !isUnreservedByte(c) {
			if i > last {
				b = append(b, key[last:i]...)
			}
			b = append(b, '%', upperHexDigits[c>>4], upperHexDigits[c&15])
			last = i + 1
		}
	}
	return append(b, key[last:]...)
}

'''
b.write_text(s[:start]+f+s[end:])
