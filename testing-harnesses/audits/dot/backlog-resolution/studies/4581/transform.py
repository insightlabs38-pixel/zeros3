def transform(s):
 a=s.index('func BuildNTFSSelectedDirectory');z=s.index('// ReadNTFSSelectedRange',a);t=s[a:z]
 old='n:=&ntfsReadBounds{ctx:ctx,r:r,size:size,budget:maxMeta-d.MetadataBytes};recordBytes,cluster:=d.RecordBytes,d.ClusterBytes;u:=binary.LittleEndian.Uint64'
 new='''return ntfsSelectedBuildStreams(ctx,r,d,selectors,maxMeta,maxLogical,pageBytes,maxRecords,maxAttrs,maxRuns,maxPages)
}
func ntfsSelectedBuildStreams(ctx context.Context,r io.ReaderAt,d *NTFSSelectedDirectory,selectors []NTFSStreamSelector,maxMeta,maxLogical,pageBytes int64,maxRecords,maxAttrs,maxRuns,maxPages int)(*NTFSSelectedDirectory,error){
 fail:=func(s string)(*NTFSSelectedDirectory,error){return nil,fmt.Errorf("NTFS selected: %s",s)};if d==nil||d.MetadataBytes>maxMeta||len(d.Streams)!=0||maxLogical<0||pageBytes<=0||pageBytes>int64(math.MaxInt)||maxRecords<=0||maxAttrs<=0||maxRuns<=0||maxPages<=0||len(selectors)>maxRecords{return fail("stream budget")};size:=d.SourceBytes;n:=&ntfsReadBounds{ctx:ctx,r:r,size:size,budget:maxMeta-d.MetadataBytes};recordBytes,cluster:=d.RecordBytes,d.ClusterBytes;u:=binary.LittleEndian.Uint64'''
 assert t.count(old)==1;t=t.replace(old,new)
 s=s[:a]+t+s[z:]
 old='type NTFSDirectoryTree struct{Physical *NTFSSelectedDirectory;Directories []*NTFSRootDirectory;Entries []NTFSTreeEntry}'
 assert s.count(old)==1;s=s.replace(old,old[:-1]+';StreamSelectors []NTFSStreamSelector}')
 a=s.index('func BuildNTFSDirectoryTree');t=s[a:]
 old='n:=&ntfsReadBounds{ctx:ctx,r:r,size:size,budget:maxMeta-d.MetadataBytes};out:=&NTFSDirectoryTree{Physical:d}'
 new='''return ntfsBuildDirectoryTree(ctx,r,d,maxMeta,maxIndexBlock,maxAttrs,maxRuns,maxDirs,maxNodes,maxEntries,maxDepth,maxIndexDepth,0)
}
func ntfsBuildDirectoryTree(ctx context.Context,r io.ReaderAt,d *NTFSSelectedDirectory,maxMeta,maxIndexBlock int64,maxAttrs,maxRuns,maxDirs,maxNodes,maxEntries,maxDepth,maxIndexDepth,maxStreams int)(*NTFSDirectoryTree,error){
 fail:=func(s string)(*NTFSDirectoryTree,error){return nil,fmt.Errorf("NTFS directory tree: %s",s)};if d==nil||d.MetadataBytes>maxMeta||maxDirs<=0||maxNodes<=0||maxEntries<=0||maxDepth<0||maxIndexDepth<0||maxIndexBlock<512{return fail("tree budget")};size:=d.SourceBytes;n:=&ntfsReadBounds{ctx:ctx,r:r,size:size,budget:maxMeta-d.MetadataBytes};out:=&NTFSDirectoryTree{Physical:d}'''
 assert t.count(old)==1;t=t.replace(old,new)
 old='links[k]++;out.Entries=append'
 new='''if maxStreams>0&&!dir&&!opaque&&links[k]==0{names:=map[string]bool{};for _,a:=range c.attrs{if a.typ!=0x80{continue};if names[a.name]||len(out.StreamSelectors)>=maxStreams{return fmt.Errorf("NTFS tree catalog: duplicate stream or budget")};names[a.name]=true;out.StreamSelectors=append(out.StreamSelectors,NTFSStreamSelector{v.Inode,inode,v.Name,a.name})};if !names[""]{return fmt.Errorf("NTFS tree catalog: absent default stream")}};links[k]++;out.Entries=append'''
 assert t.count(old)==1;t=t.replace(old,new)
 return s[:a]+t.replace('if e=walk(5,0,','if e:=walk(5,0,')
