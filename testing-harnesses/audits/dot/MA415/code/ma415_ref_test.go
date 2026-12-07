package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
)

func (s *Store) ma415Original() error {
	x := &s.auth.ag
	if g := x.groups[x.last]; g != nil && !g.sealed {
		fi, err := g.f.Stat()
		if err != nil {
			return s.agReloadLocked()
		}
		if fi.Size() != g.size {
			b, err := io.ReadAll(io.NewSectionReader(g.f, 0, fi.Size()))
			if err != nil {
				return err
			}
			g.size = fi.Size()
			ents, end, sealed, dmg := ma415ScanOriginal(b, g.seq, g.end)
			g.end, g.damaged = end, append(g.damaged, dmg...)
			x.apply(g, ents)
			if sealed {
				g.sealed, g.ents = true, nil
			}
		}
	}
	for {
		next := x.last + 1
		if len(x.groups) == 0 {
			return s.agReloadLocked()
		}
		g, err := agOpenGroup(s.agPath(next), next)
		if os.IsNotExist(err) {
			return nil
		}
		if err != nil {
			return err
		}
		x.groups[next], x.last = g, next
		fr := g.ents
		g.ents = nil
		x.apply(g, fr)
		if g.sealed {
			g.ents = nil
		}
	}
}
func ma415ScanOriginal(b []byte, seq uint64, from int64) (ents []agEnt, end int64, sealed bool, damaged []string) {
	off := from
	for off < int64(len(b)) {
		kind, p, n, ok := agParse(b[off:])
		if !ok {
			next := int64(-1)
			for i := off + 1; i < int64(len(b)); {
				j := bytes.Index(b[i:], []byte(agFrameMagic))
				if j < 0 {
					break
				}
				if _, _, _, ok := agParse(b[i+int64(j):]); ok {
					next = i + int64(j)
					break
				}
				i += int64(j) + 1
			}
			if next < 0 {
				return ents, off, false, damaged
			}
			damaged = append(damaged, fmt.Sprintf("group %016x bytes %d-%d", seq, off, next))
			off = next
			continue
		}
		if kind == agSealFrame {
			return ents, off + n, true, damaged
		}
		ents = append(ents, agEnt{agFrameSHA(kind, p), agLoc{seq, off, n, kind}})
		off += n
	}
	return ents, off, false, damaged
}
