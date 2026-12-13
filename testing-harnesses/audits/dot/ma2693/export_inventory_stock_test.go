package main

import (
	"encoding/binary"
	"io"
)

func (s *Store) ma2693OldPlan(d snapshotDescriptorV1, frame []byte) (bundleSnapshotPlan, error) {
	sp := bundleSnapshotPlan{d: d, frame: frame}
	var err error
	if len(sp.frame) > maxBundleDescriptor {
		return sp, bundleErr("snapshot descriptor of %d bytes is too large for a bundle", len(sp.frame))
	}
	if sp.refs, err = bundleManifestRefs(sp.d); err != nil {
		return sp, err
	}
	for _, r := range sp.refs {
		_, m, err := s.readBundleManifest(r)
		if err != nil {
			return sp, err
		}
		if sp.plan, err = appendManifestChunks(sp.plan, m); err != nil {
			return sp, err
		}
	}
	sp.occurrences = int64(len(sp.plan))
	if sp.plan, err = planBundleChunks(sp.plan); err != nil {
		return sp, err
	}
	for _, c := range sp.plan {
		sp.uniqueBytes += int64(c.length)
	}
	return sp, nil
}

func (s *Store) ma2693OldEmit(w io.Writer, refs []bundleManifestRef) error {
	for _, r := range refs {
		data, _, err := s.readBundleManifest(r)
		if err != nil {
			return err
		}
		rec := make([]byte, bundleManifestHdr)
		copy(rec, r.uuid)
		copy(rec[36:], r.sha[:])
		binary.BigEndian.PutUint32(rec[68:], uint32(len(data)))
		if _, err := w.Write(rec); err != nil {
			return err
		}
		if _, err := w.Write(data); err != nil {
			return err
		}
	}
	return nil
}
