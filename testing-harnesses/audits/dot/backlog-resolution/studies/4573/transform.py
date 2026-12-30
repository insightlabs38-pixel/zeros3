def transform(s):
 a='ExtraBytes int;InlineOffset int64;Nodes []F2FSNodeReceipt;'
 b='ExtraBytes int;InlineOffset int64;ContentSHA [32]byte;Nodes []F2FSNodeReceipt;'
 assert s.count(a)==1;s=s.replace(a,b)
 a='c,e:=f2fsSelectedOpen(ctx,r,size,expected,maxSource,maxMeta,maxNodes);if e!=nil{return nil,e};a,out,node,main,blocks,seed:=c.reader,c.directory,c.node,c.main,c.blocks,c.seed;'
 b='''c,e:=f2fsSelectedOpen(ctx,r,size,expected,maxSource,maxMeta,maxNodes);if e!=nil{return nil,e};return f2fsSelectedReadInodes(ctx,c,inodes,maxLogical,maxInodes,maxPages)
}
func f2fsSelectedReadInodes(ctx context.Context,c *f2fsSelectedContext,inodes []uint32,maxLogical int64,maxInodes,maxPages int)(*F2FSSelectedDirectory,error){
 fail:=func(s string)(*F2FSSelectedDirectory,error){return nil,fmt.Errorf("F2FS selected: %s",s)}
 if c==nil||maxLogical<0||maxInodes<=0||maxPages<=0||len(inodes)==0||len(inodes)>maxInodes||len(c.directory.Inodes)!=0{return fail("inode selection budget")};a,out,node,main,blocks,seed:=c.reader,c.directory,c.node,c.main,c.blocks,c.seed;r,size:=a.r,a.size;'''
 assert s.count(a)==1;s=s.replace(a,b)
 a='v:=F2FSSelectedInode{Inode:ino,Mode:mode,Links:u(z[12:]),Size:int64(sz),ExtraBytes:extra,InlineOffset:-1,Nodes:[]F2FSNodeReceipt{nr}}'
 b=a+';content:=sha256.New()'
 assert s.count(a)==1;s=s.replace(a,b)
 a='v.Inline=true;v.InlineOffset=int64(nr.NodeBlock)*4096+int64(off);'
 b=a+'content.Write(z[off:off+int(sz)]);'
 assert s.count(a)==1;s=s.replace(a,b)
 a='v.Pages=append(v.Pages,F2FSPhysicalPage{lo,off,n,sha256.Sum256(data)});pages++};'
 b='v.Pages=append(v.Pages,F2FSPhysicalPage{lo,off,n,sha256.Sum256(data)});content.Write(data);pages++}else{var zero [4096]byte;content.Write(zero[:n])};'
 assert s.count(a)==1;s=s.replace(a,b)
 a='out.Inodes=append(out.Inodes,v)'
 b='copy(v.ContentSHA[:],content.Sum(nil));out.Inodes=append(out.Inodes,v)'
 assert s.count(a)==1;s=s.replace(a,b)
 a='Node F2FSNodeReceipt;LinkSHA [32]byte}'
 b='Node F2FSNodeReceipt;LinkSHA [32]byte;LinkTarget []byte}'
 assert s.count(a)==1;s=s.replace(a,b)
 a='c,e:=f2fsSelectedOpen(ctx,r,size,expected,maxSource,maxMeta,maxNodes);if e!=nil{return nil,e};if c.root==0'
 b='''c,e:=f2fsSelectedOpen(ctx,r,size,expected,maxSource,maxMeta,maxNodes);if e!=nil{return nil,e};return f2fsSelectedBuildTree(ctx,c,maxDirs,maxEntries,maxDepth)
}
func f2fsSelectedBuildTree(ctx context.Context,c *f2fsSelectedContext,maxDirs,maxEntries,maxDepth int)(*F2FSDirectoryTree,error){
 fail:=func(s string)(*F2FSDirectoryTree,error){return nil,fmt.Errorf("F2FS directory tree: %s",s)}
 if c==nil||maxDirs<=0||maxEntries<=0||maxDepth<0{return fail("directory budget")};if c.root==0'''
 assert s.count(a)==1;s=s.replace(a,b)
 a='row.LinkSHA=sha256.Sum256(k.raw[at:int64(at)+k.size])'
 b='row.LinkTarget=append([]byte(nil),k.raw[at:int64(at)+k.size]...);row.LinkSHA=sha256.Sum256(row.LinkTarget)'
 assert s.count(a)==1;s=s.replace(a,b)
 a='if e=walk(c.root,c.root,"/",0);e!=nil'
 b='if e:=walk(c.root,c.root,"/",0);e!=nil'
 assert s.count(a)==1;s=s.replace(a,b)
 return s
