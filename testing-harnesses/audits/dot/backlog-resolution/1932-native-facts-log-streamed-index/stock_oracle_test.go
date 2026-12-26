package main

import (
	"encoding/binary"
	"os"
)

func (l *factsLog) stockOpen1932(s *Store) {
	if l.ready {
		return
	}
	l.ready = true
	for i := range l.gen {
		g := &l.gen[i]
		g.at = map[factsKey][2]int64{}
		f, err := os.OpenFile(l.path(s, i), os.O_RDWR, 0)
		if err != nil {
			continue
		}
		b, err := readAllLimited(f, factsLogMax+(4<<20))
		if err != nil {
			f.Close()
			continue
		}
		at := 0
		for len(b)-at >= factsHead+8 {
			n := int(binary.LittleEndian.Uint32(b[at:]))
			if n > len(b)-at-factsHead-8 {
				break
			}
			g.at[factsKey(b[at+4:][:16])] = [2]int64{int64(at + factsHead), int64(n)} // it is checked when it is read
			at += factsHead + n + 8
		}
		g.f, g.size = f, int64(at) // what follows is written over
	}
}
