#!/usr/bin/env python3
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
mode=sys.argv[2]
assert mode in ('paired','selected')
marker='func (s *Store) ListMultipartUploads('
a=s.index(marker); b=s.index('\n// multipartETag',a)
baseline=s[a:b]
f=baseline
old='''	var out []*multipartUpload
	for _, up := range s.uploads {
		if up.bucket == bucket && strings.HasPrefix(up.key, prefix) {
			out = append(out, up)
		}
	}
	s.mu.Unlock()
	sort.Slice(out, func(i, j int) bool {
		if out[i].key != out[j].key {
			return out[i].key < out[j].key
		}
		return out[i].uploadID < out[j].uploadID
	})

	var page listMultipartUploadsPage
	if maxUploads <= 0 {
		return page, nil
	}
	if keyMarker == "" {
		uploadIDMarker = ""
	}'''
new='''	if maxUploads<=0 { s.mu.Unlock();return listMultipartUploadsPage{},nil }
	if keyMarker=="" {uploadIDMarker=""}
	var out []*multipartUpload
	for _,up:=range s.uploads {
		if up.bucket==bucket&&strings.HasPrefix(up.key,prefix) && (mode!=1&&mode!=5||afterMultipartMarker(up.key,up.uploadID,keyMarker,uploadIDMarker)) {
			out=append(out,up)
		}
	}
	s.mu.Unlock()
	if mode>=2 && mode!=5 && keyMarker!=""{
		n:=0
		for _,up:=range out{
			if afterMultipartMarker(up.key,up.uploadID,keyMarker,uploadIDMarker){out[n]=up;n++}
		}
		out=out[:n]
	}
	if mode>=4&&delimiter==""&&maxUploads<len(out)/4 {
		out=firstUploads164(out,maxUploads+1)
	}
	if mode>=3{slices.SortFunc(out,compareUpload164)}else{
		sort.Slice(out,func(i,j int)bool{return compareUpload164(out[i],out[j])<0})
	}
	var page listMultipartUploadsPage'''
assert f.count(old)==1
f=f.replace(old,new)
old='''		if !afterMultipartMarker(up.key, up.uploadID, keyMarker, uploadIDMarker) {
			continue
		}
'''
assert f.count(old)==1
f=f.replace(old,'')
helpers='''func compareUpload164(a,b *multipartUpload)int{
	if d:=cmp.Compare(a.key,b.key);d!=0{return d}
	return cmp.Compare(a.uploadID,b.uploadID)
}
// firstUploads164 retains the smallest n uploads in an in-place max heap.
// One additional entry preserves IsTruncated and the last emitted marker.
func firstUploads164(all []*multipartUpload,n int)[]*multipartUpload{
	h:=all[:n]
	sink:=func(i int){
		for{
			left:=2*i+1
			if left>=n {break}
			child:=left
			if right:=left+1;right<n&&compareUpload164(h[right],h[left])>0{child=right}
			if compareUpload164(h[i],h[child])>=0{break}
			h[i],h[child]=h[child],h[i]
			i=child
		}
	}
	for i:=n/2-1;i>=0;i--{sink(i)}
	for _,u:=range all[n:]{
		if compareUpload164(u,h[0])<0{h[0]=u;sink(0)}
	}
	return h
}

'''
if mode=='paired':
 prior=baseline.replace(marker,'func (s *Store) uploadsBase164(',1)
 f=f.replace(marker,'func (s *Store) uploadsTrial164(mode int, ',1)
 f='''var uploadsMode164 atomic.Int32
func (s *Store) ListMultipartUploads(bucket, prefix, delimiter, keyMarker, uploadIDMarker string, maxUploads int) (listMultipartUploadsPage, error) {
	mode:=int(uploadsMode164.Load())
	if mode==0{return s.uploadsBase164(bucket,prefix,delimiter,keyMarker,uploadIDMarker,maxUploads)}
	return s.uploadsTrial164(mode,bucket,prefix,delimiter,keyMarker,uploadIDMarker,maxUploads)
}
'''+prior+f
else:
 f=f.replace(' && (mode!=1&&mode!=5||afterMultipartMarker(up.key,up.uploadID,keyMarker,uploadIDMarker))', ' && afterMultipartMarker(up.key,up.uploadID,keyMarker,uploadIDMarker)')
 i=f.index('	if mode>=2 && mode!=5 && keyMarker!=""{')
 j=f.index('\n\tif mode>=4',i)
 f=f[:i]+f[j:]
 f=f.replace('if mode>=4&&delimiter==""','if delimiter==""')
 f=f.replace('if mode>=3{slices.SortFunc(out,compareUpload164)}else{\n\t\tsort.Slice(out,func(i,j int)bool{return compareUpload164(out[i],out[j])<0})\n\t}','slices.SortFunc(out,compareUpload164)')
 assert 'mode' not in f
sys.stdout.write(s[:a]+helpers+f+s[b:])
