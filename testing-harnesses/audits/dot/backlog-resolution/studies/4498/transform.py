def transform(s):
 a='||len(layout)<3||layout[0]!=3||layout[1]!=2||layout[2]!=d[1]+1||len(dt)<8{return fail("layout profile")}'
 b='||len(layout)<3||len(dt)<8{return fail("layout profile")}'
 assert s.count(a)==1;s=s.replace(a,b)
 a='rank:=int(d[1]);if len(d)<8+8*rank||len(layout)<15+4*rank||u(layout[3:])>math.MaxInt64{return fail("dataspace")};'
 b='rank:=int(d[1]);addrAt:=3;switch layout[0]{case 1,2:if len(layout)<8||layout[1]!=d[1]+1||layout[2]!=2{return fail("historical chunk layout")};for _,x:=range layout[3:8]{if x!=0{return fail("historical layout reserved")}};addrAt=8;case 3:if layout[1]!=2||layout[2]!=d[1]+1{return fail("chunk layout")};default:return fail("unsupported layout version")};dimAt:=addrAt+8;if len(d)<8+8*rank||len(layout)<dimAt+4*(rank+1)||u(layout[addrAt:])>math.MaxInt64{return fail("dataspace")};'
 assert s.count(a)==1;s=s.replace(a,b)
 a='layout[11+4*i:]'
 assert s.count(a)==1;s=s.replace(a,'layout[dimAt+4*i:]')
 a='layout[11+4*rank:]'
 assert s.count(a)==1;s=s.replace(a,'layout[dimAt+4*rank:]')
 a='tree:=int64(u(layout[3:]));'
 assert s.count(a)==1;s=s.replace(a,'tree:=int64(u(layout[addrAt:]));')
 return s
