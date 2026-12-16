from pathlib import Path
import re
import sys

origin, changed, stock_tests = map(Path, sys.argv[1:])
source = origin.read_text()
names = {"xdEncodeFramed": "ma4124StockEncodeFramed", "xdFramePayload": "ma4124StockFramePayload"}
pattern = r"\b(" + "|".join(names) + r")\b"
def function(n):
    return re.search(r"(?ms)^func " + n + r"\(.*?^}\n", source)[0]
stock_tests.write_text("package main\n\nimport (\"encoding/binary\";\"slices\")\n\n" + "\n".join(
    re.sub(pattern, lambda m: names[m[0]], function(name)) for name in names))
before = function("xdFramePayload")
a = before.index("\t\tif ops := xdDemote(")
b = before.index("\n\t}", a)
part = before[a:b]
start = "\t\tif ops := xdDemote(f.ops, tgt, f.tpos); demote && ops != nil {"
assert part.startswith(start)
after = before[:a] + "\t\tif demote {\n" + "\n".join(
    "\t"+line for line in part.replace(start, "\t\tif ops := xdDemote(f.ops, tgt, f.tpos); ops != nil {", 1).splitlines()
) + "\n\t\t}" + before[b:]
assert source.count(before)==1
changed.write_text(source.replace(before, after))
