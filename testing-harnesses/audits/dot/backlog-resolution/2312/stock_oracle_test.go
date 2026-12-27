package main

import (
	"bytes"
	"compress/flate"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
)

func stockBergAvroDecode2312(codec string, b []byte) (out []byte, err error) {
	switch codec {
	case "null":
		return b, nil
	case "deflate":
		out, err = readAllLimited(flate.NewReader(bytes.NewReader(b)), bergBlockMax)
	case "snappy": // a CRC-32 of the content follows
		if len(b) < 4 {
			return nil, fmt.Errorf("%w: Avro block", errBergDamaged)
		}
		if out, _, err = repSNParse(b[:len(b)-4], repSNLimits{MaxDecoded: bergBlockMax}); err == nil && crc32.ChecksumIEEE(out) != binary.BigEndian.Uint32(b[len(b)-4:]) {
			err = errors.New("checksum")
		}
	case "zstandard":
		var w bytes.Buffer
		_, err = repZSParse(bytes.NewReader(b), &w, io.Discard, repZSOptions{repZSLimits: repZSLimits{MaxTotalDecoded: bergBlockMax}})
		out = w.Bytes()
	default:
		return nil, bergErr("Avro codec %q is not supported", codec)
	}
	if err != nil {
		return nil, fmt.Errorf("%w: Avro block: %v", errBergDamaged, err)
	}
	return out, nil
}
