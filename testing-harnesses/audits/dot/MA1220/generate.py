from pathlib import Path
p=Path(__file__).resolve().parent/'src/zeros3.go'
s=p.read_text()
a='if ri := c.m[k]; ri != nil {\n\t\tif i := slices.Index(c.order, k);'
assert s.count(a)==1
s=s.replace(a,'''if ri := c.m[k]; ri != nil {
  if mode:=ma1220Mode.Load();mode!=0{
   n:=len(c.order)
   if n>0&&c.order[n-1]==k{c.Unlock();return ri}
   if mode==2&&n>1&&c.order[n-2]==k{
    c.order[n-2],c.order[n-1]=c.order[n-1],c.order[n-2]
    c.Unlock();return ri
   }
  }
		if i := slices.Index(c.order, k);''',1)
p.write_text(s)
