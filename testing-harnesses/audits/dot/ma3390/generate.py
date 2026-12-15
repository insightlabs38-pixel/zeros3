from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
i=s.index('func normalizedSyncDigest(')
j=s.index('// handleZeroS3Sync dispatches',i)
old=s[i:j]
p='''func normalizedSyncDigest(hexDigest string, length int64) ([32]byte, string, error) {
	sum, err := decodeHexSHA256(hexDigest)'''
assert old.startswith(p)
body=old[len(p):].replace('return sum, "", fmt.Errorf','return sum, fmt.Errorf').replace('return sum, hex.EncodeToString(sum[:]), nil','return sum, nil')
s=s[:i]+'''func normalizedSyncDigest(hexDigest string, length int64) ([32]byte, string, error) {
    sum,err:=validatedSyncDigestBytes(hexDigest,length)
    if err!=nil{return sum,"",err}
    return sum,hex.EncodeToString(sum[:]),nil
}

// validatedSyncDigestBytes performs the same validation for binary-only
// callers which do not use corrected hex output.
func validatedSyncDigestBytes(hexDigest string,length int64)([32]byte,error) {
    sum,err:=decodeHexSHA256(hexDigest)'''+body+s[j:]
i=s.index('func encodeBulkDescriptors(');j=s.index('// bulkReader incrementally',i)
v=s[i:j]
assert v.count('sum, _, err := normalizedSyncDigest(d.SHA256, d.Length)')==1
s=s[:i]+v.replace('sum, _, err := normalizedSyncDigest(d.SHA256, d.Length)','sum, err := validatedSyncDigestBytes(d.SHA256, d.Length)')+s[j:]
b.write_text(s)
