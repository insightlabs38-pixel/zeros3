#!/usr/bin/env python3
"""Port the exact audited DF48 overlay to the exact closed DF49 source."""
import argparse
import hashlib
import pathlib
import re
import subprocess
import tempfile

P = pathlib.Path
p = argparse.ArgumentParser(description=__doc__)
p.add_argument("df49_closed", type=P)
p.add_argument("df48_closed", type=P)
p.add_argument("df48_ma443", type=P)
p.add_argument("output", type=P)
p.add_argument("--gofmt", default="gofmt")
a = p.parse_args()
expect = {
    a.df49_closed: "125c8761766169172da147656111cc47c64c3e6259f72a2c33b3267d2d2d8f5f",
    a.df48_closed: "2c18b77d45148dcc95ff3a7a5575c85df0c8bb224b739b3a9a48f72df64cc87d",
    a.df48_ma443: "9533bb5467cae557dfe4ab7eb0808c2e18f9ddcf2dc865f964789cb4212b8d54",
}
for f, digest in expect.items():
    assert hashlib.sha256(f.read_bytes()).hexdigest() == digest, f
r = subprocess.run(
    ["git", "merge-file", "-p", "--diff3", "-L", "DF49_CLOSED",
     "-L", "DF48_CLOSED", "-L", "DF48_DOT_MA443",
     str(a.df49_closed), str(a.df48_closed), str(a.df48_ma443)],
    text=True, stdout=subprocess.PIPE, check=False,
)
assert r.returncode == 3
s = r.stdout
rx = re.compile(
    r"^<<<<<<< DF49_CLOSED\n(.*?)^\|\|\|\|\|\|\| DF48_CLOSED\n(.*?)"
    r"^=======\n(.*?)^>>>>>>> DF48_DOT_MA443\n", re.M | re.S,
)
h = list(rx.finditer(s))
assert len(h) == 3
assert "type packProofWindow" in h[0][3] and "packHandleSlots" in h[1][1]
assert "rr.refManifest(uuid)" in h[2][1]
scratch = h[0][3][h[0][3].index("type packProofWindow"):]
s = s[:h[2].start()] + h[2][1] + s[h[2].end():]
s = s[:h[1].start()] + h[1][1] + """    proof *packProofScratch
    looseProof []byte
    ordinary165 bool
    data165 *packDataScratch165
    expected103 int64
""" + s[h[1].end():]
comment = s.index("// packHandles keeps the last few pack files")
s = s[:comment] + scratch + s[comment:h[0].start()] + h[0][1] + s[h[0].end():]

def replace_once(before, after):
    global s
    assert s.count(before) == 1, before
    s = s.replace(before, after, 1)

replace_once(
    "proof.window != nil && h.f != nil && h.f == proof.window.file &&",
    "proof.window != nil && h.holds(st, loc.pack, proof.window.file) &&",
)
anchor = "func (h *packHandles) open(st *packState, pack int32) (*packFile, error) {"
replace_once(anchor, """// holds reports that a proof window was made through a file from this
// live pack snapshot which the worker has not evicted or closed.
func (h *packHandles) holds(st *packState, pack int32, f *packFile) bool {
    if h.st != st || f == nil { return false }
    for i := range h.n {
        if h.ents[i].pack == pack && h.ents[i].f == f { return true }
    }
    return false
}

""" + anchor)
replace_once("return r.ReferencedManifests[uuid]", "_, ok := r.ManifestSHA[uuid]\n\treturn ok")
replace_once("range scan.ReferencedManifests", "range scan.ManifestSHA")
replace_once(
    "func (r *reachabilityResult) referencesManifest341(uuid string) bool {\n"
    "\t_, ok := r.ManifestSHA[uuid]\n\treturn ok\n}",
    "func (r *reachabilityResult) referencesManifest341(uuid string) bool {\n"
    "\treturn r.refManifest(uuid)\n}",
)
replace_once(
    "\tif len(st.levels) == 1 && st.gone == nil && st.levels[0].disk == nil && st.levels[0].run == nil &&\n",
    "\t// A graph-backed set's tables hold transient roots only, not its full census.\n"
    "\tif live.g == nil && len(st.levels) == 1 && st.gone == nil && "
    "st.levels[0].disk == nil && st.levels[0].run == nil &&\n",
)
assert not any(t in s for t in ("<<<<<<<", "ReferencedManifests[", "h.f =="))
with tempfile.TemporaryDirectory() as d:
    temp = P(d) / "zeros3.go"
    temp.write_text(s)
    subprocess.run([a.gofmt, "-w", str(temp)], check=True)
    result = temp.read_bytes()
assert hashlib.sha256(result).hexdigest() == "a3412374df18b4fb4f17682af6703546f53808e20981d2ed822459df71530302"
with a.output.open("xb") as f:
    f.write(result)
