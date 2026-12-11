from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1370/src/zeros3.go').read_text()
key='func (st *packState) readPackedRecordScratch(sum [32]byte, loc packLoc, h *packHandles, tr *packTrace, deferRawHash bool, scratch []byte) ([]byte, error) {'
assert s.count(key)==1
s=s.replace(key, key+'''
 return st.readPackedRecordBuffers(sum,loc,h,tr,deferRawHash,scratch,nil)
}

func (st *packState) readPackedRecordBuffers(sum [32]byte, loc packLoc, h *packHandles, tr *packTrace, deferRawHash bool, scratch,dst []byte) ([]byte,error) {
''')
key='decodePackPayloadD(loc.codec, buf[rh:], loc.logical, sum, nil, st.dictFor(loc.pack), maint)'
assert s.count(key)==2
s=s.replace(key,key.replace('sum, nil,','sum, dst,'))
key='func (s *Store) listManifestScratchUseful'
i=s.index(key)
s=s[:i]+'''var ma1374CompressedScratch atomic.Bool

func listManifestReadScratch(st *packState, loc packLoc) (int,bool) {
 if loc.tier != tierHot { return 0,false }
 n := int64(loc.stored)+packRecHdr(st.packs[loc.pack].v2)
 if loc.codec==packCodecRaw && n<=4096 {return 0,true}
 if ma1374CompressedScratch.Load() && (loc.codec==packCodecDeflate||loc.codec==packCodecPreset) && n<=2048 && loc.logical<=2048 {
   return 2048,true
 }
 return 0,false
}

'''+s[i:]
a='''		if ok && loc.tier == tierHot && loc.codec == packCodecRaw && int64(loc.stored)+packRecHdr(st.packs[loc.pack].v2) <= 4096 {
			hits++
		}'''
assert s.count(a)==1
s=s.replace(a,'''        if ok {
          if _,fits:=listManifestReadScratch(st,loc);fits { hits++ }
        }''')
a='''	if ok && loc.tier == tierHot && loc.codec == packCodecRaw && int64(loc.stored)+packRecHdr(st.packs[loc.pack].v2) <= int64(len(scratch)) && !s.chunkRetired(obj.manifestSHA256) {
		data, e := st.readPackedRecordScratch(obj.manifestSHA256, loc, h, s.packTrace, false, scratch)'''
assert s.count(a)==1
s=s.replace(a,'''    var split int
    if ok { split,ok=listManifestReadScratch(st,loc) }
    if ok && len(scratch)>=4096 && !s.chunkRetired(obj.manifestSHA256) {
        in:=scratch
        var out []byte
        if split>0 {in,out=scratch[:split:split],scratch[split:]}
        data,e:=st.readPackedRecordBuffers(obj.manifestSHA256,loc,h,s.packTrace,false,in,out)''')
(p/'src/zeros3.go').write_text(s)
t=(p.parent/'ma1372/src/ma1372_signed_list_linux_test.go').read_text().replace('MA1372','MA1374').replace('ParallelShortRaw','CompressedListScratch')
t=t.replace('metadata bool','metadata int').replace('{"tiny", 1024, false}, {"4k", 4096, false}, {"rich-metadata", 1024, true}', '{"tiny",1024,0},{"4k",4096,0},{"rich-metadata",1024,600},{"long-metadata",1024,2700}')
t=t.replace('if lane.metadata {','if lane.metadata>0 {').replace('[]byte("meta "), 120','[]byte("meta "), lane.metadata/5')
t=t.replace('defer ma1372KeepShortRaw.Store(false)','defer ma1374CompressedScratch.Store(false)').replace('				ma1372KeepShortRaw.Store(mode == 1)\n','')
a=t.index('				if mode == 1 && !lane.metadata')
b=t.index('				srv :=',a)
t=t[:a]+'''                ma1374CompressedScratch.Store(mode==1)
                page,e:=store.ListObjectsV2("b","","","",1000)
                mustOK(t,e)
                useful:=store.listManifestScratchUseful(page)
                t.Logf("MA1374-gate lane=%s mode=%d useful=%t",lane.name,mode,useful)
                if lane.name=="tiny"||lane.name=="rich-metadata" {
                  if useful!=(mode==1){t.Fatal("unexpected compressed gate",lane.name,mode,useful)}
                }
                if lane.name=="long-metadata"&&useful {t.Fatal("long metadata must bypass scratch")}
'''+t[b:]
t=t.replace('s := stores[mode]','ma1374CompressedScratch.Store(mode==1)\n                    s := stores[mode]')
(p/'src/ma1374_signed_list_linux_test.go').write_text(t)

p0=p/'src/ma1374_signed_list_linux_test.go'
t=p0.read_text().replace('"bytes"','"bytes"\n"encoding/base64"')
t=t.replace('{"long-metadata",1024,2700}','{"long-metadata",1024,2700},{"opaque-metadata",4096,600}')
a='fields = map[string]string{"note": string(bytes.Repeat([]byte("meta "), lane.metadata/5))}'
assert t.count(a)==1
t=t.replace(a,a+'\nif lane.name=="opaque-metadata"{fields["note"]=base64.StdEncoding.EncodeToString(b4Body(i,lane.metadata))}')
a='if lane.name=="tiny"||lane.name=="rich-metadata"'
assert t.count(a)==1
t=t.replace(a,'if lane.name=="rich-metadata"||lane.name=="opaque-metadata"')
a='var stores [2]*Store'
t=t.replace(a,'var firstPacks []string\n'+a)
a='for _, p := range store.packSnap().packs {\n\t\t\t\t\tpbytes += p.size\n\t\t\t\t}'
assert t.count(a)==1
t=t.replace(a,'''var packNames []string
                for _, p := range store.packSnap().packs {
                    pbytes += p.size
                    packNames=append(packNames,fileBase(p.path))
                }
                sort.Strings(packNames)
                if mode==0{firstPacks=packNames}else if !slices.Equal(firstPacks,packNames){t.Fatal("ordinary repack pack names differ",firstPacks,packNames)}
'''.replace('fileBase','filepath.Base'))
t=t.replace('"net/http/httptest"','"net/http/httptest"\n"path/filepath"\n"slices"\n"sort"')
p0.write_text(t)
