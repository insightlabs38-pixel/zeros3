from pathlib import Path
import sys

a,b=map(Path,sys.argv[1:]);s=a.read_text()
i=s.index("func nativeObjectDescription(")
j=s.index("\n// replicateNativeNamespace",i)
m=s[i:j]
m=m.replace("var bytes int64","var bytes int64\n\tmode := nativeDigestTrialMA4904.Load()",1)
old="_, digest, err := normalizedSyncDigest(c.SHA256, c.Length)"
assert m.count(old)==1
m=m.replace(old,"_, digest, err := tryNativeDigestMA4904(c.SHA256,c.Length,mode)")
s=s[:i]+m+s[j:]
s+="""

var nativeDigestTrialMA4904 atomic.Int32

// Test-only variant scoped to independently JSON-decoded descriptor strings.
func tryNativeDigestMA4904(hexDigest string, length int64, mode int32) ([32]byte, string, error) {
	if mode==0 {return normalizedSyncDigest(hexDigest,length)}
	sum, err := decodeHexSHA256(hexDigest)
	if err != nil {
		return sum, "", fmt.Errorf("invalid chunk digest: %w", err)
	}
	if length <= 0 || length > maxSyncChunkBytes {
		return sum, "", fmt.Errorf("invalid chunk length %d (want 1..%d)", length, maxSyncChunkBytes)
	}
	if mode==1 {
		if strings.IndexAny(hexDigest,"ABCDEF")<0 {return sum,hexDigest,nil}
	} else {
		isLower:=true
		for i:=0;i<len(hexDigest);i++ {
			c:=hexDigest[i]
			if 'A'<=c && c<='F' {isLower=false;break}
		}
		if isLower {return sum,hexDigest,nil}
	}
	return sum, hex.EncodeToString(sum[:]), nil
}
"""
b.write_text(s)
