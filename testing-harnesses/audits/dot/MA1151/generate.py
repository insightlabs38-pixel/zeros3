from pathlib import Path
p=Path(__file__).resolve().parent;r=p.parent
source=(r/'ma1148/src/zeros3.go').read_text()
test=(r/'ma1148/src/ma1148_test.go').read_text().replace('TestMA1148','TestMA1151')
for before,after in [('ma866/data/wide_plain.sst','ma1149/inputs/flush-plain.sst'),('ma866/data/wide_snappy.sst','ma1149/inputs/flush-snappy.sst')]:
 assert test.count(before)==1,before
 test=test.replace(before,after,1)
test=test.replace('[]int64{3072, 3328, 3584, 3840, 4096}','[]int64{2560,2816,3072,3328,3584,3840,4096}',1)
(p/'src/zeros3.go').write_text(source)
(p/'src/ma1151_test.go').write_text(test)
