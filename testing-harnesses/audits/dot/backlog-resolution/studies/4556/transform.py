def transform(s):
 a='Sequence uint16;Name string;Namespace byte}'
 b='Sequence uint16;Name string;Namespace byte;Attributes uint32}'
 assert s.count(a)==1;s=s.replace(a,b)
 a='type NTFSRootDirectory struct{Physical *NTFSSelectedDirectory;RootRecordSHA [32]byte;'
 b='type NTFSRootDirectory struct{Physical *NTFSSelectedDirectory;DirInode uint64;DirSequence uint16;RootRecordSHA [32]byte;'
 assert s.count(a)==1;s=s.replace(a,b)
 a=s.index('func BuildNTFSRootDirectory');z=s.index('\n}',a)+2;t=s[a:z];i=t.index('if d.MFTSize/d.RecordBytes<=5')
 before=t[:i];body=t[i:]
 before+='''out,e:=ntfsDirectoryIndex(ctx,n,d,5,0,maxIndexBlock,maxAttrs,maxRuns,maxNodes,maxEntries,maxDepth);if e!=nil{return nil,e};d.MetadataBytes+=n.read;return out,nil
}
func ntfsDirectoryIndex(ctx context.Context,n *ntfsReadBounds,d *NTFSSelectedDirectory,inode uint64,expectedSeq uint16,maxIndexBlock int64,maxAttrs,maxRuns,maxNodes,maxEntries,maxDepth int)(*NTFSRootDirectory,error){
 fail:=func(s string)(*NTFSRootDirectory,error){return nil,fmt.Errorf("NTFS directory index: %s",s)};size:=d.SourceBytes;'''
 body=body.replace('if d.MFTSize/d.RecordBytes<=5','if d.RecordBytes<=0||d.MFTSize<d.RecordBytes||inode>uint64((d.MFTSize-d.RecordBytes)/d.RecordBytes)').replace('5*d.RecordBytes','int64(inode)*d.RecordBytes',1)
 body=body.replace('rootSeq:=binary.LittleEndian.Uint16(root[16:]);','rootSeq:=binary.LittleEndian.Uint16(root[16:]);if expectedSeq!=0&&rootSeq!=expectedSeq{return fail("directory sequence")};')
 body=body.replace('Physical:d,RootRecordSHA:','Physical:d,DirInode:inode,DirSequence:rootSeq,RootRecordSHA:')
 body=body.replace('if ino==5{','if ino==inode{').replace('uint64(5)|(uint64(rootSeq)<<48)','inode|(uint64(rootSeq)<<48)').replace('u(key)&((1<<48)-1)!=5','u(key)!=(inode|(uint64(rootSeq)<<48))').replace('name,key[65]}','name,key[65],binary.LittleEndian.Uint32(key[56:])}')
 body=body.replace('d.MetadataBytes+=n.read;return out,nil','return out,nil')
 return s[:a]+before+body+s[z:]
