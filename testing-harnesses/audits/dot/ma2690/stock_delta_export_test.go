package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
)

func (s *Store) ma2690StockExportDeltaMode(baseID, targetID string, w io.Writer, compress, changesOnly bool) (BundleStats, error) {
	tp, err := s.planBundleSnapshot(targetID)
	if err != nil {
		return BundleStats{}, err
	}
	bp := tp
	if baseID != targetID {
		if bp, err = s.planBundleSnapshot(baseID); err != nil {
			return BundleStats{}, fmt.Errorf("base snapshot %s: %w", baseID, err)
		}
	}
	baseSHA := sha256.Sum256(bp.frame)
	cnt, err := deltaCount(tp.plan, bp.plan)
	if err != nil {
		return BundleStats{}, err
	}

	st := bundleDescriptorStats(tp.d, len(tp.refs))
	st.Status, st.ChunkOccurrences, st.UniqueChunks, st.UniqueLogicalBytes = "exported", tp.occurrences, int64(len(tp.plan)), tp.uniqueBytes
	st.BaseSnapshotID, st.BaseDescriptorSHA256 = baseID, hex.EncodeToString(baseSHA[:])
	st.BaseReusedChunks, st.BaseReusedLogicalBytes = cnt.refChunks, cnt.refBytes
	st.PayloadChunks, st.PayloadLogicalBytes = cnt.payloadChunks, cnt.payloadBytes
	version, frame, refs := uint16(deltaFormatVersion), tp.frame, tp.refs
	if changesOnly {
		version = deltaChangesVersion
		patch := buildSnapshotDelta(bp, tp)
		st.ChangedKeys = len(patch.Edits)
		frame, err = json.Marshal(patch)
		if err != nil || len(frame) > maxBundleDescriptor {
			return BundleStats{}, bundleErr("snapshot edit record exceeds the format limit")
		}
		refs, _, err = deltaManifestDiff(tp.refs, bp.refs)
		if err != nil {
			return BundleStats{}, err
		}
		st.TransferredManifests = len(refs)
	}

	hw := &bundleHashWriter{w: w, h: sha256.New()}
	hdr := make([]byte, deltaHeaderSize)
	copy(hdr, deltaMagic)
	binary.BigEndian.PutUint16(hdr[8:], version)
	binary.BigEndian.PutUint32(hdr[12:], uint32(len(frame)))
	binary.BigEndian.PutUint32(hdr[16:], uint32(len(refs)))
	binary.BigEndian.PutUint64(hdr[20:], uint64(len(tp.plan)))
	binary.BigEndian.PutUint64(hdr[28:], uint64(tp.uniqueBytes))
	binary.BigEndian.PutUint64(hdr[36:], uint64(cnt.payloadChunks))
	binary.BigEndian.PutUint64(hdr[44:], uint64(cnt.payloadBytes))
	copy(hdr[52:], baseID)
	copy(hdr[88:], baseSHA[:])
	if _, err := hw.Write(hdr); err != nil {
		return BundleStats{}, err
	}
	if _, err := hw.Write(frame); err != nil {
		return BundleStats{}, err
	}
	if err := s.writeBundleManifestRecords(hw, refs); err != nil {
		return BundleStats{}, err
	}
	inBase := make([]bool, len(tp.plan))
	k := 0
	if err := deltaClassify(tp.plan, bp.plan, func(_ bundleChunkDesc, in bool) error { inBase[k] = in; k++; return nil }); err != nil {
		return BundleStats{}, err
	}
	rec := make([]byte, bundleChunkHdr)
	err = s.codeBundleChunks(tp.plan, func(i int) bool { return !inBase[i] }, compress, func(i int, c *bundleCodedChunk) error {
		if c == nil {
			if changesOnly {
				return nil
			}
			return writeBundleChunkRecord(hw, rec, tp.plan[i], nil, deltaCodecBaseRef)
		}
		if err := writeBundleChunkRecord(hw, rec, tp.plan[i], c.payload, c.codec); err != nil {
			return err
		}
		st.StoredPayloadBytes += int64(len(c.payload))
		if c.codec == bundleCodecDeflate {
			st.CompressedRecords++
		} else {
			st.RawRecords++
		}
		return nil
	})
	if err != nil {
		return BundleStats{}, err
	}
	foot := make([]byte, deltaFooterSize)
	copy(foot, deltaFooterMagic)
	binary.BigEndian.PutUint64(foot[8:], uint64(st.StoredPayloadBytes))
	binary.BigEndian.PutUint64(foot[16:], uint64(st.RawRecords))
	binary.BigEndian.PutUint64(foot[24:], uint64(st.CompressedRecords))
	binary.BigEndian.PutUint64(foot[32:], uint64(cnt.refChunks))
	if _, err := hw.Write(foot); err != nil {
		return BundleStats{}, err
	}
	if _, err := w.Write(hw.h.Sum(nil)); err != nil {
		return BundleStats{}, err
	}
	st.BundleBytes = hw.n + sha256.Size
	st.finishDelta()
	st.FormatVersion = int(version)
	return st, nil
}
