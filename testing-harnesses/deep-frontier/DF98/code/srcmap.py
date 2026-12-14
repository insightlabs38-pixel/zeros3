# srcmap.py BASE_REV: re-point zeros3.go's Source map entries at their section
# headers. Each entry's header text is taken from the BASE_REV file at the
# line BASE_REV's map gives; its line in the working file is the unique line
# with that text right after a "// ===" divider. Run from the repository root.
import re, subprocess, sys
base = subprocess.run(["git", "show", sys.argv[1] + ":zeros3.go"], capture_output=True, text=True, check=True).stdout.split("\n")
L = open("zeros3.go").read().split("\n")
pat = re.compile(r"^//(\s+)(\d+)(\s{4})(.*)$")
for i in range(80, 170):
    m = pat.match(base[i])  # the map block sits at the same lines in both files
    if not m or int(m.group(2)) == 1: continue
    text = base[int(m.group(2)) - 1]
    hits = [j + 1 for j in range(1, len(L)) if L[j] == text and L[j - 1].startswith("// ===")]
    if len(hits) != 1: sys.exit("header %r found %d times" % (text, len(hits)))
    new = hits[0]
    L[i] = "//%s%d%s%s" % (" " * (len(m.group(1)) + len(m.group(2)) - len(str(new))), new, m.group(3), m.group(4))
open("zeros3.go", "w").write("\n".join(L))
