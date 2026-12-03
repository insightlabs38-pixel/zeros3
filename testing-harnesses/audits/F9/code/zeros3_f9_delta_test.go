//go:build f9delta

package main

// F9 delta decomposition (audit harness, not a regression test).
//
//	F9_STORE=store F9_VERSIONS=path,path,... F9_OUT=out.jsonl F9_DUMP=dir go test -tags f9delta -run TestF9Delta .
//
// Opens a disposable lane store (a copy), and for every authority record reports its form, bases and the
// stored bytes of its pieces. For each delta it decodes every frame: copy coverage (exact copies, residual
// copies and their nonzero residual bytes, literals), the raw program sections (residual, split literals,
// op stream) and their coded size today (the frame payload) against the same frame program coded by
// DEFLATE-6 without dictionary and by LZRC (frame-local, no dictionary; and primed with the frame's own
// DEFLATE dictionary bytes when it has one). Section streams per record are written to F9_DUMP for the
// Python LZMA bounds. Frame programs are re-derived from the payload, so this measures the shipped parse.

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func f9LZRCLen(e *lzrcEncoder, dict, b []byte) int {
	if len(b) == 0 {
		return 0
	}
	e.setDict(dict, nil)
	out, ok := e.encodeBlock(nil, b, len(b)+len(b)/4+64)
	if !ok {
		return len(b) + 1
	}
	return len(out)
}

