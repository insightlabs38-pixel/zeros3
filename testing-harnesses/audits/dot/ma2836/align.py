#!/usr/bin/env python3
from pathlib import Path
import sys
a,b=sys.argv[1:]
s=Path(a).read_text()
i=s.index('type anchorIndex struct')
add='''func fixed44(p []byte, i int) row {
	r:=p[i*44:][:44]
	word:=le.Uint64(r[36:])
	return row{le.Uint64(r),uint64(le.Uint32(r[32:])),uint32(word)&0xffffff,uint32(word>>24)&0xffffff,byte(word>>48)}
}
func raw40(p []byte,i int) row {
	r:=p[i*40:][:40]
	n:=le.Uint32(r[36:])
	return row{le.Uint64(r),uint64(le.Uint32(r[32:])),n,n,0}
}
func aligned(p []byte,n int) (a,b []byte) {
	a,b=make([]byte,44*n),make([]byte,40*n)
	for i:=0;i<n;i++ {
		r:=stock(p,i)
		if r.off>=1<<32 || r.stored>=1<<24 || r.logical>=1<<24 || r.codec!=0 || r.stored!=r.logical {panic("raw-only aligned proof")}
		d:=p[52*i:][:32]
		x,y:=a[44*i:][:44],b[40*i:][:40]
		copy(x,d);copy(y,d)
		le.PutUint32(x[32:],uint32(r.off));le.PutUint32(y[32:],uint32(r.off))
		le.PutUint64(x[36:],uint64(r.stored)|uint64(r.logical)<<24|uint64(r.codec)<<48)
		le.PutUint32(y[36:],r.stored)
		if r!=fixed44(a,i) || r!=raw40(b,i)||!bytes.Equal(x[:32],d)||!bytes.Equal(y[:32],d){panic("aligned row mismatch")}
	}
	return
}
'''
s=s[:i]+add+'\n'+s[i:]
o='''type input struct {
	index, fixed []byte'''
n='''type input struct {
	index, fixed, fixed44, raw40 []byte'''
assert s.count(o)==1
s=s.replace(o,n,1)
o='return input{p, f, a, name}'
n='f44,r40:=aligned(p,n)\n\treturn input{p,f,f44,r40,a,name}'
assert s.count(o)==1
s=s.replace(o,n,1)
o='''		case "fixed":
			for _, i := range q {
				sum = mix(sum, fixed(x.fixed, i))
			}'''
n='''		case "fixed44":
			for _, i := range q { sum=mix(sum,fixed44(x.fixed44,i)) }
		case "raw40":
			for _, i := range q { sum=mix(sum,raw40(x.raw40,i)) }'''
assert s.count(o)==1
s=s.replace(o,n,1)
o='''			case "fixed":
				for i := 0; i < n; i++ {
					s = mix(s, fixed(x.fixed, i))
				}'''
n='''			case "fixed44":
				for i:=0;i<n;i++{ s=mix(s,fixed44(x.fixed44,i)) }
			case "raw40":
				for i:=0;i<n;i++{ s=mix(s,raw40(x.raw40,i)) }'''
assert s.count(o)==1
s=s.replace(o,n,1).replace('MA2835 rows=','MA2836 rows=')
Path(b).write_text(s)
