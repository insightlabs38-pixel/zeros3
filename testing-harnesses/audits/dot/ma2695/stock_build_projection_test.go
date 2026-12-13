package main

import (
	"strings"
	"unicode/utf8"
)

func (s *Store) ma2695OldBuildProjection(scope projectionScope) (*projectionTree, error) {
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
