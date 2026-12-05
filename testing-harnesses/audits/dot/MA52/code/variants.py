#!/usr/bin/env python3
from pathlib import Path
import sys
src=Path(sys.argv[1]).read_text()
out=Path(sys.argv[2])
modes=set(sys.argv[3:])
assert modes <= {"discover","prove","stream"}
def part(a,b):
    lo=src.index(a);hi=src.index(b,lo+len(a));return lo,hi,src[lo:hi]
if modes & {"discover","prove"}:
    a=src.index("func (s *Store) discoverAuthorityRepair(")
    p=src.rindex("// discoverAuthorityRepair",0,a)
    helper='''// repairTypedDamage is the projection of true keys that would match the
// canonical lowercase digests emitted by the legacy authority chunk list.
func repairTypedDamage(damage map[string]bool) (map[[32]byte]bool,bool) {
	if len(damage)>4096 { return nil,false }
	var out map[[32]byte]bool
	for k, present := range damage {
		if !present || strings.ContainsAny(k,"ABCDEF") {
			continue
		}
		sum, err := decodeHexSHA256(k)
		if err != nil {
			continue
		}
		if out == nil {
			out = make(map[[32]byte]bool)
		}
		out[sum] = true
	}
	return out,true
}

'''
    if "discover" in modes:
        helper+='''func repairPieceDirect(pieces []authPiece, damage map[[32]byte]bool) bool {
	for _, p := range pieces {
		if damage[p.SHA] {
			return true
		}
	}
	return false
}

'''
    src=src[:p]+helper+src[p:]
if "discover" in modes:
    a,b,s=part("func (s *Store) discoverAuthorityRepair(","\ntype scopedAuthorityRepair")
    start=s.index("\tnodes := make")
    s=s[:start]+"\ttypedDamage, typedReady := repairTypedDamage(damage)\n"+s[start:]
    i=s.index("\t\tvar chunks []chunkRef")
    j=s.index("\n\t\tnode.affected",i)
    old=s[i:j]
    rep=old[:old.index("\n\t\t} else {")]+'''
			out.components += len(chunks)
			for _, chunk := range chunks {
				node.direct = node.direct || damage[chunk.SHA256]
			}
		} else if !typedReady {
			chunks, node.err = s.authRecordChunks(record)
			if node.err != nil { return node }
			out.components += len(chunks)
			for _, chunk := range chunks { node.direct = node.direct || damage[chunk.SHA256] }
		} else {
			out.components += len(record.Pieces)
			node.direct = repairPieceDirect(record.Pieces, typedDamage)
		}
'''.rstrip()
    src=src[:a]+s[:i]+rep+s[j:]+src[b:]
if "prove" in modes:
    a,b,s=part("func (s *Store) proveRepairClosure(","\n// restoreRepresentationInputs")
    i=s.index("\tfor _, rec := range closure")
    s=s[:i]+'''	var typedDamage map[[32]byte]bool
	typedReady := true
	if !structural {
		typedDamage, typedReady = repairTypedDamage(bad)
	}
	check := func(sum [32]byte, length int64) error {
		data, err := s.casRead(sum)
		if err != nil { return err }
		if int64(len(data)) != length { return errAuthMismatch }
		return nil
	}
'''+s[i:]
    i=s.index("\t\tchunks, err :=")
    s=s[:i]+'''		if typedReady && rec.Form != authFormRep {
			for _, piece := range rec.Pieces {
				if !structural && !typedDamage[piece.SHA] { continue }
				if err := check(piece.SHA,piece.Len); err != nil {return err}
			}
			continue
		}
'''+s[i:]
    a2=s.index("\t\t\tdata, err := s.casRead(sum)")
    b2=s.index("\n\t\t}",a2)
    s=s[:a2]+'''			if err := check(sum,c.Length); err != nil {return err}'''+s[b2:]
    src=src[:a]+s+src[b:]
if "stream" in modes:
    a,b,s=part("func (s *Store) repairScopedAuthorityCandidate(","\n// proveRepairClosure")
    sig="\tfetch := func(_ [32]byte, n int64) ([]byte, error) {"
    assert s.count(sig)==1 and s.count("\t\tdata := make([]byte, n)")==1
    s=s.replace(sig,"\tvar streamScratch []byte\n"+sig).replace("\t\tdata := make([]byte, n)",'''		if int64(cap(streamScratch))<n {
			streamScratch=make([]byte,n)
		} else {
			streamScratch=streamScratch[:n]
		}
		// installExactAuthorityRepair consumes these bytes synchronously.
		data := streamScratch''')
    src=src[:a]+s+src[b:]
out.write_text(src)
