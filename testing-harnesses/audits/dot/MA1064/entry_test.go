package main

type ma1064Entry struct {
 chunks [][]byte
 capacity int64
 opts ncNumcoreEncOpts
 bases,aux []ncNumcoreID
 lens []int64
}
func ma1064NewEntry(c *ma1064Capture,p ncNumcoreEncOpts,b []ncNumcoreBaseIn,a []ncNumcoreAuxIn)*ma1064Entry {
 x:=&ma1064Entry{opts:p,chunks:c.chunks}
 for _,v:=range c.chunks{x.capacity+=int64(cap(v))}
 for _,v:=range b{x.bases=append(x.bases,v.ID);x.lens=append(x.lens,v.Len)}
 for _,v:=range a{x.aux=append(x.aux,v.ID)}
 return x
}
func (x *ma1064Entry) matches(p ncNumcoreEncOpts,b []ncNumcoreBaseIn,a []ncNumcoreAuxIn)bool{
 if p!=x.opts||len(b)!=len(x.bases)||len(a)!=len(x.aux){return false}
 for i,v:=range b{if v.ID!=x.bases[i]||v.Len!=x.lens[i]{return false}}
 for i,v:=range a{if v.ID!=x.aux[i]{return false}}
 return true
}
