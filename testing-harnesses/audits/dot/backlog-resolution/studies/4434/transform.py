"""Refactor exact single-tile projection into shared rectangular tile-grid implementation."""
def transform(s):
 pairs=[
 ('// JPEG2000TileCodestream is a raw single-tile derivative','// JPEG2000TileCodestream is a raw rectangular tile-grid derivative'),
 ('func(v *JPEG2000PhysicalView) TileCodestream(ctx context.Context,tile int,maxOutput int64)', 'func(v *JPEG2000PhysicalView) TileGridCodestream(ctx context.Context,loX,loY,hiX,hiY int64,maxOutput int64)'),
 ('if tile<0||int64(tile)>=g.Grid[0]*g.Grid[1]||len(q.Parts)==0||len(q.Main)==0||q.Main[0].Marker!=0x51{return fail("tile or main header")}', 'if loX<0||loY<0||hiX<=loX||hiY<=loY||hiX>g.Grid[0]||hiY>g.Grid[1]||len(q.Parts)==0||len(q.Main)==0||q.Main[0].Marker!=0x51{return fail("tile grid or main header")}'),
 ('for _,p:=range q.Parts{if p.Tile!=tile{continue};', 'for _,p:=range q.Parts{tx,ty:=int64(p.Tile)%g.Grid[0],int64(p.Tile)/g.Grid[0];if tx<loX||tx>=hiX||ty<loY||ty>=hiY{continue};'),
 ('tx,ty:=int64(tile)%g.Grid[0],int64(tile)/g.Grid[0];cx,cy:=g.TileXOrigin+tx*g.TileWidth,g.TileYOrigin+ty*g.TileHeight\n x,y:=max(cx,g.XOrigin),max(cy,g.YOrigin);X,Y:=min(cx+g.TileWidth,g.XSize),min(cy+g.TileHeight,g.YSize)', 'cx,cy:=g.TileXOrigin+loX*g.TileWidth,g.TileYOrigin+loY*g.TileHeight\n x,y:=max(cx,g.XOrigin),max(cy,g.YOrigin);X,Y:=min(g.TileXOrigin+hiX*g.TileWidth,g.XSize),min(g.TileYOrigin+hiY*g.TileHeight,g.YSize)'),
 ('binary.BigEndian.PutUint16(b[4:6],0);out.SourcePartSHA', 'tx,ty:=int64(p.Tile)%g.Grid[0],int64(p.Tile)/g.Grid[0];newID:=(ty-loY)*(hiX-loX)+tx-loX;if newID<0||newID>65534{return fail("new tile index")};binary.BigEndian.PutUint16(b[4:6],uint16(newID));out.SourcePartSHA'),
 ('// TileCodestream builds a self-contained raw codestream for one independently\n// coded tile, with verified original main header and selected tile parts.', '// TileGridCodestream builds a self-contained raw codestream for a rectangular\n// independently coded tile grid, with verified original main header and selected tile parts.'),
 ]
 for a,b in pairs:
  assert s.count(a)==1,a;s=s.replace(a,b)
 return s
