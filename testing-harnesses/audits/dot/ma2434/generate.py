from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text();t=Path(sys.argv[2]).read_text()
lo=t.index('type ma2429Resident struct')
hi=t.index('func ma2429Equal(',lo)
cache=t[lo:hi]
# Do not include the synthetic standalone mutation helper.
a=cache.index('func (c *ma2429Resident) change(')
b=cache.index('func (c *ma2429Resident) page(',a)
cache=cache[:a]+'''// Held: s.mu.
func (c *ma2429Resident) bump(bucket string) {
    c.generations[bucket]++
    if c.bucket==bucket{c.saved=nil}
}
'''+cache[b:]
cache=cache.replace('c.s.ListMultipartUploads(', 'c.s.ma2434UncachedMultipartUploads(')
target='uploads map[string]*multipartUpload'
assert s.count(target)==1
s=s.replace(target,target+'\n\tma2434Roster *ma2429Resident // test-only experiment')
a=s.index('func (s *Store) ListMultipartUploads(')
s=s[:a]+cache+'''
func (s *Store) ListMultipartUploads(bucket,prefix,delimiter,keyMarker,uploadIDMarker string,maxUploads int)(listMultipartUploadsPage,error){
	if s.ma2434Roster!=nil && ma2434Enabled.Load() && prefix=="" && delimiter=="" {
		return s.ma2434Roster.page(bucket,keyMarker,uploadIDMarker,maxUploads,true)
	}
	return s.ma2434UncachedMultipartUploads(bucket,prefix,delimiter,keyMarker,uploadIDMarker,maxUploads)
}

var ma2434Enabled atomic.Bool

'''+s[a:].replace('func (s *Store) ListMultipartUploads(', 'func (s *Store) ma2434UncachedMultipartUploads(',1)
# These three paths are the local ordered journal writer paths for sessions.
for name,needle in [
  ('createMultipartUpload','\treturn uploadID, nil'),
  ('abortMultipartUpload','\tdelete(s.uploads, uploadID)'),
  ('commitMultipartRoot','\tdelete(s.uploads, uploadID)'),
]:
    pos=s.index('func (s *Store) '+name+'(')
    end=s.index('\n}\n',pos)+3
    segment=s[pos:end]
    assert segment.count(needle)==1
    segment=segment.replace(needle,'\tif s.ma2434Roster != nil { s.ma2434Roster.bump(bucket) }\n'+needle)
    s=s[:pos]+segment+s[end:]
p.write_text(s)
