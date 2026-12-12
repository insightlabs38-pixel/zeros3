from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
i=s.index('func (s *Store) ListMultipartUploads(');j=s.index('// multipartETag',i)
a=s[i:j]
b=a.index('    var out []*multipartUpload')
e=a.index('	var lastGroupPrefix',b)
a=a[:b]+'''    var out []*multipartUpload
    collectStart:=time.Now()
    bounded:=0
    if ma2412Mode==2 && delimiter=="" && maxUploads<=1000 && len(s.uploads)>2*(maxUploads+1){bounded=maxUploads+1}
    for _,up:=range s.uploads {
        if up.bucket==bucket && strings.HasPrefix(up.key,prefix) &&
            afterMultipartMarker(up.key,up.uploadID,keyMarker,uploadIDMarker){
            if bounded==0 {
                out=append(out,up)
            } else if len(out)<bounded {
                out=append(out,up)
                if len(out)==bounded { ma2412Heapify(out) }
            } else if ma2412Cmp(up,out[0])<0 {
                out[0]=up
                ma2412Sift(out,0)
            }
        }
    }
    collectElapsed:=time.Since(collectStart)
    s.mu.Unlock()
    ma2412Collect.Add(uint64(collectElapsed))
    if ma2412Mode==1 && delimiter=="" && maxUploads<=1000 && len(out)>2*(maxUploads+1){
        keep:=out[:maxUploads+1]
        ma2412Heapify(keep)
        for _,u:=range out[len(keep):]{if ma2412Cmp(u,keep[0])<0 {keep[0]=u;ma2412Sift(keep,0)}}
        out=keep
    }
    slices.SortFunc(out,ma2412Cmp)

'''+a[e:]
helpers='''var ma2412Mode int
var ma2412Collect atomic.Uint64

func ma2412Cmp(a,b *multipartUpload)int{
    if c:=cmp.Compare(a.key,b.key);c!=0{return c}
    return cmp.Compare(a.uploadID,b.uploadID)
}

func ma2412Heapify(h []*multipartUpload) {
    for i:=len(h)/2-1;i>=0;i--{ma2412Sift(h,i)}
}

func ma2412Sift(h []*multipartUpload, i int) {
    for {
       child:=2*i+1
       if child>=len(h){return}
       if child+1<len(h)&&ma2412Cmp(h[child],h[child+1])<0{child++}
       if ma2412Cmp(h[i],h[child])>=0{return}
       h[i],h[child]=h[child],h[i]
       i=child
    }
}

'''
p.write_text(s[:i]+helpers+a+s[j:])
