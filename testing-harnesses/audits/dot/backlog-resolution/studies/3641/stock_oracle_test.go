package main

import (
	"encoding/binary"
	"io"
)

func stockPQOpen3641(r io.ReaderAt, size int64, lim repPQLimits) (*repPQFile, error) {
	lim = lim.norm()
	if size < 12 {
		return nil, repPQcorrupt("%d bytes is too short for a Parquet file", size)
	}
	var head [4]byte
	if err := repPQreadFull(r, head[:], 0); err != nil {
		return nil, err
	}
	var tail [8]byte
	if err := repPQreadFull(r, tail[:], size-8); err != nil {
		return nil, err
	}
	if string(tail[4:]) == "PARE" || string(head[:]) == "PARE" {
		return nil, repPQunsupported("encrypted footer (PARE)")
	}
	if string(head[:]) != "PAR1" || string(tail[4:]) != "PAR1" {
		return nil, repPQcorrupt("bad PAR1 magic")
	}
	fl := int64(binary.LittleEndian.Uint32(tail[:4]))
	if fl == 0 || fl > size-12 {
		return nil, repPQcorrupt("footer length %d in a %d byte file", fl, size)
	}
	if fl > lim.MaxFooter {
		return nil, repPQlimitErr("footer of %d bytes", fl)
	}
	raw := make([]byte, fl)
	if err := repPQreadFull(r, raw, size-8-fl); err != nil {
		return nil, err
	}
	f := &repPQFile{Size: size, FooterOff: size - 8 - fl, FooterLen: int(fl), Raw: raw, lim: lim}
	if err := f.parseMeta(raw); err != nil {
		return nil, err
	}
	if err := f.validate(); err != nil {
		return nil, err
	}
	return f, nil
}
