from pathlib import Path
import sys

a,b=map(Path,sys.argv[1:])
s=a.read_text().replace("4110","4140").replace("MA4140_DIR","MA4110_DIR")
def put(old,new):
    global s
    assert s.count(old)==1,old
    s=s.replace(old,new)
put("rounds := 5","rounds := 5")
put("""for a := range 4 {
					m := (round + a) % 4""",
    """for a := range 5 {
					m := []int{0,1,2,4,7}[(round + a) % 5]""")
put("for m := 0; m < 4; m++ {","for _,m := range []int{0,1,2,4,7} {")
put("kinds := map[repKind]int{}","kinds := map[repKind]int{}\n haveZstd:=false")
put("kinds[wanted]++","kinds[wanted]++\n if f.File==\"rocksdb-zstd.sst\"{haveZstd=true}")
put("if kinds[repKindParquet] < 2 || kinds[repKindSST] < 2 {",
    "if kinds[repKindParquet] < 2 || kinds[repKindSST] < 2 || !haveZstd {")
b.write_text(s)
