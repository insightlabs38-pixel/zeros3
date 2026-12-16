from pathlib import Path
import sys
p,q=map(Path,sys.argv[1:]);s=p.read_text()
a=s.index('func (srv *Server) handleListObjectsV2(');z=s.index('// xmlAppendListKey',a);f=s[a:z]
old='\tfor _, obj := range page.contents {'
i=f.index(old)
f=f[:i]+'''	mode:=ma4324Mode.Load()
	if mode&1!=0 && page.truncated {
		size+=len("<NextContinuationToken></NextContinuationToken>")+base64.RawURLEncoding.EncodedLen(len(continuationTokenVersion)+len(page.lastConsumedKey))
	}
'''+f[i:]
old='\t\tb = xmlAppendElem(b, "NextContinuationToken", encodeContinuationToken(page.lastConsumedKey))'
assert f.count(old)==1
f=f.replace(old,'''		if mode&2!=0 {
			b=append(b,"<NextContinuationToken>"...)
			b=ma4324AppendToken(b,page.lastConsumedKey)
			b=append(b,"</NextContinuationToken>"...)
		} else {
'''+old+'''
		}''')
f+='''// A base64 URL token contains no characters that require XML escaping.
func ma4324AppendToken(dst []byte,key string)[]byte{
	const aligned=len(continuationTokenVersion)/3*3
	dst=base64.RawURLEncoding.AppendEncode(dst,[]byte(continuationTokenVersion[:aligned]))
	var prefix [3]byte
	n:=copy(prefix[:],continuationTokenVersion[aligned:])
	m:=0
	if n!=0 {
		m=copy(prefix[n:],key)
		dst=base64.RawURLEncoding.AppendEncode(dst,prefix[:n+m])
	}
	return base64.RawURLEncoding.AppendEncode(dst,[]byte(key[m:]))
}

'''
q.write_text(s[:a]+f+s[z:])
