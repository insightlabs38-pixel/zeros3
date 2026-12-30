def transform(s):
 a='idx!=5&&shape[i]!=maxshape[i]||idx==5&&shape[i]>maxshape[i]'
 b='idx!=4&&idx!=5&&shape[i]!=maxshape[i]||(idx==4||idx==5)&&shape[i]>maxshape[i]'
 assert s.count(a)==1;s=s.replace(a,b)
 a=' case 5:\n  if l[2]!=0'
 b=' case 4:\n  if l[2]!=0||len(tail)!=13||len(params)!=4||u(tail[5:])>math.MaxInt64{return fail("extensible array index")};unlim:=-1;for i,x:=range maxshape{if x==math.MaxUint64{if unlim>=0{return fail("extensible unlimited dimensions")};unlim=i}};if unlim<0{return fail("extensible unlimited dimension")};a:=int64(u(tail[5:]));out.IndexAddress=a;count,pages,meta,e:=hdf5ModernEAChunks(ctx,&h,a,tail[:5],grid,unlim,logical,maxPages,maxChunks,add);if e!=nil{return nil,e};p.TreeNodes=count;out.InitializedPages=pages;out.IndexMetadataBytes=meta\n case 5:\n  if l[2]!=0'
 assert s.count(a)==1;s=s.replace(a,b);return s
