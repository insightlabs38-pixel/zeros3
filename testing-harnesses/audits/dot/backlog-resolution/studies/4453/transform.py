def transform(s):
 pairs=[
 ('(p.BitsPerPixel!=8&&p.BitsPerPixel!=16&&p.BitsPerPixel!=32)','(p.BitsPerPixel!=8&&p.BitsPerPixel!=16&&p.BitsPerPixel!=32&&p.BitsPerPixel!=64)'),
 ('width:=p.BitsPerPixel;if width==32{width=8}','width:=p.BitsPerPixel;if width==32||width==64{width=8}'),
 ('if p.BitsPerPixel==32{plane:=int64(len(raw))/4;return uint32(raw[(i%plane)*4+i/plane])}','if p.BitsPerPixel==32||p.BitsPerPixel==64{word:=int64(p.BitsPerPixel/8);plane:=int64(len(raw))/word;return uint32(raw[(i%plane)*word+i/plane])}'),
 ('if p.BitsPerPixel==32{plane:=int64(len(raw))/4;raw[(i%plane)*4+i/plane]=byte(x);return}','if p.BitsPerPixel==32||p.BitsPerPixel==64{word:=int64(p.BitsPerPixel/8);plane:=int64(len(raw))/word;raw[(i%plane)*word+i/plane]=byte(x);return}'),
 ('// with 8/16-bit samples or 32-bit byte-plane transformation.','// with 8/16-bit samples or 32/64-bit byte-plane transformation.')]
 for a,b in pairs:
  assert s.count(a)==1,(a,s.count(a));s=s.replace(a,b)
 return s
