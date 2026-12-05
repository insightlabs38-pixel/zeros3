from pathlib import Path
import sys,re
s=Path(sys.argv[1]).read_text()
def one(a,b):
 global s
 assert s.count(a)==1,(a[:78],s.count(a))
 s=s.replace(a,b)
# Independent disposable cache namespace for F v2. No authority format
# change; ordinary cached analysis misses recompute as usual.
one("fk = g.pc.key('F', rgSizeKey(nd.sha, nd.size))","fk = g.pc.key(rgFixedFeatureKind, rgSizeKey(nd.sha, nd.size))")
assert s.count("g.pc.put('F', fk, fe.encode())")==2
s=s.replace("g.pc.put('F', fk, fe.encode())","g.pc.put(rgFixedFeatureKind, fk, fe.encodeFeatureWire(true))")
one("b := g.pc.get('F', k)","b := g.pc.get(rgFixedFeatureKind, k)")
one("fe, ok := decodeRGFeatEntry(b)","fe, ok := decodeRGFeatWire(b, true)")
one("func (e *rgFeatEntry) encode() []byte {\n\tvar w rgPW","""// The feature cache stores high-entropy identities, so fixed-width words
// avoid the continuation bits of unsigned varints. Keep this schema in a
// different disposable entry namespace, not an authority format.
const rgFixedFeatureKind = 'Q'

func (w *rgPW) featureHash(x uint64, fixed bool) {
	if fixed {
		w.b = binary.LittleEndian.AppendUint64(w.b, x)
	} else {
		w.u(x)
	}
}

func (r *rgPR) featureHash(fixed bool) uint64 {
	if !fixed {
		return r.u()
	}
	if len(r.b) < 8 {
		r.bad, r.b = true, nil
		return 0
	}
	x := binary.LittleEndian.Uint64(r.b[:8])
	r.b = r.b[8:]
	return x
}

func (e *rgFeatEntry) encode() []byte { return e.encodeFeatureWire(false) }

func (e *rgFeatEntry) encodeFeatureWire(fixed bool) []byte {
	var w rgPW
	if fixed {
		w.b = append(w.b, 1) // fixed-feature subversion
	}""")
start=s.index("func (e *rgFeatEntry) encodeFeatureWire(")
end=s.index("func decodeRGFeatEntry(",start)
t=s[start:end]
assert t.count("w.u(x)")==2 and t.count("w.u(f.h)")==1
s=s[:start]+t.replace("w.u(x)","w.featureHash(x, fixed)").replace("w.u(f.h)","w.featureHash(f.h, fixed)")+s[end:]
one("""func decodeRGFeatEntry(b []byte) (*rgFeatEntry, bool) {
	r := rgPR{b: b}""","""func decodeRGFeatEntry(b []byte) (*rgFeatEntry, bool) { return decodeRGFeatWire(b, false) }

func decodeRGFeatWire(b []byte, fixed bool) (*rgFeatEntry, bool) {
	hashBytes := 1
	if fixed {
		if len(b) == 0 || b[0] != 1 {
			return nil, false
		}
		b = b[1:]
		hashBytes = 8
	}
	r := rgPR{b: b}""")
start=s.index("func decodeRGFeatWire(")
end=s.index("func rgSizeKey(",start)
t=s[start:end]
for a,b in (
 ("e.sk = make([]uint64, r.n(1))","e.sk = make([]uint64, r.n(hashBytes))"),
 ("e.sk[k] = r.u()","e.sk[k] = r.featureHash(fixed)"),
 ("e.feats = make([]rsFeat, r.n(3))","e.feats = make([]rsFeat, r.n(hashBytes+2))"),
 ("h := r.u()","h := r.featureHash(fixed)"),
 ("if n := r.n(1); n > 0 || e.hasSp", "if n := r.n(hashBytes); n > 0 || e.hasSp"),
 ("e.sparse[k] = r.u()","e.sparse[k] = r.featureHash(fixed)"),
):
 assert t.count(a)==1
 t=t.replace(a,b)
s=s[:start]+t+s[end:]
# No use of Q existed in the original plan cache path.
assert len(re.findall(r"(?:key|get|put)\('Q'",s))==0
Path(sys.argv[2]).write_text(s)