func TestF9Delta(t *testing.T) {
	root, out := os.Getenv("F9_STORE"), os.Getenv("F9_OUT")
	if root == "" || out == "" {
		t.Skip("set F9_STORE, F9_VERSIONS, F9_OUT, F9_DUMP")
	}
	byHash := map[[32]byte]string{}
	data := map[[32]byte][]byte{}
	for _, p := range strings.Split(os.Getenv("F9_VERSIONS"), ",") {
		b, err := os.ReadFile(p)
		mustOKTB(t, err)
		h := sha256.Sum256(b)
		byHash[h], data[h] = filepath.Base(p), b
	}
	name := func(h [32]byte) string {
		if n, ok := byHash[h]; ok {
			return n
		}
		return hex.EncodeToString(h[:6])
	}
	dump := os.Getenv("F9_DUMP")
	if dump != "" {
		mustOKTB(t, os.MkdirAll(dump, 0o755))
	}
	s, err := OpenStore(root)
	mustOKTB(t, err)
	defer s.Close()
	f, err := os.Create(out)
	mustOKTB(t, err)
	defer f.Close()
	enc := json.NewEncoder(f)
	shas, err := s.authFiles()
	mustOKTB(t, err)
	e := newLZRCEncoder()
	for _, sha := range shas {
		rec, err := s.authLoad(sha)
		mustOKTB(t, err)
		row := map[string]any{"kind": "record", "target": name(rec.SHA), "form": rec.Form, "depth": rec.Depth, "size": rec.Size}
		var bases []string
		for _, b := range rec.Bases {
			bases = append(bases, name(b.SHA))
		}
		row["bases"] = bases
		var stored, logical int64
		codecs := map[byte]int{}
		for _, p := range rec.Pieces {
			logical += int64(p.Len)
			if loc, ok := s.packLookup(p.SHA); ok {
				stored += int64(loc.stored)
				codecs[loc.codec]++
			} else if n, err := s.casStat(p.SHA); err == nil {
				stored += n
				codecs[255]++
			}
		}
		row["pieces"], row["piece_logical"], row["piece_stored"], row["piece_codecs"] = len(rec.Pieces), logical, stored, codecs
		if rec.Form != authFormDelta {
			mustOKTB(t, enc.Encode(row))
			continue
		}
		blob, err := s.authRecordBlob(rec)
		mustOKTB(t, err)
		h, _, err := xdParseHeader(blob)
		mustOKTB(t, err)
		srcs := make([][]byte, len(h.bases))
		for i, b := range h.bases {
			srcs[i] = data[b.SHA]
			if srcs[i] == nil {
				t.Fatalf("base %x not in F9_VERSIONS", b.SHA[:6])
			}
		}
		dictOf := func(segs []xdDictSeg) ([]byte, error) {
			var d []byte
			for _, sg := range segs {
				d = append(d, srcs[sg.base][sg.off:sg.off+sg.n]...)
			}
			return d, nil
		}
		var resAll, litAll, headAll, progAll []byte
		st := map[string]int64{"blob": int64(len(blob)), "header": h.hdrLen, "frames": int64(len(h.frames))}
		modes := map[byte]int{}
		for i, fr := range h.frames {
			payload := blob[fr.poff : fr.poff+fr.plen]
			modes[fr.mode]++
			ops, err := xdDecodeFrameWith(&h, i, payload, dictOf)
			mustOKTB(t, err)
			for _, op := range ops {
				switch {
				case op.base < 0:
					st["lit_bytes"] += op.n
					st["lit_ops"]++
				case op.res != nil:
					st["resid_copy_bytes"] += op.n
					st["resid_ops"]++
					for _, c := range op.res {
						if c != 0 {
							st["resid_nonzero"]++
						}
					}
				default:
					st["copy_bytes"] += op.n
					st["copy_ops"]++
				}
			}
			var dict []byte
			pl := payload
			if fr.mode&xdModeDict != 0 {
				segs, rest, err := xdParseDictDesc(&h, payload)
				mustOKTB(t, err)
				dict, _ = dictOf(segs)
				st["dict_desc"] += int64(len(payload) - len(rest))
				pl = rest
			}
			prog := pl
			if fr.mode&xdModeDeflate != 0 {
				prog, err = xdInflateDict(pl, dict, xdMaxProgram)
				mustOKTB(t, err)
			}
			// sections, as xdDecodeFrameWith reads them
			pos := 0
			sec := func() []byte {
				n, w := uvarintLen(prog[pos:])
				b := prog[pos+w : pos+w+int(n)]
				pos += w + int(n)
				return b
			}
			if fr.mode&xdModeResid != 0 {
				resAll = append(resAll, sec()...)
			}
			if fr.mode&xdModeSplit != 0 {
				litAll = append(litAll, sec()...)
			}
			headAll = append(headAll, prog[pos:]...)
			progAll = append(progAll, prog...)
			st["prog_raw"] += int64(len(prog))
			st["payload_now"] += fr.plen
			st["frame_deflate6_nodict"] += int64(min(xdDeflateLen(prog, 6), len(prog)))
			st["frame_lzrc_nodict"] += int64(min(f9LZRCLen(e, nil, prog), len(prog)))
			if dict != nil {
				st["frame_lzrc_dict"] += int64(min(f9LZRCLen(e, dict, prog), len(prog)))
			} else {
				st["frame_lzrc_dict"] += int64(min(f9LZRCLen(e, nil, prog), len(prog)))
			}
		}
		st["res_raw"], st["lit_raw"], st["head_raw"] = int64(len(resAll)), int64(len(litAll)), int64(len(headAll))
		// record-level (frames joined; not frame-independent): bounds on what a stronger coder sees
		st["rec_lzrc_prog"] = int64(f9LZRCLen(e, nil, progAll))
		st["rec_lzrc_res"], st["rec_lzrc_lit"], st["rec_lzrc_head"] = int64(f9LZRCLen(e, nil, resAll)), int64(f9LZRCLen(e, nil, litAll)), int64(f9LZRCLen(e, nil, headAll))
		st["rec_deflate6_res"], st["rec_deflate6_lit"], st["rec_deflate6_head"] = int64(xdDeflateLen(resAll, 6)), int64(xdDeflateLen(litAll, 6)), int64(xdDeflateLen(headAll, 6))
		row["xd"], row["modes"], row["version"] = st, modes, h.ver
		if dump != "" {
			base := filepath.Join(dump, name(rec.SHA))
			for k, b := range map[string][]byte{"res": resAll, "lit": litAll, "head": headAll, "prog": progAll} {
				mustOKTB(t, os.WriteFile(base+"."+k, b, 0o644))
			}
		}
		mustOKTB(t, enc.Encode(row))
		t.Logf("%s <- %v: blob %d, %v", name(rec.SHA), bases, len(blob), st)
	}
}

func uvarintLen(b []byte) (uint64, int) {
	var x uint64
	var s uint
	for i, c := range b {
		if c < 0x80 {
			return x | uint64(c)<<s, i + 1
		}
		x |= uint64(c&0x7f) << s
		s += 7
	}
	return 0, 0
}
