from pathlib import Path
s=Path('ma3518/ma3518_test.go').read_text()
i=s.index('func TestMA3518PointReadAndCommitLock(')
j=s.index('func TestMA3518SignedWideDeleteMix(',i)
s=s[:i]+s[j:]
s=s.replace('\n\t"errors"','').replace('MA3518','MA3522').replace('TestMA3522SignedWideDeleteMix','TestMA3522SignedNoIndexCrossover')
s=s.replace('[]int{4096, 65536}', '[]int{16384, 32768}')
s=s.replace('s.uploads[id] = &multipartUpload{uploadID: id, bucket: "foreign", key: "hold"}','s.uploads[id] = &multipartUpload{uploadID: id, bucket: fmt.Sprintf("foreign-shard-%03d",i%512), key: "hold"}')
s=s.replace('rounds, heads, deletes := 4, 64, 8','rounds, heads, deletes := 6, 64, 8')
s=s.replace('for r := 0; r < rounds; r++ {\n\t\t\t\tfor _, m := range []int{r % 2, 1 - r%2} {\n\t\t\t\t\tma3518Detach.Store(m != 0)','orders:=[6][3]int{{0,1,2},{1,0,2},{2,1,0},{0,2,1},{1,2,0},{2,0,1}}\n for r := 0; r < rounds; r++ {\n\t\t\t\tfor _, m := range orders[r] {\n\t\t\t\t\tma3518Detach.Store(m == 1)')
assert 'ma3518Detach.Store(m == 1)' in s and 'foreign-shard-%03d' in s
Path('ma3522/ma3522_test.go').write_text(s)
