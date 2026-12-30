def transform(s):
 old='Index []XFSDirIndexEntry;BestFree [][2]uint16;LeafBests []uint16}'
 new='Index []XFSDirIndexEntry;BestFree [][2]uint16;LeafBests []uint16;Pointers []XFSDirNodePointer;Forward,Back uint32}'
 assert s.count(old)==1;s=s.replace(old,new)
 old='type location struct{lo,off int64};var locs []location;var prior uint64;leafLogical:=uint64(1<<35)/uint64(bs)'
 new='var locs []xfsDirLocation;var prior uint64;leafLogical:=uint64(1<<35)/uint64(bs);freeLogical:=2*leafLogical'
 assert s.count(old)==1;s=s.replace(old,new).replace('lo>leafLogical||count>leafLogical+1-lo','lo>freeLogical||count>freeLogical+1-lo').replace('locs=append(locs,location{','locs=append(locs,xfsDirLocation{')
 old='blocks:=len(locs);single:=blocks==1;if single&&locs[0].lo!=0||!single&&(locs[blocks-1].lo!=int64(1)<<35||int64(blocks-1)*bs!=v.Size){return fail("single block or leaf profile")};if single&&v.Size!=bs{return fail("block size")}'
 new='''blocks:=len(locs);single:=blocks==1;dataBlocks:=v.Size/bs;if dataBlocks<=0||dataBlocks>int64(blocks){return fail("data block coverage")};node:=!single&&int64(blocks)>dataBlocks+2;if single{if locs[0].lo!=0||v.Size!=bs{return fail("single block size")}}else if node{if locs[dataBlocks].lo!=int64(1)<<35||locs[blocks-1].lo!=int64(1)<<36{return fail("node directory profile")}}else if int64(blocks)!=dataBlocks+1||locs[blocks-1].lo!=int64(1)<<35{return fail("single leaf profile")}'''
 assert s.count(old)==1;s=s.replace(old,new)
 old='for i,p:=range locs{if e:=ctx.Err();e!=nil{return e};z,e:=a.at(p.off,bs)'
 new='for i,p:=range locs{if e:=ctx.Err();e!=nil{return e};if node&&int64(i)>=dataBlocks{break};z,e:=a.at(p.off,bs)'
 assert s.count(old)==1;s=s.replace(old,new)
 old='if !dot||!dotdot{return fail("dot entries")};seen:=map[uint32]bool{}'
 new='if node{ix,blocks,e:=xfsReadNodeDirectoryIndex(ctx,a,v,locs[dataBlocks:],bs,uuid,bests,maxRows);if e!=nil{return e};index=ix;v.DirectoryBlocks=append(v.DirectoryBlocks,blocks...)};if !dot||!dotdot{return fail("dot entries")};seen:=map[uint32]bool{}'
 assert s.count(old)==1;s=s.replace(old,new)
 return s
