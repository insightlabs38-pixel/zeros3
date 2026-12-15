from pathlib import Path
import re
import subprocess,sys
a,b=map(Path,sys.argv[1:]);r=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(r/'ma3510/generate.py'),str(a),str(b)],check=True)
s=b.read_text()
field='\tuploads map[string]*multipartUpload\n'
assert s.count(field)==1
s=s.replace(field,field+'\tma3516Counts map[string]int\n')
pattern=r'(?ms)^(\t+)s\.uploads\[(p\.UploadID|uploadID)\] = (&multipartUpload\{.*?^\1\})'
s,n=re.subn(pattern,lambda m:m[1]+'s.ma3516AddUpload('+m[2]+', '+m[3]+')',s)
assert n==2
assert s.count('s.uploads[row.ID] = u')==1
s=s.replace('s.uploads[row.ID] = u','s.ma3516AddUpload(row.ID,u)')
for x,count in [('p.UploadID',3),('uploadID',2)]:
    assert s.count('delete(s.uploads, '+x+')')==count
    s=s.replace('delete(s.uploads, '+x+')','s.ma3516RemoveUpload('+x+')')
for x in ['s.buckets, s.uploads = buckets, uploads','s.buckets, s.uploads = staged.buckets, staged.uploads']:
    assert s.count(x)==1
    s=s.replace(x,x+'\n\ts.ma3516Counts=nil')
i=s.index('func (s *Store) deleteBucket(');j=s.index('\n// DeleteObject',i)
v=s[i:j]
p='\tstarted := time.Now()'
q='\tpayload, err := json.Marshal(journalDeleteBucketPayload{Bucket: name})'
x=v.index(p);y=v.index(q,x)
v=v[:x]+'''	if s.ma3516HasMultipart(name) { return errBucketNotEmpty }
'''+v[y:]
h='''var ma3516Enabled atomic.Bool
var ma3516TestHigh atomic.Int64
var ma3516Builds atomic.Int64

func ma3516Limit() int {
	if n:=ma3516TestHigh.Load();n>0 {return int(n)}
	return 16384
}

func (s *Store) ma3516Adjust(bucket string,delta int) {
	value:=s.ma3516Counts[bucket]+delta
	if value==0 {delete(s.ma3516Counts,bucket);return}
	s.ma3516Counts[bucket]=value
}

func (s *Store) ma3516AddUpload(id string,upload *multipartUpload) {
	if s.ma3516Counts!=nil {
		if old:=s.uploads[id];old!=nil {s.ma3516Adjust(old.bucket,-1)}
		s.ma3516Adjust(upload.bucket,1)
	}
	s.uploads[id]=upload
}

func (s *Store) ma3516RemoveUpload(id string) {
	if s.ma3516Counts!=nil {
		if old:=s.uploads[id];old!=nil {s.ma3516Adjust(old.bucket,-1)}
	}
	delete(s.uploads,id)
	if s.ma3516Counts!=nil && len(s.uploads)<max(1,ma3516Limit()/2) {s.ma3516Counts=nil}
}

func (s *Store) ma3516HasMultipart(bucket string) bool {
	if ma3516Enabled.Load() && s.ma3516Counts!=nil {return s.ma3516Counts[bucket]>0}
	started:=time.Now()
	visits:=0
	for _,up:=range s.uploads {
		visits++
		if up.bucket==bucket {
			ma3510DeleteVisits.Add(int64(visits))
			ma3510ScanNS.Add(time.Since(started).Nanoseconds())
			return true
		}
	}
	ma3510DeleteVisits.Add(int64(visits))
	ma3510ScanNS.Add(time.Since(started).Nanoseconds())
	if ma3516Enabled.Load() && len(s.uploads)>=ma3516Limit() {
		counts:=make(map[string]int)
		for _,up:=range s.uploads {counts[up.bucket]++}
		s.ma3516Counts=counts
		ma3516Builds.Add(1)
	}
	return false
}

'''
b.write_text(s[:i]+h+v+s[j:])
