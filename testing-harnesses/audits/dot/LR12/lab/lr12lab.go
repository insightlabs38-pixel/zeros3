package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
)

type lr12Row struct {
	sum [32]byte
	n   uint32
}
type lr12Index struct {
	key  [32]byte
	rows []lr12Row
	pos  map[lr12Row]uint64
}

const (
	lr12JSON = iota
	lr12Gzip
	lr12Raw
	lr12Prefix
	lr12Basis
)

var errLR12Basis = errors.New("unaligned lab basis")
var errLR12Frame = errors.New("invalid lab representation")

func lr12MakeIndex(rows []lr12Row) *lr12Index {
	b := &lr12Index{rows: slices.Clone(rows), pos: make(map[lr12Row]uint64, len(rows))}
	h := sha256.New()
	h.Write([]byte("ZR12 authenticated fixture basis v1"))
	for i, row := range b.rows {
		var tmp [36]byte
		copy(tmp[:32], row.sum[:])
		binary.LittleEndian.PutUint32(tmp[32:], row.n)
		h.Write(tmp[:])
		if _, ok := b.pos[row]; !ok {
			b.pos[row] = uint64(i + 1)
		}
	}
	h.Sum(b.key[:0])
	return b
}
func lr12AppendRow(out []byte, row lr12Row) []byte {
	out = append(out, row.sum[:]...)
	return binary.AppendUvarint(out, uint64(row.n))
}

type lr12Ordered struct {
	row lr12Row
	at  uint16
}

func lr12Encode(mode int, rows []lr12Row, basis *lr12Index) ([]byte, error) {
	if len(rows) == 0 || len(rows) > maxSyncBatchDescriptors {
		return nil, errLR12Frame
	}
	if mode == lr12JSON || mode == lr12Gzip {
		d := nativeBatchEnvelope[syncChunkDescriptor]{Version: nativeBatchVersion, Items: make([]syncChunkDescriptor, len(rows))}
		for i, row := range rows {
			d.Items[i] = syncChunkDescriptor{SHA256: hex.EncodeToString(row.sum[:]), Length: int64(row.n)}
		}
		data, e := json.Marshal(d)
		if e != nil || mode == lr12JSON {
			return data, e
		}
		var out bytes.Buffer
		out.WriteString("ZR12")
		out.WriteByte(lr12Gzip)
		z, e := gzip.NewWriterLevel(&out, gzip.BestSpeed)
		if e != nil {
			return nil, e
		}
		if _, e = z.Write(data); e != nil {
			return nil, e
		}
		if e = z.Close(); e != nil {
			return nil, e
		}
		return out.Bytes(), nil
	}
	out := make([]byte, 0, 39+36*len(rows))
	out = append(out, 'Z', 'R', '1', '2', byte(mode))
	out = binary.LittleEndian.AppendUint16(out, uint16(len(rows)))
	switch mode {
	case lr12Raw:
		for _, row := range rows {
			out = lr12AppendRow(out, row)
		}
	case lr12Prefix:
		ref := make([]lr12Ordered, len(rows))
		for i, row := range rows {
			ref[i] = lr12Ordered{row, uint16(i)}
		}
		slices.SortFunc(ref, func(a, b lr12Ordered) int {
			if c := bytes.Compare(a.row.sum[:], b.row.sum[:]); c != 0 {
				return c
			}
			return int(a.at) - int(b.at)
		})
		var prev [32]byte
		for i, x := range ref {
			p := 0
			if i > 0 {
				for p < len(prev) && prev[p] == x.row.sum[p] {
					p++
				}
			}
			out = binary.LittleEndian.AppendUint16(out, x.at)
			out = append(out, byte(p))
			out = append(out, x.row.sum[p:]...)
			out = binary.AppendUvarint(out, uint64(x.row.n))
			prev = x.row.sum
		}
	case lr12Basis:
		if basis == nil {
			return nil, errLR12Basis
		}
		out = append(out, basis.key[:]...)
		for _, row := range rows {
			pos := basis.pos[row]
			out = binary.AppendUvarint(out, pos)
			if pos == 0 {
				out = lr12AppendRow(out, row)
			}
		}
	default:
		return nil, errLR12Frame
	}
	return out, nil
}

