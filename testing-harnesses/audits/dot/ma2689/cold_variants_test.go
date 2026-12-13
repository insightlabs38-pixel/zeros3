package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"strings"
	"unicode/utf8"
)

type ma2689Entry struct {
	key, uuid string
	sha       [32]byte
}

func (s *Store) ma2689Capture(bucket, prefix string) ([]ma2689Entry, error) {
	listPrefix := prefix
	if listPrefix != "" {
		listPrefix += "/"
	}
	lo := nsKey(bucket, listPrefix)
	s.mu.Lock()
	if _, ok := s.buckets[bucket]; !ok {
		s.mu.Unlock()
		return nil, errNoSuchBucket
	}
	v, release, err := s.nsObjectView(lo)
	s.mu.Unlock()
	if err != nil {
		return nil, err
	}
	defer release()
	var entries []ma2689Entry
	for v.next() && bytes.HasPrefix(v.key, []byte(lo)) {
		e, err := v.value()
		if err != nil {
			return nil, s.nsFailed(err)
		}
		entries = append(entries, ma2689Entry{
			key: string(v.key[len(bucket)+1:]), uuid: e.manifestUUID, sha: e.manifestSHA256,
		})
	}
	return entries, s.nsFailed(v.err)
}

func ma2689_projectionIdentity(id syncIdentity) ([32]byte, error) {
	if !id.known || id.size < 0 {
		return [32]byte{}, errProjectionUnavailable
	}
	var local [256]byte
	b := append(local[:0], "zeros3/projection/content/v1\x00"...)
	b = append(b, id.sha[:]...)
	b = binary.AppendUvarint(b, uint64(id.size))
	b = appendManifestString(b, id.contentType)
	b = binary.AppendUvarint(b, uint64(len(id.metadata)))
	for _, item := range id.metadata {
		b = appendManifestString(b, item.Key)
		b = appendManifestString(b, item.Value)
	}
	return sha256.Sum256(b), nil
}

func ma2689_projectionEntryDigest(boundary [32]byte, key string, sum [32]byte) [32]byte {
	var local [256]byte
	buf := append(local[:0], "zeros3/projection/entry/v1\x00"...)
	buf = append(buf, boundary[:]...)
	buf = appendManifestString(buf, key)
	return sha256.Sum256(append(buf, sum[:]...))
}

func (s *Store) ma2689Scratch(scope projectionScope) (*projectionTree, error) {
	entries, err := s.captureSnapshotEntries(scope.bucket, scope.prefix)
	if err != nil {
		return nil, err
	}
	if len(entries) > namespaceProjectionRows {
		return nil, errProjectionUnavailable
	}
	rows := make([]projectionRow, 0, len(entries))
	prefix := scope.fullPrefix()
	for _, entry := range entries {
		key := strings.TrimPrefix(entry.Key, prefix)
		if !utf8.ValidString(key) {
			return nil, errProjectionUnavailable
		}
		sum, err := decodeHexSHA256(entry.ManifestSHA256)
		if err != nil {
			return nil, err
		}
		m, err := s.readVerifiedManifest(entry.ManifestUUID, sum)
		if err != nil {
			return nil, err
		}
		id, err := ma2689_projectionIdentity(manifestIdentity(&m))
		if err != nil {
			return nil, err
		}
		obj, err := s.lookupObject(scope.bucket, entry.Key)
		if err != nil || obj.manifestSHA256 != sum || obj.manifestUUID != entry.ManifestUUID {
			return nil, errProjectionStale
		}
		digest := ma2689_projectionEntryDigest(scope.boundary, key, id)
		row := projectionRow{key: key, sum: id, hint: binary.BigEndian.Uint32(digest[:4])}
		row.guard = projectionRootGuard(obj)
		rows = append(rows, row)
	}
	return newProjectionTree(scope.boundary, rows)
}

