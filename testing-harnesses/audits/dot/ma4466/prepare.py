from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text().replace("TestMA4462ObserveRemoteFetchOverlap","TestMA4466CacheCapacityAndDuplicateReads")
start="for round := range 2 {"
assert s.count(start)==1
s=s.replace(start,"for _,budget:=range []int64{32<<20,64<<20}{\n "+start)
s=s.replace("remoteCacheBytes = 16 << 20","remoteCacheBytes = budget")
s=s.replace("MA4462 round=%d floor=%d delivered=", "MA4466 budget=%d round=%d floor=%d delivered=")
s=s.replace('repeat=%d parts=%d", round, remoteAheadBytes, x.GetBytes, x.Gets, server, unique, server-unique, parts)','repeat=%d parts=%d evictions=%d",budget, round, remoteAheadBytes, x.GetBytes, x.Gets, server, unique, server-unique, parts,x.Evictions)')
end=s.rfind("\n}");s=s[:end]+"\n }"+s[end:]
p.write_text(s)
