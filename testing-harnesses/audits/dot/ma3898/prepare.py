from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text().replace('MA3878','MA3898').replace('var ws [4]witness','var ws [6]witness').replace('var bodies [4]*authRepBody','var bodies [6]*authRepBody')
s=s.replace('"alternating-disjoint"}','"alternating-disjoint","alternating-three"}').replace('var fetched [3]int64','var fetched [4]int64').replace('[]int{3,4,5}','[]int{3,4,5,6}')
s=s.replace('if shape=="alternating-disjoint"{i=j%2*2}','if shape=="alternating-disjoint"{i=j%2*2}\n      if shape=="alternating-three"{i=j%3*2}')
s=s.replace('shared:=cap(ctx.ma3878Data)','shared:=cap(ctx.ma3878Data)+cap(ctx.ma3898Data)\n    if mode==6&&(per!=0||shared==0||shared>256<<10){t.Fatal("two-slot cap")}')
s=s.replace('if fetched[1]>=fetched[0]||fetched[2]>fetched[0]{','if fetched[1]>=fetched[0]||fetched[2]>fetched[0]||fetched[3]>fetched[0]{')
s=s.replace('t.Logf("MA3898 exact:','if shape=="alternating-disjoint" && fetched[3]>=fetched[2] {t.Fatal("two disjoint extents never reused")}\n   t.Logf("MA3898 exact:')
s+='''

func TestMA3898Bound(t *testing.T){
   c:=&authCtx{}
   a,b:=[32]byte{1},[32]byte{2}
   c.ma3898Remember(a,make([]byte,128<<10))
   c.ma3898Remember(b,make([]byte,128<<10))
   if cap(c.ma3878Data)+cap(c.ma3898Data)!=256<<10{t.Fatal("exact boundary")}
   c.ma3898Remember(a,make([]byte,(128<<10)+1))
   if c.ma3898Data!=nil || c.ma3878Last!=a {t.Fatal("old slot exceeds cap")}
   c.ma3898Remember([32]byte{3},make([]byte,(256<<10)+1))
   if c.ma3878Last!=a || cap(c.ma3878Data)>256<<10{t.Fatal("oversize slot replaced valid one")}
   t.Log("MA3898 exact: capacity kept at the boundary without copying")
}
'''
b.write_text(s)
