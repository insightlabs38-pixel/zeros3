"""Test-only strategy toggle on exact extracted adaptive Mumbling code; never a production patch."""
import pathlib,sys
p=pathlib.Path(sys.argv[1]);s=p.read_text()
def rep(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a));s=s.replace(a,b,1)
rep('type mumblingBitmapView struct {','var offsetControl3855 int\n\ntype mumblingBitmapView struct {\n\trelativeBase3855 []uint32')
rep('sparse := groups > 0 && sparseBytes <= directBytes*3/4','''sparse := groups > 0 && sparseBytes <= directBytes*3/4
 if offsetControl3855==1 || offsetControl3855==2 { sparse=false }
 relative := width==4 && (offsetControl3855==2 || offsetControl3855==3)
 if relative { width=2 }''')
rep('if width == 2 {\n\t\tx.offsets16 = make([]uint16, slots)','''if relative {x.relativeBase3855=make([]uint32,(slots+63)/64)}
 if width == 2 {
		x.offsets16 = make([]uint16, slots)''')
rep('x.offsets16[i] = uint16(at)','''if len(x.relativeBase3855)!=0 {g:=i/64;if i%64==0{x.relativeBase3855[g]=uint32(at)};at-=int64(x.relativeBase3855[g]);if at<0||at>65535{panic("relative offset bound")}}
 x.offsets16[i] = uint16(at)''')
rep('return int64(x.offsets16[i])','''v:=int64(x.offsets16[i]);if len(x.relativeBase3855)!=0{v+=int64(x.relativeBase3855[i/64])};return v''')
p.write_text(s)
