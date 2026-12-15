from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
i=s.index('func (srv *Server) handleListBuckets(');j=s.index('\nfunc ',i+6)
v=s[i:j]
assert v.count('result.Buckets[i]')==1 and v.count('writeXML(w, http.StatusOK, result)')==1
clean='''func appendBucketRosterXML(b []byte, buckets []bucketEntry) []byte {
	b = append(b, xml.Header+"<ListAllMyBucketsResult><Buckets>"...)
	for _, entry := range buckets {
		b = append(b, "<Bucket>"...)
		b = xmlAppendElem(b, "Name", entry.name)
		b = append(b, "<CreationDate>"...)
		b = appendISO8601(b, entry.createdAt)
		b = append(b, "</CreationDate></Bucket>"...)
	}
	return append(b, "</Buckets></ListAllMyBucketsResult>"...)
}

func (srv *Server) handleListBuckets(w http.ResponseWriter) {
	buckets := srv.store.ListBuckets()
	// Reserve a bounded estimate using the copied roster, not a request field.
	body := appendBucketRosterXML(make([]byte, 0, max(512, min(len(buckets), 8192)*96)), buckets)
	writeXMLBody(w, http.StatusOK, body)
}
'''
b.write_text(s[:i]+clean+s[j:])
