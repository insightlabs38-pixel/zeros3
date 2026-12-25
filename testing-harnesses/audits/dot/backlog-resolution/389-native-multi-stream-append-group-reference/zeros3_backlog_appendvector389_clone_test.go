package main

import (
	"bytes"
	"encoding"
	"encoding/hex"
	"fmt"
	"io"
	"time"
)

// Exact DF151 extendObject with only a publication callback seam.
func (s *Store) av389Extend(cur *objectEntry, sm *servedManifest, members []*appendMember, body io.Reader, ws []io.Writer, dig *appendDigests, publish func(publicationIntent) (*objectEntry, bool, error)) (*objectEntry, error) {
	first, last := &members[0].req, members[len(members)-1]
	var size int64
	var baseSHA [32]byte
	if cur != nil {
		size, baseSHA = cur.size, cur.manifestSHA256
	}
	st, objSHA, objMD5, sm, err := s.appendStateOf(sm)
	if err != nil {
		return nil, err
	}
	total := first.size // of the bytes added; < 0 when unknown
	var data []byte
	if body == nil {
		data, total = members[0].data, 0
		if len(members) > 1 {
			for _, m := range members {
				total += int64(len(m.data))
			}
			data = make([]byte, 0, total)
		}
		for _, m := range members {
			if len(members) > 1 {
				data = append(data, m.data...)
			}
			objMD5.Write(m.data)
			m.etag = hex.EncodeToString(objMD5.Sum(nil))
		}
		total = int64(len(data))
		if total == 0 && cur != nil {
			last.req.op.done(false)
			return cur, nil // nothing to add: the object is already the result
		}
		objSHA.Write(data)
	}

	refs := []chunkRef{}
	var ing ingestResult
	keep := func(n int) {
		refs = make([]chunkRef, n, n+4)
		for i := range refs {
			refs[i] = chunkRef{SHA256: hex.EncodeToString(sm.sums[i*32 : i*32+32]), Length: sm.length(i)}
		}
	}
	pieces := 0
	if sm != nil {
		pieces = sm.chunkCount() - st.stable
	}
	added := total
	present := sm == nil || s.appendKept(sm)
	if body == nil && !st.rechunk && present {
		sink := s.newArrivalSink(max(1, size-sm.startOrZero(st.stable)+total))
		defer func() {
			if sink != nil {
				sink.Abort()
			}
		}()
		if err := s.appendChunks(sink, sm, &st, data, last.sum, len(members) == 1 && last.haveSum, pieces, keep, &refs); err != nil {
			return nil, err
		}
		if k, ok := sink.(*segSink); ok {
			ing.seg, ing.finish = k, k.Flush
		} else if err := sink.Flush(); err != nil {
			return nil, fmt.Errorf("cas write failed: %w", err)
		}
		sink = nil
	} else {
		if !present {
			if sm, err = s.listWhole(sm); err != nil {
				return nil, err
			}
			st.stable = 0
			s.appendRewrites.Add(1)
		}
		src := io.Reader(bytes.NewReader(data))
		if body != nil {
			src = io.TeeReader(body, io.MultiWriter(append(ws, objSHA, objMD5)...))
		}
		from := sm.startOrZero(st.stable)
		if total >= 0 {
			total += size - from
		}
		if from < size {
			rd := s.openServedReader(sm, byteRange{from, size - 1})
			defer rd.close()
			src = io.MultiReader(&objectReaderIO{rd: rd}, src)
		}
		if ing, err = s.ingestStream(src, false, ingestOptions{size: total, overlapFlush: true}); err != nil {
			return nil, err
		}
		if body != nil {
			if _, err := dig.verify(); err != nil {
				ing.finishIngest() // join the running publication; its chunks stay unreachable
				return nil, err
			}
		}
		if added = from + ing.size - size; added < 0 {
			ing.finishIngest()
			return nil, fmt.Errorf("append: read %d of %d base bytes", ing.size, size-from)
		}
		keep(st.stable)
		refs = append(refs, ing.chunks...)
		st.stable, st.pos, st.roll, st.rechunk = max(st.stable, len(refs)-1), -1, 0, false
	}
	defer ing.finishIngest()

	if st.sha, err = objSHA.(encoding.BinaryMarshaler).MarshalBinary(); err == nil {
		st.md5, err = objMD5.(encoding.BinaryMarshaler).MarshalBinary()
	}
	if err != nil {
		return nil, err
	}
	var osum [32]byte
	objSHA.Sum(osum[:0])
	man := buildManifestV1FromRefs(refs, size+added, osum, hex.EncodeToString(objMD5.Sum(nil)), first.contentType, first.metadata)
	if sm != nil {
		man.ContentType, man.Metadata = sm.man.ContentType, sm.man.Metadata
	}
	if last.req.id != "" {
		man.ManifestUUID = appendUUID(last.tail)
		man.VersionID = man.ManifestUUID
	}
	chained := cur != nil && operationMarked(cur.manifestUUID, time.Now().Add(-operationRetention).UnixMilli()) != operationNone
	switch {
	case !chained:
		last.req.op.stamp(&man, operationRoot)
	case last.req.op != nil:
		last.req.op.stamp(&man, operationChain)
	default: // cur's receipt, or one before it, leaves the namespace: say so
		u, _ := nsParseUUID(man.ManifestUUID)
		man.ManifestUUID = operationUUID([8]byte(u[8:]), operationLink, time.Now().UnixMilli())
		man.VersionID = man.ManifestUUID
	}
	// Page the list here (section 5a), so the state and the served manifest below match the root that is written.
	if sm != nil && sm.list != nil {
		man.pages = &manifestPages{list: *sm.list}
	}
	open := len(refs) - st.stable
	man.resume = digestResumeOf(st.sha, st.md5, open)
	man = s.pageManifest(man)
	st.stable = len(man.Chunks) - open
	entry, _, err := publish(publicationIntent{bucket: first.bucket, key: first.key, man: man, ingested: &ing, check: func(now *objectEntry, exists bool) error {
		if exists != (cur != nil) || exists && now.manifestSHA256 != baseSHA {
			return errInvalidWriteOffset
		}
		// The same root: the members' own preconditions still hold.
		if exists {
			return errRootExtends
		}
		return nil
	}})
	if err != nil {
		return nil, err
	}
	last.req.op.done(true)
	st.sum = entry.manifestSHA256
	s.appendStates.put(&st, baseSHA)
	if cur != nil {
		s.mcache.forget(baseSHA)
	}
	// The next append reads this root: serve it the manifest just written instead of loading and parsing it.
	s.mcache.get(entry.manifestSHA256, entry.manifestUUID, func() (*servedManifest, error) { return newServedManifest(man, entry.manifestSHA256) })
	return entry, nil
}
