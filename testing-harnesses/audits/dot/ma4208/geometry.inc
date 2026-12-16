// MA4208 experiment only. Do not enable for legacy plan-cache hits.
type ma4208Quote struct {
	w authPieceWriter
	n int64
	capped bool
	hdr []int32
	units []rgUnit
}
const ma4208Bytes = 128 << 20
const ma4208Units = 8192
func (q *ma4208Quote) Write(p []byte) (int,error) {
	q.n+=int64(len(p))
	if q.n>ma4208Bytes {
		q.capped=true
		q.w=authPieceWriter{}
	}
	if q.capped {return len(p),nil}
	if q.w.buf==nil {q.w.buf=make([]byte,0,xdPieceSize)}
	return q.w.Write(p)
}
func (q *ma4208Quote) layout(o *ncNumcoreObject, dir,size int64) {
	if q.capped || size!=q.n || int64(len(ncNumcore_zMagic))+o.GapPLen>dir || dir>=size {q.capped=true;return}
	n:=len(o.T)+1
	for i:=range o.T {
		n+=len(o.T[i].W)
		if n>ma4208Units {q.capped=true;return}
	}
	if n>ma4208Units {q.capped=true;return}
	bounds:=func(a,b int64)(int32,int32){
		if b<=a {return 0,0}
		return int32(a/xdPieceSize),int32((b-1)/xdPieceSize+1)
	}
	add:=func(a,b,p0,p1 int64) {
		if b<=a || p1<=p0 {return}
		x,y:=bounds(p0,p1)
		if k:=len(q.units)-1;k>=0 && q.units[k].tend==a && q.units[k].p0==x && q.units[k].p1==y {
			q.units[k].tend=b
			return
		}
		q.units=append(q.units,rgUnit{a,b,x,y})
	}
	magic:=int64(len(ncNumcore_zMagic))
	x,y:=bounds(dir,size)
	q.hdr=append(q.hdr,0)
	for k:=max(x,1);k<y;k++ {q.hdr=append(q.hdr,k)}
	q.units=make([]rgUnit,0,n)
	prev,pay:=int64(0),magic+o.GapPLen
	for i:=range o.T {
		t:=&o.T[i]
		add(prev,t.Off,magic,magic+o.GapPLen)
		for j,w:=range t.W {
			a,b:=t.winBytes(int64(j))
			if w.PLen<0 || w.PLen>dir-pay {q.capped=true;return}
			add(t.Off+a,t.Off+a+b,pay,pay+w.PLen)
			pay+=w.PLen
		}
		prev=t.Off+t.Len
	}
	add(prev,o.FileLen,magic,magic+o.GapPLen)
	if pay!=dir {q.capped=true}
}
