from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent
s=(q/'ma1341/src/ma1341_rank_linux_test.go').read_text().replace('MA1341','MA1344').replace('StoreRawSampling','StoreOnePass').replace('ma1336StreamSaving','ma1343StreamSaving')
a='{"tiny-source", 4096, 1024}, {"mixed-4k", 3072, 4096}'
assert s.count(a)==1
s=s.replace(a,a+', {"pack-v1-source", 2048, 2048}')
a='t.Run(lane.name, func(t *testing.T) {'
s=s.replace(a,a+'\n if lane.name=="pack-v1-source"{t.Setenv("ZEROS3_PACK_FORMAT","1")}')
a='if len(candidates) == 0'
s=s.replace(a,'if lane.name=="pack-v1-source"{for _,u:=range candidates{if u.v2{t.Fatal("wanted actual V1 records")}}}\n '+a)
s=s.replace('var decision [2]','var decision [3]').replace('var reads [2]','var reads [3]').replace('for slot := range 2 {','for slot := range 3 {').replace('(pair + slot) % 2','(pair + slot) % 3')
a='decision[mode] = append'
s=s.replace(a,'if mode==2{f,_,e=r.ma1343OnePassSaving(u,rawPassSampleBytes-r.read)}\n '+a)
a='if reads[0] != reads[1] || !slices.Equal(decision[0], decision[1]) {'
s=s.replace(a,'if reads[0]!=reads[1]||reads[0]!=reads[2]||!slices.Equal(decision[0],decision[1])||!slices.Equal(decision[0],decision[2]){')
(p/'src/ma1344_rank_linux_test.go').write_text(s)
