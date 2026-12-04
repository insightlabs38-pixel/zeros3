package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
)

func (s *Store) ma22StockRoots() (map[string]map[rootRef]bool, error) {
	membership := map[string]map[rootRef]bool{}
	add := func(root rootRef, sha string) {
		m, ok := membership[sha]
		if !ok {
			m = map[rootRef]bool{}
			membership[sha] = m
		}
		m[root] = true
	}

	curObjs, err := s.snapshotNamespace()
	if err != nil {
		return nil, err
	}
	histObjs, err := s.snapshotHistory()
	if err != nil {
		return nil, err
	}
	for _, o := range curObjs {
		root := rootRef{"current", o.bucket + "/" + o.key}
		man, err := s.readVerifiedManifest(o.entry.manifestUUID, o.entry.manifestSHA256)
		if err != nil {
			continue
		}
		for _, c := range man.Chunks {
			add(root, c.SHA256)
		}
	}
	for _, o := range histObjs {
		root := rootRef{"historical", fmt.Sprintf("%s/%s@%s", o.bucket, o.key, o.entry.versionID)}
		man, err := s.readVerifiedManifest(o.entry.manifestUUID, o.entry.manifestSHA256)
		if err != nil {
			continue
		}
		for _, c := range man.Chunks {
			add(root, c.SHA256)
		}
	}
	for _, up := range s.snapshotUploads() {
		for _, p := range up.parts {
			root := rootRef{"multipart", fmt.Sprintf("%s/part%d", up.uploadID, p.partNumber)}
			for _, c := range p.chunks {
				add(root, c.SHA256)
			}
		}
	}
	validSnaps, _ := s.scanSnapshots()
	for _, snap := range validSnaps {
		for _, se := range snap.Entries {
			root := rootRef{"snapshot", snap.SnapshotID + ":" + se.Key}
			sum, err := decodeHexSHA256(se.ManifestSHA256)
			if err != nil {
				continue
			}
			man, err := s.readVerifiedManifest(se.ManifestUUID, sum)
			if err != nil {
				continue
			}
			for _, c := range man.Chunks {
				add(root, c.SHA256)
			}
		}
	}
	return membership, nil
}
func (srv *Server) ma22StockReach(w http.ResponseWriter, r *http.Request) {
	bucket := r.URL.Query().Get("bucket")
	key := r.URL.Query().Get("key")
	if bucket == "" || key == "" {
		writeSyncError(w, http.StatusBadRequest, "InvalidArgument", "bucket and key query parameters are required")
		return
	}
	entry, man, err := srv.store.HeadObject(bucket, key)
	if err != nil {
		switch {
		case errors.Is(err, errNoSuchBucket):
			writeSyncError(w, http.StatusNotFound, "NoSuchBucket", "the specified bucket does not exist")
		case errors.Is(err, errNoSuchKey):
			writeSyncError(w, http.StatusNotFound, "NoSuchKey", "the specified key does not exist")
		default:
			writeSyncError(w, http.StatusInternalServerError, "InternalError", err.Error())
		}
		return
	}

	membership, err := srv.store.ma22StockRoots()
	if err != nil {
		writeSyncError(w, http.StatusInternalServerError, "InternalError", err.Error())
		return
	}
	currentRoot := rootRef{"current", bucket + "/" + key}

	seen := make(map[string]bool, len(man.Chunks))
	chunks := make([]chunkReachabilityInfo, 0, len(man.Chunks))
	for _, c := range man.Chunks {
		if seen[c.SHA256] {
			continue
		}
		seen[c.SHA256] = true
		roots := membership[c.SHA256]
		elsewhere := false
		for root := range roots {
			if root != currentRoot {
				elsewhere = true
				break
			}
		}
		chunks = append(chunks, chunkReachabilityInfo{
			SHA256: c.SHA256, Length: c.Length, RootCount: len(roots), ReachableElsewhere: elsewhere,
		})
	}

	writeSyncJSON(w, http.StatusOK, reachabilityQueryResponse{
		Protocol: zeros3SyncProtocolVersion, CDC: zeros3SyncCDCFormat, Hash: zeros3SyncHashAlgorithm,
		Bucket: bucket, Key: key, VersionID: entry.manifestUUID,
		Chunks: chunks,
	})
}
func ma22StockScan(path string) (chunks []syncLocalChunk, total int64, err error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, 0, err
	}
	defer f.Close()
	c := newCDCChunker(f)
	var offset int64
	for {
		chunk, err := c.next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, 0, err
		}
		sum := sha256.Sum256(chunk)
		chunks = append(chunks, syncLocalChunk{SHA256: hex.EncodeToString(sum[:]), Length: int64(len(chunk)), Offset: offset})
		offset += int64(len(chunk))
	}
	return chunks, offset, nil
}
func ma22StockPeer(resp *http.Response, limit int64) ([]byte, error) {
	if resp.ContentLength > limit {
		return nil, fmt.Errorf("%w (%d > %d bytes)", errPeerResponseTooLarge, resp.ContentLength, limit)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("%w (%d bytes)", errPeerResponseTooLarge, limit)
	}
	return data, nil
}
func ma22StockSnapshot(id string, d snapshotDescriptorV1, fi os.FileInfo) (*snapshotIndex, error) {
	ix := &snapshotIndex{id: id, bucket: d.SourceBucket, keys: make([]string, len(d.Entries)),
		mans: make([]string, len(d.Entries)), sums: make([][32]byte, len(d.Entries)), file: fi}
	// Two string headers, one digest and one 36-byte UUID (a 48-byte
	// allocation) per entry, plus the key bytes.
	ix.cost = int64(len(d.Entries)) * (16 + 16 + 32 + 48)
	for i, e := range d.Entries {
		sum, err := decodeHexSHA256(e.ManifestSHA256)
		if err != nil {
			return nil, fmt.Errorf("%w: entry %q has a malformed manifest_sha256", errSnapshotCorrupt, e.Key)
		}
		ix.keys[i], ix.mans[i], ix.sums[i] = e.Key, e.ManifestUUID, sum
		ix.cost += int64(len(e.Key))
	}
	return ix, nil
}
func (srv *Server) ma22StockNeg(w http.ResponseWriter, body []byte) {
	if int64(len(body)) > maxSyncBatchBytes {
		writeSyncError(w, http.StatusBadRequest, "RequestTooLarge", fmt.Sprintf("negotiate request exceeds max_batch_bytes (%d)", maxSyncBatchBytes))
		return
	}
	var req syncNegotiateRequest
	if err := json.Unmarshal(body, &req); err != nil {
		writeSyncError(w, http.StatusBadRequest, "MalformedRequest", "invalid JSON body")
		return
	}
	if err := validateSyncProtocolFields(req.Protocol, req.CDC, req.Hash); err != nil {
		writeSyncError(w, http.StatusNotImplemented, "UnsupportedProtocol", err.Error())
		return
	}
	if len(req.Chunks) > maxSyncBatchDescriptors {
		writeSyncError(w, http.StatusBadRequest, "BatchTooLarge", fmt.Sprintf("batch exceeds max_hashes_per_batch (%d)", maxSyncBatchDescriptors))
		return
	}

	seen := make(map[string]bool, len(req.Chunks))
	missing := make([]string, 0)
	for _, d := range req.Chunks {
		sum, norm, err := normalizedSyncDigest(d.SHA256, d.Length)
		if err != nil {
			writeSyncError(w, http.StatusBadRequest, "InvalidArgument", err.Error())
			return
		}
		// A digest repeated within one batch (the same chunk occurring
		// more than once in the file, or the client simply re-listing it)
		// is reported at most once -- the response is a set, not a
		// parallel echo of every request occurrence.
		if seen[norm] {
			continue
		}
		seen[norm] = true
		srv.store.mpin(sum) // "present" holds for the rest of a running maintenance pass
		if _, err := srv.store.casStat(sum); err != nil && !srv.store.authHasVirtualChunk(sum) {
			missing = append(missing, norm)
		}
	}
	writeSyncJSON(w, http.StatusOK, syncNegotiateResponse{Missing: missing})
}