func (s *Store) ma2689Typed(scope projectionScope) (*projectionTree, error) {
	entries, err := s.ma2689Capture(scope.bucket, scope.prefix)
	if err != nil {
		return nil, err
	}
	if len(entries) > namespaceProjectionRows {
		return nil, errProjectionUnavailable
	}
	rows := make([]projectionRow, 0, len(entries))
	prefix := scope.fullPrefix()
	for _, entry := range entries {
		key := strings.TrimPrefix(entry.key, prefix)
		if !utf8.ValidString(key) {
			return nil, errProjectionUnavailable
		}
		sum := entry.sha
		m, err := s.readVerifiedManifest(entry.uuid, sum)
		if err != nil {
			return nil, err
		}
		id, err := projectionIdentity(manifestIdentity(&m))
		if err != nil {
			return nil, err
		}
		obj, err := s.lookupObject(scope.bucket, entry.key)
		if err != nil || obj.manifestSHA256 != sum || obj.manifestUUID != entry.uuid {
			return nil, errProjectionStale
		}
		row := newProjectionRow(scope.boundary, key, id)
		row.guard = projectionRootGuard(obj)
		rows = append(rows, row)
	}
	return newProjectionTree(scope.boundary, rows)
}

func (s *Store) ma2689Meta(scope projectionScope) (*projectionTree, error) {
	entries, err := s.captureSnapshotEntries(scope.bucket, scope.prefix)
	if err != nil {
		return nil, err
	}
	if len(entries) > namespaceProjectionRows {
		return nil, errProjectionUnavailable
	}
	rows := make([]projectionRow, 0, len(entries))
	prefix := scope.fullPrefix()
	var handles packHandles
	defer handles.close()
	for _, entry := range entries {
		key := strings.TrimPrefix(entry.Key, prefix)
		if !utf8.ValidString(key) {
			return nil, errProjectionUnavailable
		}
		sum, err := decodeHexSHA256(entry.ManifestSHA256)
		if err != nil {
			return nil, err
		}
		m, err := s.readVerifiedManifestH(entry.ManifestUUID, sum, &handles, false)
		if err != nil {
			return nil, err
		}
		id, err := projectionIdentity(manifestIdentity(&m))
		if err != nil {
			return nil, err
		}
		obj, err := s.lookupObject(scope.bucket, entry.Key)
		if err != nil || obj.manifestSHA256 != sum || obj.manifestUUID != entry.ManifestUUID {
			return nil, errProjectionStale
		}
		row := newProjectionRow(scope.boundary, key, id)
		row.guard = projectionRootGuard(obj)
		rows = append(rows, row)
	}
	return newProjectionTree(scope.boundary, rows)
}

func (s *Store) ma2689Combined(scope projectionScope) (*projectionTree, error) {
	entries, err := s.ma2689Capture(scope.bucket, scope.prefix)
	if err != nil {
		return nil, err
	}
	if len(entries) > namespaceProjectionRows {
		return nil, errProjectionUnavailable
	}
	rows := make([]projectionRow, 0, len(entries))
	prefix := scope.fullPrefix()
	var handles packHandles
	defer handles.close()
	for _, entry := range entries {
		key := strings.TrimPrefix(entry.key, prefix)
		if !utf8.ValidString(key) {
			return nil, errProjectionUnavailable
		}
		sum := entry.sha
		m, err := s.readVerifiedManifestH(entry.uuid, sum, &handles, false)
		if err != nil {
			return nil, err
		}
		id, err := ma2689_projectionIdentity(manifestIdentity(&m))
		if err != nil {
			return nil, err
		}
		obj, err := s.lookupObject(scope.bucket, entry.key)
		if err != nil || obj.manifestSHA256 != sum || obj.manifestUUID != entry.uuid {
			return nil, errProjectionStale
		}
		digest := ma2689_projectionEntryDigest(scope.boundary, key, id)
		row := projectionRow{key: key, sum: id, hint: binary.BigEndian.Uint32(digest[:4])}
		row.guard = projectionRootGuard(obj)
		rows = append(rows, row)
	}
	return newProjectionTree(scope.boundary, rows)
}
