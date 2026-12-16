from pathlib import Path
import sys
p,q=map(Path,sys.argv[1:]);s=p.read_text()
i=s.index('func listSourceObjects(');j=s.index('// nsReplicateFailure',i)
f=s[i:j].replace('func listSourceObjects(', 'func ma4338ListSourceObjects(').replace('[]xmlContent','[]ma4338Object').replace('var result listBucketResult','var result ma4338Page')
assert f.count('[]ma4338Object')==2 and f.count('var result ma4338Page')==1
types='''// Replication only consumes the listed name and size. Body metadata
// is authenticated and loaded via the same per-object protocol as before.
type ma4338Object struct{
	Key string `xml:"Key"`
	Size int64 `xml:"Size"`
}
type ma4338Page struct{
	XMLName xml.Name `xml:"ListBucketResult"`
	MaxKeys int `xml:"MaxKeys"`
	KeyCount int `xml:"KeyCount"`
	IsTruncated bool `xml:"IsTruncated"`
	NextContinuationToken string `xml:"NextContinuationToken"`
	Contents []ma4338Object `xml:"Contents"`
}

'''
q.write_text(s[:j]+types+f+s[j:])
