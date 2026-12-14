from pathlib import Path
import sys
src = Path(sys.argv[1]).read_text()
size = src.index("func (s *Store) carryLivePacksOnce(")
end = src.index("\nfunc repackStore(", size)
work = src[size:end]
for n in ("len(req), maintWorkers()", "len(need), gateWorkers"):
    old = "parallelForState(" + n + ", 32, func() *packHandles { return &packHandles{} },"
    mode = 1 if n.startswith("len(req)") else 2
    new = "parallelForState(" + n + ", 32, func() *packHandles { return &packHandles{scratch: dest == nil && ma2934Proof.Load() & " + str(mode) + " != 0} },"
    assert work.count(old) == 1, n
    work = work.replace(old,new,1)
old = "for i, c := range req {\n\t\t\tif !haveCopy[i]"
assert work.count(old) == 1
work = work.replace(old, "var outside int64\n\t\tfor i, c := range req {\n\t\t\tif haveCopy[i] { outside++ }\n\t\t\tif !haveCopy[i]", 1)
old = "\n\t\tif enc.order != nil"
assert work.count(old) == 1
work=work.replace(old,"\n\t\tma2934Have.Add(outside)"+old,1)
old = "\n\tif res.PacksKeptUnchanged > 0 {"
assert work.count(old) == 1
work=work.replace(old,"\n\tma2934Need.Add(int64(len(need)))"+old,1)
Path(sys.argv[2]).write_text(src[:size] + "var ma2934Proof atomic.Uint32\nvar ma2934Have, ma2934Need atomic.Int64\n\n" + work + src[end:])
