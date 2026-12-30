def transform(s):
 a='func BuildAPFSCheckpointDirectory(ctx context.Context,r io.ReaderAt,size int64,expected [32]byte,maxSource,maxMeta int64,maxRing,maxCheckpoints,maxMappings,maxMapEntries int)(*APFSCheckpointDirectory,error){'
 b='''func BuildAPFSCheckpointDirectory(ctx context.Context,r io.ReaderAt,size int64,expected [32]byte,maxSource,maxMeta int64,maxRing,maxCheckpoints,maxMappings,maxMapEntries int)(*APFSCheckpointDirectory,error){return buildAPFSCheckpointDirectoryAt(ctx,r,size,expected,0,maxSource,maxMeta,maxRing,maxCheckpoints,maxMappings,maxMapEntries)}
// BuildAPFSCheckpointDirectoryAt selects an exact retained complete ring
// transaction, never a nearest older or newer transaction.
func BuildAPFSCheckpointDirectoryAt(ctx context.Context,r io.ReaderAt,size int64,expected [32]byte,xid uint64,maxSource,maxMeta int64,maxRing,maxCheckpoints,maxMappings,maxMapEntries int)(*APFSCheckpointDirectory,error){if xid==0{return nil,fmt.Errorf("APFS historical: explicit transaction required")};return buildAPFSCheckpointDirectoryAt(ctx,r,size,expected,xid,maxSource,maxMeta,maxRing,maxCheckpoints,maxMappings,maxMapEntries)}
func buildAPFSCheckpointDirectoryAt(ctx context.Context,r io.ReaderAt,size int64,expected [32]byte,target uint64,maxSource,maxMeta int64,maxRing,maxCheckpoints,maxMappings,maxMapEntries int)(*APFSCheckpointDirectory,error){'''
 assert s.count(a)==1;s=s.replace(a,b)
 a='if len(out.Candidates)==0||out.Chosen.XID!=first.XID||out.Chosen.Omap!=first.Omap||out.Chosen.VolumeOID==0||out.Chosen.VolumeOID!=first.VolumeOID{return fail("qualified latest checkpoint")};c:=out.Chosen;'
 b='''if len(out.Candidates)==0||out.Chosen.XID!=first.XID||out.Chosen.Omap!=first.Omap||out.Chosen.VolumeOID==0||out.Chosen.VolumeOID!=first.VolumeOID{return fail("qualified latest checkpoint")}
 if target!=0{found:=false;for _,candidate:=range out.Candidates{if candidate.XID==target{out.Chosen=candidate;found=true;break}};if !found||out.Chosen.VolumeOID==0{return fail("requested volume checkpoint absent")}}
 c:=out.Chosen;'''
 assert s.count(a)==1;s=s.replace(a,b)
 return s
