import pathlib,sys
src=pathlib.Path(sys.argv[1]).read_text()
a=src.index("func findCDCBoundary(");b=src.index("\n}\n",a)+3
find=src[a:b]
pieces=["package main\n"]
for width in (8,16):
 name=f"scanWidth{width}277"
 p=[f"func {name}(d []byte,i,end int,initial,mask uint64)(int,uint64){{ h:=initial;for ; i+{width}<=end;i+={width}{{ w:=d[i:i+{width}:i+{width}]"]
 for i in range(width):p.append(f"a{i}:=gearTable[w[{i}]]")
 for i in range(width//2):p.append(f"p{i}:=(a{2*i}<<1)+a{2*i+1}")
 for i in range(width):
  if i%2: 
   terms=[f"(h<<{i+1})"]
   for j in range(i//2+1):
    d=i-1-2*j
    terms.append(f"(p{j}<<{d})" if d>0 else f"p{j}")
   expr="+".join(terms)
  else:
   expr=f"(h<<1)+a{i}" if i==0 else f"(r{i-1}<<1)+a{i}"
  p.append(f"r{i}:={expr}")
 for i in range(width):p.append(f"if r{i}&mask==0 {{return i+{i},r{i}}}")
 p.append(f"h=r{width-1}}};return cdcScan(d,i,end,h,mask)}}")
 pieces.append("\n".join(p))
 pieces.append(find.replace("func findCDCBoundary(",f"func boundary{width}277(",1).replace("cdcScan(",name+"("))
pathlib.Path(sys.argv[2]).write_text("\n".join(pieces))