func lr12Decode(body []byte, basis *lr12Index) ([]lr12Row, error) {
	if !bytes.HasPrefix(body, []byte("ZR12")) {
		return lr12DecodeJSON(body)
	}
	if len(body) < 5 {
		return nil, errLR12Frame
	}
	mode, body := body[4], body[5:]
	if mode == lr12Gzip {
		z, e := gzip.NewReader(bytes.NewReader(body))
		if e != nil {
			return nil, e
		}
		defer z.Close()
		data, e := readAllLimited(z, maxNativeBatchBytes)
		if e != nil {
			return nil, e
		}
		return lr12DecodeJSON(data)
	}
	if len(body) < 2 {
		return nil, errLR12Frame
	}
	n := int(binary.LittleEndian.Uint16(body))
	body = body[2:]
	if n == 0 || n > maxSyncBatchDescriptors {
		return nil, errLR12Frame
	}
	if mode == lr12Basis {
		if basis == nil || len(body) < len(basis.key) || !bytes.Equal(basis.key[:], body[:len(basis.key)]) {
			return nil, errLR12Basis
		}
		body = body[len(basis.key):]
	}
	out := make([]lr12Row, n)
	var locations [maxSyncBatchDescriptors]bool
	var prev [32]byte
	for i := range out {
		at, p := i, 0
		if mode == lr12Basis {
			idx, l := binary.Uvarint(body)
			if l <= 0 || idx > uint64(len(basis.rows)) {
				return nil, errLR12Frame
			}
			body = body[l:]
			if idx != 0 {
				out[i] = basis.rows[idx-1]
				continue
			}
		} else if mode == lr12Prefix {
			if len(body) < 3 {
				return nil, errLR12Frame
			}
			at, p = int(binary.LittleEndian.Uint16(body)), int(body[2])
			body = body[3:]
			if at >= n || locations[at] || p > 32 || p > 0 && i == 0 {
				return nil, errLR12Frame
			}
			locations[at] = true
		} else if mode != lr12Raw {
			return nil, errLR12Frame
		}
		if len(body) < 32-p {
			return nil, errLR12Frame
		}
		row := &out[at]
		copy(row.sum[:p], prev[:p])
		copy(row.sum[p:], body[:32-p])
		body = body[32-p:]
		length, l := binary.Uvarint(body)
		if l <= 0 || length == 0 || length > maxSyncChunkBytes {
			return nil, errLR12Frame
		}
		row.n = uint32(length)
		body = body[l:]
		prev = row.sum
	}
	if len(body) != 0 {
		return nil, errLR12Frame
	}
	return out, nil
}

func lr12DecodeJSON(data []byte) ([]lr12Row, error) {
	items, e := decodeNativeBatch[syncChunkDescriptor](data, maxSyncBatchDescriptors)
	if e != nil {
		return nil, e
	}
	out := make([]lr12Row, len(items))
	for i, d := range items {
		sum, _, e := normalizedSyncDigest(d.SHA256, d.Length)
		if e != nil {
			return nil, e
		}
		out[i] = lr12Row{sum, uint32(d.Length)}
	}
	return out, nil
}

// Called only by the lab hook after the standard signed payload/body check.
func (s *Server) lr12Negotiate(w http.ResponseWriter, r *http.Request, body []byte) {
	rows, e := lr12Decode(body, s.lr12Basis)
	if errors.Is(e, errLR12Basis) {
		writeSyncError(w, http.StatusConflict, "LabBasisRequired", "use the stateless exact representation")
		return
	}
	if e != nil {
		writeSyncError(w, http.StatusBadRequest, "InvalidBatch", "invalid experimental roster")
		return
	}
	sums := make([][32]byte, len(rows))
	for i, row := range rows {
		sums[i] = row.sum
	}
	if e := s.nativeStreams.await(r.Context(), sums); e != nil {
		writeSyncError(w, http.StatusConflict, "StreamInFlight", e.Error())
		return
	}
	reply := nativeBatchMissing{Version: nativeBatchVersion, Count: len(rows), Bits: make([]byte, (len(rows)+7)/8)}
	for i, row := range rows {
		s.store.mpin(row.sum)
		if n, e := s.store.casStatOrVirtual(row.sum); e != nil || n != int64(row.n) {
			reply.Bits[i/8] |= 1 << uint(i%8)
		}
	}
	writeSyncJSON(w, http.StatusOK, reply)
}
