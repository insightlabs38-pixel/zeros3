"""Produce post-result refinements against the same baseline, not stack-on diffs."""
from pathlib import Path
import sys
import difflib

root=Path(sys.argv[1])
base=(root/'base.go').read_text()
out=root/'alternatives'
out.mkdir(exist_ok=True)
a=(root/'variants/cursor/zeros3.go').read_text()
assert a.count('var prefix [128]byte')==1
a=a.replace('var prefix [128]byte','''if len(lastKey) > 128-len(continuationTokenVersion) {
		return base64.RawURLEncoding.EncodeToString([]byte(continuationTokenVersion + lastKey))
	}
	var prefix [128]byte''')
a=a.replace('''	var short [128]byte
	n := base64.RawURLEncoding.DecodedLen(len(tok))
	raw := short[:]
	if n > len(short) {
		raw = make([]byte, n)
	}
	n, err := base64.RawURLEncoding.Decode(raw, []byte(tok))''','''	var short [128]byte
	if base64.RawURLEncoding.DecodedLen(len(tok)) > len(short) {
		raw, err := base64.RawURLEncoding.DecodeString(tok)
		if err != nil {
			return "", fmt.Errorf("invalid continuation token")
		}
		s := string(raw)
		if !strings.HasPrefix(s, continuationTokenVersion) {
			return "", fmt.Errorf("unsupported or corrupt continuation token")
		}
		return strings.TrimPrefix(s, continuationTokenVersion), nil
	}
	n, err := base64.RawURLEncoding.Decode(short[:], []byte(tok))''').replace('raw = raw[:n]','raw := short[:n]',1)

b=(root/'variants/verified/zeros3.go').read_text()
b=b.replace('''		if price == nil && c.evictOneIfSufficient(n) {
			c.admitVerifiedBody(key, data, elapsed, n)
			return
		}''','''		if price == nil {
			evicted, allPinned := c.evictOneIfSufficient(n)
			if allPinned {
				c.stats.Refused++
				return
			}
			if evicted {
				c.admitVerifiedBody(key, data, elapsed, n)
				return
			}
		}''')
b=b.replace('func (c *verifiedBodyCache) evictOneIfSufficient(n int) bool {','func (c *verifiedBodyCache) evictOneIfSufficient(n int) (evicted, allPinned bool) {')
b=b.replace('''	if oldest == nil || tied || c.size-cap(oldest.data) > c.limit-n || len(c.cache) > verifiedBodyMaxEntries {
		return false
	}''','''	if oldest == nil {
		return false, true
	}
	if tied || c.size-cap(oldest.data) > c.limit-n || len(c.cache) > verifiedBodyMaxEntries {
		return false, false
	}''')
b=b.replace('c.size -= cap(oldest.data)\n\treturn true','c.size -= cap(oldest.data)\n\treturn true, false')
for name,src in [('cursor-short',a),('verified-pinned',b)]:
 assert src!=base
 (out/(name+'.patch')).write_text(''.join(difflib.unified_diff(base.splitlines(keepends=True),src.splitlines(keepends=True),'a/zeros3.go','b/zeros3.go')))
