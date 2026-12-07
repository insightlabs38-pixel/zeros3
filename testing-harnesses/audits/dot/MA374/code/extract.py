#!/usr/bin/env python3
import pathlib
import sys
src = pathlib.Path(sys.argv[1]).read_text()
begin = src.index("func bundleManifestRefs(")
end = src.index("\n}\n", begin)+3
stock = src[begin:end]
assert stock.count("make(map[string]string, len(d.Entries))") == 1
variant = stock.replace("bundleManifestRefs(d snapshotDescriptorV1)", "bundleManifestRefsVariant(d snapshotDescriptorV1, mode int)")
variant = variant.replace("make(map[string]string, len(d.Entries))", "make(map[string]string, MA374Hint(d.Entries, mode))")

decode_start = src.index("func decodeHexSHA256(")
decode_end = src.index("\n}\n", decode_start) + 3
decode = src[decode_start:decode_end]

# Bound the growth mistake: never let an underestimated map rehash
# through several large capacities. Its next hint uses remaining
# occurrences as an upper bound for the final distinct count.
variant = variant.replace(
    "seen := make(map[string]string, MA374Hint(d.Entries, mode))",
    "hint := MA374Hint(d.Entries, mode)\n"
    "seen := make(map[string]string, hint)\n"
    "guard := mode == 3 && hint < len(d.Entries)",
).replace("for _, e := range d.Entries", "for i, e := range d.Entries").replace(
    "seen[e.ManifestUUID] = e.ManifestSHA256",
    "if guard && len(seen) >= hint {\n"
    "    grown := make(map[string]string, len(seen)+len(d.Entries)-i)\n"
    "    for id, digest := range seen { grown[id] = digest }\n"
    "    seen, guard = grown, false\n"
    "}\n"
    "seen[e.ManifestUUID] = e.ManifestSHA256",
)
print('package ma374\nimport ("encoding/hex";"fmt";"slices";"strings")\n'+decode+'\n'+stock+'\n'+variant)
