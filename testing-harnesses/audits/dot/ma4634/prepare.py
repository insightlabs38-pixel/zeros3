from pathlib import Path
import sys
src,dst=map(Path,sys.argv[1:])
s=src.read_text().replace('MA4608','MA4634').replace('ma4608','ma4634')
s=s.replace('func TestMA4634BoundBeforeReading','func TestMA4634BoundedPacked')
a=' var oracle [][]byte'
assert s.count(a)==1
s=s.replace(a,a+'''
 builder,e:=s.newPackBuilder(tierHot,nil,128);must(e);defer builder.Abort()
 packedRows:=0
''')
a='   must(os.WriteFile(filepath.Join(dir,"manifests",id+".json"),body,0600))'
assert s.count(a)==1
s=s.replace(a,'''   if i%3==0&&len(body)<=segInlineManifestMax{
    builder.addEncoded(sha256.Sum256(body),len(body),body,packCodecRaw)
    packedRows++
   }else{
    must(os.WriteFile(filepath.Join(dir,"manifests",id+".json"),body,0600))
   }''')
a=' native:=NewServer'
# MA4608 adds a tab before native.
if a not in s:a='\tnative:=NewServer'
assert s.count(a)==1
i=s.index(a)
s=s[:i]+'''
 staged,entries,e:=builder.Finish();must(e)
 if len(entries)!=packedRows{t.Fatal("missing packed manifest records",len(entries),packedRows)}
 if _,e:=s.publishPack(tierHot,staged,entries);e!=nil{t.Fatal(e)}
 for i,k:=range keys{
  want:=i+1
  if oracle[i]!=nil&&want%3==0&&len(oracle[i])<=segInlineManifestMax{
   sum,e:=decodeHexSHA256(k.SHA);must(e)
   if _,ok:=s.packLookup(sum);!ok{t.Fatal("missing native pack lookup",want)}
   if body,_,e:=ma4634BoundedIndexed(s,k.UUID,sum,len(oracle[i])-1,nil);e==nil||len(body)!=0{t.Fatal("over-budget indexed row",want,e,len(body))}
   if _,e=os.Stat(filepath.Join(dir,"manifests",k.UUID+".json"));!os.IsNotExist(e){t.Fatal("unexpected loose fallback",want,e)}
  }
 }
'''+s[i:]
s=s.replace('bounded bool,materialized','arm int,materialized',1)
a='''		if bounded {
			v,e=ma4634BoundedFile(s.store,k.UUID,sums[i],min(left,ma4572FrameMax))
		}else{'''
assert s.count(a)==1
s=s.replace(a,'''		if arm==1 {
			v,e=ma4634BoundedFile(s.store,k.UUID,sums[i],min(left,ma4572FrameMax))
		}else if arm==2 {
			v,proof,e=ma4634BoundedIndexed(s.store,k.UUID,sums[i],min(left,ma4572FrameMax),h)
		}else{''')
i=s.index('\tfor _,bounded:=');j=s.index('\nfunc ma4634BoundedFile',i)
x=s[i:j].replace('for _,bounded:=range []bool{false,true}','for arm:=0;arm<3;arm++').replace('bounded','arm')
x=x.replace('if fallback!=7||requests.Load()!=19{t.Fatal("fallback fixture differs",arm,fallback,requests.Load())}', '''if arm!=1&&(fallback!=7||requests.Load()!=19){t.Fatal("fallback fixture differs",arm,fallback,requests.Load())}
		if arm==1&&(fallback<=7||requests.Load()<=19){t.Fatal("packed point-only control did not fall back",fallback,requests.Load())}''')
x=x.replace('if arm {','if arm==2 {').replace('}else{\n\t\t\tseen=materialized.Load()','}else if arm==0{\n\t\t\tseen=materialized.Load()')
x=x.replace('arm=%t','arm=%d')
s=s[:i]+x+s[j:]
a='\tif _,ok:=s.packLookup(digest);ok{return nil,fmt.Errorf("lab uses point path for packed rows")}';assert s.count(a)==1
s=s.replace(a,'')
s=s+r'''
func ma4634BoundedIndexed(s *Store,id string,digest [32]byte,limit int,h *packHandles)([]byte,bool,error){
 if limit>0 && !s.chunkRetired(digest){
  snap:=s.packSnap()
  if loc,ok:=snap.lookup(digest);ok && int64(loc.logical)<=int64(limit) && int64(loc.stored)<=int64(limit){
   if body,e:=snap.readPackedT(digest,loc,h,s.packTrace);e==nil{
    return body,true,nil
   }
  }
 }
 body,e:=ma4634BoundedFile(s,id,digest,limit)
 return body,false,e
}
'''
dst.write_text(s)
