package main

import (
	"crypto/sha256"
	"encoding/binary"
	"os"
	"strconv"
	"strings"
)

func ma21BaseRange(header string, size int64) (rng byteRange, ok, satisfiable bool) {
	const prefix = "bytes="
	if !strings.HasPrefix(header, prefix) {
		return byteRange{}, false, false
	}
	spec := strings.TrimPrefix(header, prefix)
	if strings.Contains(spec, ",") {
		return byteRange{}, false, false // multi-range: unsupported, ignore
	}
	dash := strings.IndexByte(spec, '-')
	if dash < 0 {
		return byteRange{}, false, false
	}
	startStr, endStr := spec[:dash], spec[dash+1:]

	if startStr == "" {
		// Suffix range: "bytes=-N" means the last N bytes.
		n, err := strconv.ParseInt(endStr, 10, 64)
		if err != nil || n < 0 {
			return byteRange{}, false, false
		}
		if n == 0 || size == 0 {
			return byteRange{}, true, false
		}
		start := size - n
		if start < 0 {
			start = 0
		}
		return byteRange{start: start, end: size - 1}, true, true
	}

	start, err := strconv.ParseInt(startStr, 10, 64)
	if err != nil || start < 0 {
		return byteRange{}, false, false
	}
	if size == 0 || start >= size {
		return byteRange{}, true, false
	}
	if endStr == "" {
		return byteRange{start: start, end: size - 1}, true, true
	}
	end, err := strconv.ParseInt(endStr, 10, 64)
	if err != nil || end < start {
		return byteRange{}, false, false
	}
	if end >= size { // clamp end to the object's actual length
		end = size - 1
	}
	return byteRange{start: start, end: end}, true, true
}
func ma21BasePlan(records []nativeStreamRecord) (head, end []byte, decoded int64) {
	head = make([]byte, nativeStreamHeader+len(records)*nativeStreamRecordSize)
	copy(head, "ZSV3")
	binary.LittleEndian.PutUint32(head[8:], uint32(len(records)))
	decoded = int64(len(head) + nativeStreamEnd)
	for i, record := range records {
		row := head[nativeStreamHeader+i*nativeStreamRecordSize:]
		copy(row[:32], record.sum[:])
		binary.LittleEndian.PutUint32(row[32:], record.logical)
		binary.LittleEndian.PutUint32(row[36:], record.wire)
		row[40] = record.codec
		decoded += int64(record.wire)
	}
	digest := sha256.Sum256(head)
	end = append([]byte("ZEND"), digest[:]...)
	return head, end, decoded
}
func (s *Store) ma21StockStatus() RemoteStatusResult {
	var res RemoteStatusResult
	if cfg, err := readRemoteConfig(s.root); err == nil {
		res.Configured, res.Endpoint, res.Bucket, res.Prefix = true, cfg.Endpoint, cfg.Bucket, cfg.Prefix
	}
	objects := map[string]int64{} // key -> object size
	var objectBytes int64
	st := s.packSnap()
	for i, p := range st.packs {
		if st.isGone(uint32(i)) || p.open {
			continue
		}
		if b := remoteBodyAt(p.path); b != nil {
			res.RemotePacks++
			res.RemoteBytes += p.size
			res.StubBytes += allocatedBytes(p.path)
			objects[b.side.Key] = b.side.ObjectSize
		} else if p.tier == tierCold {
			res.LocalCold++
		}
	}
	res.RemoteObjects = len(objects)
	for _, n := range objects {
		objectBytes += n
	}
	res.DeadMemberBytes = max(objectBytes-res.RemoteBytes, 0)
	if ents, err := os.ReadDir(tierPackDir(s.root, tierCold)); err == nil {
		for _, e := range ents {
			if strings.HasSuffix(e.Name(), remoteRetiredSuffix) {
				res.Retired++
			}
		}
	}
	if rs, err := remoteStoreFor(s.root); err == nil {
		res.Stats = rs.snapshot()
	}
	return res
}
