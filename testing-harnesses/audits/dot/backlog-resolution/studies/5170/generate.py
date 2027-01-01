from pathlib import Path
import hashlib,sys
p=Path(sys.argv[1]);b=p.read_bytes();assert hashlib.sha256(b).hexdigest()=='20add8570ec6093a9de3a1b6ae4eea3703d2c37fccb1876ba57316111689270a'
s=b.decode().replace('5155','5170').replace('TestActualArchiveVersionClosure5170','TestActualAuthorityArchiveVersionClosure5170')
s=s.replace('"fmt"','"fmt"\n"io"')
s=s.replace('loose        map[[32]byte]int64','loose        map[[32]byte]int64\n authMeta map[[32]byte][]byte')
s=s.replace('v2 := append(bytes.Clone(v1[:len(v1)*3/4]), corpus[1][:len(v1)-len(v1)*3/4]...)','v2 := bytes.Clone(v1)\n for i:=4096;i+32<len(v2);i+=32768{j:=(i*17)%(len(corpus[1])-32);copy(v2[i:i+32],corpus[1][j:j+32])}\n if bytes.Equal(v1,v2){t.Fatal("mutation vacuous")}')
needle='// Seal and compact actual owned native content'
a=s.index(needle)
s=s[:a]+'''report,e:=s.AuthorityMigrate(AuthPolicy{Bucket:"archive-lease-fixture",Order:"oldest",Tier:"archive",Strategy:"mixed",AllowRep:true,AllowDelta:true,MinObject:4096,MinSaving:.001,Workers:1,Apply:true})
 must(e);t.Logf("native migration objects=%d admitted=%d pinned=%d keptCDC=%d added=%d",report.Objects,report.Admitted,report.Pinned,report.KeptCDC,report.AddedBytes)
 if report.Admitted==0{t.Fatal("actual native authority admission absent; no authoritative closure claim")}
 '''+s[a:]
s=s.replace('native := s.packSnap()','native := s.packSnap()\n authVersions:=0;maxClosure:=0;fallBefore:=s.auth.fallbacks.Load()')
s=s.replace('auth, e := s.authLoad(d)\n\t\tmust(e)','auth, e := s.authLoad(d)\n\t\tmust(e)\n v.authMeta=map[[32]byte][]byte{}')
s=s.replace('if auth != nil {\n\t\t\trefs = nil','if auth != nil {\n authVersions++\n direct,e:=s.authOpenServedFor(sm.man,sm.sha,byteRange{start:0,end:int64(len(v.body))-1},false);must(e);if direct==nil{t.Fatal("actual authority reader absent")}\n var directBytes []byte;for {b,e:=direct.next();directBytes=append(directBytes,b...);if e==io.EOF{break};must(e)};direct.close();if !bytes.Equal(directBytes,v.body){t.Fatal("direct authoritative bytes differ")}\n\t\t\trefs = nil')
s=s.replace('for _, rec := range closed {','maxClosure=max(maxClosure,len(closed));t.Logf("authority version=%d form=%d depth=%d closure_records=%d bases=%d",i,auth.Form,auth.Depth,len(closed),len(auth.Bases))\n for _, rec := range closed {\n b,e:=rec.marshal();must(e);v.authMeta[rec.SHA]=b')
s=s.replace('if versions[0].version ==','if authVersions==0||s.auth.fallbacks.Load()!=fallBefore{t.Fatal("authority coverage or fallback",authVersions,s.auth.fallbacks.Load()-fallBefore)}\n t.Logf("authoritative version count=%d max strict closure records=%d fallback_delta=0",authVersions,maxClosure)\n if versions[0].version ==')
s=s.replace('must(os.Mkdir(fine, 0700))','must(os.Mkdir(fine, 0700))\n meta:=filepath.Join(cache,"auth-records");must(os.Mkdir(meta,0700));metaRef:=map[[32]byte]int{};var cumulativeMeta int64')
s=s.replace('ready[i] = true\n\t\treturn w, c','var metadata int64;for h,b:=range v.authMeta{if metaRef[h]==0{must(os.WriteFile(chunkPath(meta,h),b,0600));got,e:=os.ReadFile(chunkPath(meta,h));must(e);if !bytes.Equal(got,b){t.Fatal("metadata readback")};metadata+=int64(len(b))};metaRef[h]++};cumulativeMeta+=metadata;t.Logf("restore_version=%d new_authority_metadata=%d metadata_records=%d",i,metadata,len(v.authMeta))\n ready[i] = true\n\t\treturn w, c')
s=s.replace('delete(ready, i)','delete(ready, i)\n for h:=range v.authMeta{metaRef[h]--;if metaRef[h]==0{must(os.Remove(chunkPath(meta,h)));delete(metaRef,h)}}')
s=s.replace('v := versions[i]\n\t\tfor p := range v.packs','v := versions[i]\n for h,b:=range v.authMeta{got,e:=os.ReadFile(chunkPath(meta,h));must(e);if metaRef[h]<=0||!bytes.Equal(got,b){t.Fatal("leased authority metadata mismatch")}}\n\t\tfor p := range v.packs')
s=s.replace('len(chunkRefCount) != 0 || len(ready) != 0','len(chunkRefCount) != 0 || len(metaRef)!=0 || len(ready) != 0')
s=s.replace('[]string{whole, fine}','[]string{whole, fine, meta}')
s=s.replace('t.Logf("verified actual versions=%d total_unique_whole_pack_copy=%d total_unique_raw_chunk_copy=%d aliases independent, no native head change", len(versions), wholeBytes, chunkBytes)','t.Logf("verified actual versions=%d total_unique_whole_pack_copy=%d total_unique_raw_chunk_copy=%d total_unique_authority_metadata=%d authoritative_versions=%d max_authority_records=%d aliases independent, no native head change",len(versions),wholeBytes,chunkBytes,cumulativeMeta,authVersions,maxClosure)')
Path(sys.argv[2]).write_text(s)
