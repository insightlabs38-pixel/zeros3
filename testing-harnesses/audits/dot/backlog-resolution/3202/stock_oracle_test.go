package main

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"hash/crc32"
	"io"
)

func geoSemanticDecode3202(codec int, payload []byte, want int64, lim repPQLimits) ([]byte, error) {
	if want < 0 || want > lim.MaxPage {
		return nil, fmt.Errorf("semantic page budget")
	}
	var body []byte
	var e error
	switch codec {
	case repPQCodecNone:
		body = payload
	case repPQCodecSnappy:
		body, _, e = repSNParse(payload, repSNLimits{MaxDecoded: lim.MaxPage})
	case repPQCodecZstd:
		var plain bytes.Buffer
		cp := repPQNewCompressor(codec, lim)
		_, e = repZSParse(bytes.NewReader(payload), &plain, nil, repZSOptions{repZSLimits: cp.zstdLimits(), NoSeqModel: true})
		body = plain.Bytes()
	case repPQCodecGzip:
		r := bytes.NewReader(payload)
		z, err := gzip.NewReader(r)
		if err != nil {
			return nil, err
		}
		z.Multistream(false)
		body, e = io.ReadAll(io.LimitReader(z, want+1))
		ce := z.Close()
		if e == nil {
			e = ce
		}
		if e == nil && r.Len() != 0 {
			e = fmt.Errorf("gzip page trailing bytes")
		}
	default:
		return nil, fmt.Errorf("unsupported semantic page codec")
	}
	if e != nil {
		return nil, e
	}
	if int64(len(body)) != want {
		return nil, fmt.Errorf("semantic page decoded extent")
	}
	return body, nil
}
func geoSemanticContent3202(rd io.ReaderAt, f *repPQFile, c *repPQChunk, lim repPQLimits, pages *int, work *int64, value func([]byte) error, level func([]byte, int) error) error {
	spec := repPQcolSpec{Phys: f.Columns[c.Col].Phys, TypeLen: f.Columns[c.Col].TypeLen, MaxDef: f.Columns[c.Col].MaxDef, MaxRep: f.Columns[c.Col].MaxRep}
	if spec.Phys != repPQTByteArr || spec.MaxRep != 0 || spec.MaxDef < 0 || spec.MaxDef > 1 {
		return fmt.Errorf("semantic geometry column")
	}
	rs := &repPQrunState{}
	sink := &repPQsink{value: value, level: level}
	var dict *repPQdict
	var rows int64
	ordinal := 0
	e := f.Pages(rd, c, func(p *repPQPage, _ []byte) error {
		if *pages <= 0 || p.Uncomp < 0 || int64(p.Uncomp) > *work {
			return fmt.Errorf("semantic decoded page budget")
		}
		*pages--
		*work -= int64(p.Uncomp)
		payload, e := repPQReadPayload(rd, p)
		if e != nil {
			return e
		}
		if p.HasCRC && crc32.ChecksumIEEE(payload) != uint32(p.CRC) {
			return fmt.Errorf("semantic page CRC")
		}
		var lv, v []byte
		if p.Type == repPQPageDataV2 {
			if p.RepLen != 0 || p.DefLen < 0 || int64(p.DefLen) > int64(len(payload)) || int64(p.DefLen) > int64(p.Uncomp) || (spec.MaxDef == 0) != (p.DefLen == 0) {
				return fmt.Errorf("semantic v2 level extent")
			}
			lv = payload[:p.DefLen]
			codec := c.Codec
			if !p.IsComp {
				codec = repPQCodecNone
			}
			v, e = geoSemanticDecode3202(codec, payload[p.DefLen:], int64(p.Uncomp-p.DefLen), lim)
		} else {
			var body []byte
			body, e = geoSemanticDecode3202(c.Codec, payload, int64(p.Uncomp), lim)
			if e == nil {
				if p.Type == repPQPageDict {
					v = body
				} else {
					lv, v, e = repPQsplitV1(spec, body)
				}
			}
		}
		if e != nil {
			return e
		}
		switch p.Type {
		case repPQPageDict:
			if ordinal != 0 || dict != nil || p.NumValues < 0 || p.NumValues > repPQMaxPageValues || int64(len(v)) > lim.MaxDict || p.Enc != repPQEncPlain && p.Enc != repPQEncPlainDict {
				return fmt.Errorf("semantic dictionary profile")
			}
			r, used, e := repPQdecodePlain(spec, v, int(p.NumValues), lim)
			if e != nil {
				return e
			}
			if used != len(v) {
				return fmt.Errorf("semantic dictionary extent")
			}
			dict = repPQnewDict(r)
		case repPQPageData, repPQPageDataV2:
			if p.NumValues < 0 || int64(p.NumValues) > c.NumValues-rows || p.Type == repPQPageData && spec.MaxDef > 0 && p.DefEnc != repPQEncRLE || !repPQencodingSupported(spec, p.Enc) {
				return fmt.Errorf("semantic data page profile")
			}
			pc, _, e := repPQdecodePage(p, spec, dict, lv, v, lim)
			if e != nil {
				return e
			}
			if p.Type == repPQPageDataV2 && pc.n-pc.present != int(p.NumNulls) || pc.vals.n != pc.present {
				return fmt.Errorf("semantic page value count")
			}
			rows += int64(pc.n)
			if e = repPQfeed(sink, spec, &pc, rs); e != nil {
				return e
			}
		default:
			return fmt.Errorf("semantic unsupported page")
		}
		ordinal++
		return nil
	})
	if e != nil {
		return e
	}
	if rows != c.NumValues {
		return fmt.Errorf("semantic chunk row count")
	}
	return rs.finish(level)
}
