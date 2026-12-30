def transform(s):
 a='rank:=int(d[1]);n:=int(l[4]);if len(d)<4+8*rank||len(l)<6+(rank+1)*n{return fail("layout extent")};shape,'
 b='rank:=int(d[1]);n:=int(l[4]);if len(d)<4+8*rank||len(l)<6+(rank+1)*n{return fail("layout extent")};idx:=l[5+(rank+1)*n];shape,'
 assert s.count(a)==1;s=s.replace(a,b)
 a='if shape[i]==0||shape[i]!=maxshape[i]||chunk[i]==0||chunk[i]>uint64(maxChunkBytes)/raw'
 b='if shape[i]==0||idx!=5&&shape[i]!=maxshape[i]||idx==5&&shape[i]>maxshape[i]||chunk[i]==0||chunk[i]>uint64(maxChunkBytes)/raw'
 assert s.count(a)==1;s=s.replace(a,b)
 a='idx:=l[5+(rank+1)*n];tail:=l[6+(rank+1)*n:]'
 b='tail:=l[6+(rank+1)*n:]'
 assert s.count(a)==1;s=s.replace(a,b)
 a=' default:return fail("unsupported modern index")'
 b=' case 5:\n  if l[2]!=0||len(tail)!=14||len(params)!=4||u(tail[6:])>math.MaxInt64{return fail("v2 B-tree index")};unlimited:=0;for _,x:=range maxshape{if x==math.MaxUint64{unlimited++}};if unlimited<2{return fail("dynamic shape profile")};a:=int64(u(tail[6:]));out.IndexAddress=a;count,meta,e:=hdf5ModernBTreeChunks(ctx,&h,a,binary.LittleEndian.Uint32(tail),tail[4],tail[5],grid,logical,maxPages,maxChunks,add);if e!=nil{return nil,e};p.TreeNodes=count;out.IndexMetadataBytes=meta\n default:return fail("unsupported modern index")'
 assert s.count(a)==1;s=s.replace(a,b);return s
