from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
i=s.index('func (srv *Server) handleListBuckets('); j=s.index('\nfunc ',i+6)
old=s[i:j]
assert old.count('result.Buckets[i]')==1 and old.count('writeXML(w, http.StatusOK, result)')==1
a='''var ma3498BucketView atomic.Int32

func ma3498AppendRoster(b []byte, buckets []bucketEntry) []byte {
	b=append(b, xml.Header+"<ListAllMyBucketsResult><Buckets>"...)
	for _, entry:=range buckets {
		b=append(b,"<Bucket>"...)
		b=xmlAppendElem(b,"Name",entry.name)
		b=append(b,"<CreationDate>"...)
		b=appendISO8601(b,entry.createdAt)
		b=append(b,"</CreationDate></Bucket>"...)
	}
	return append(b,"</Buckets></ListAllMyBucketsResult>"...)
}

func (srv *Server) handleListBuckets(w http.ResponseWriter) {
	buckets:=srv.store.ListBuckets()
	mode:=ma3498BucketView.Load()
	capacity:=512
	if mode&2!=0 { capacity=max(capacity, min(len(buckets),8192)*96) }
	if mode&1!=0 {
		writeXMLBody(w,http.StatusOK,ma3498AppendRoster(make([]byte,0,capacity),buckets))
		return
	}
	result:=listAllMyBucketsResult{Buckets:make([]xmlBucket,len(buckets))}
	for i,b:=range buckets {
		result.Buckets[i]=xmlBucket{Name:b.name,CreationDate:iso8601(b.createdAt)}
	}
	writeXMLBody(w,http.StatusOK,result.appendXML(make([]byte,0,capacity)))
}
'''
b.write_text(s[:i]+a+s[j:])
