package main

import (
	"bufio"
	"cmp"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"slices"
	"time"
)

type ReplicaProof struct {
	Generation uint64    `json:"generation"`
	Commitment string    `json:"commitment"`
	At         time.Time `json:"at"`
	Since      uint64    `json:"since,omitempty"` // 0: everything was read; else what this older capture does not have
	// OldestRead is when the oldest of the reads that this proof stands on ended: its own, and by way of Since those of
	// earlier proofs. Absent: Since had no proof.
	OldestRead time.Time `json:"oldest_read,omitzero"`
	Chunks     int64     `json:"chunks"`
	Bytes      int64     `json:"bytes"`
}

// replicaRecord is the file of a client that keeps a replica.
type replicaRecord struct {
	Format  string         `json:"format"`
	Version int            `json:"version"`
	Series  string         `json:"series"`
	Source  string         `json:"source_store,omitempty"` // the last one an update came from
	Replica string         `json:"replica_store"`          // the proofs are about this store
	Proofs  []ReplicaProof `json:"proofs"`                 // oldest first; one per capture
}

func (r *replicaRecord) write(path string) error {
	if path == "" {
		return nil
	}
	b, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	if err := writeFileDurable(filepath.Dir(path), path, append(b, '\n')); err != nil {
		return err
	}
	return syncDir(filepath.Dir(path))
}

func syncDir(dir string) error {
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer d.Close()
	return d.Sync()
}

// writeFileDurable writes data to a new immutable file at finalPath by
// staging it in tmpDir, fsyncing the staged file, then renaming it into
// place. The rename is used only as a publication mechanism for
// content-addressed/immutable files (chunks, manifests, FORMAT.json) --
// never as the authoritative visibility mechanism for the mutable
// bucket/key namespace, which is owned exclusively by the journal.
func writeFileDurable(tmpDir, finalPath string, data []byte) error {
	tmp, err := os.CreateTemp(tmpDir, "zs3-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpName)
		return err
	}
	if err := os.Rename(tmpName, finalPath); err != nil {
		os.Remove(tmpName)
		return err
	}
	return nil
}

type BundleStats struct {
	Status               string  `json:"status"` // "exported", "parsed" or "verified"
	FormatVersion        int     `json:"format_version"`
	SnapshotID           string  `json:"snapshot_id"`
	CreatedAt            string  `json:"created_at"`
	SourceBucket         string  `json:"source_bucket"`
	SourcePrefix         string  `json:"source_prefix"`
	Objects              int     `json:"objects"`
	Manifests            int     `json:"manifests"`
	ChunkOccurrences     int64   `json:"chunk_occurrences"`
	UniqueChunks         int64   `json:"unique_chunks"`
	SnapshotLogicalBytes int64   `json:"snapshot_logical_bytes"`
	UniqueLogicalBytes   int64   `json:"unique_logical_bytes"`
	DedupedBytes         int64   `json:"deduplicated_bytes"`
	RawRecords           int64   `json:"raw_records"`
	CompressedRecords    int64   `json:"compressed_records"`
	StoredPayloadBytes   int64   `json:"stored_payload_bytes"`
	BundleBytes          int64   `json:"bundle_bytes"`
	DedupRatio           float64 `json:"dedup_ratio"`       // snapshot logical / unique logical
	CompressionRatio     float64 `json:"compression_ratio"` // unique logical / stored payload (delta: payload logical / stored)

	// Delta bundles only (zero and omitted for a full bundle). Unique chunks
	// and bytes above then describe the whole target snapshot.
	Kind                     string  `json:"kind,omitempty"` // "full" or "delta"
	BaseSnapshotID           string  `json:"base_snapshot_id,omitempty"`
	BaseDescriptorSHA256     string  `json:"base_descriptor_sha256,omitempty"`
	TransferredManifests     int     `json:"transferred_manifests,omitempty"`
	ChangedKeys              int     `json:"changed_keys,omitempty"`
	TargetUniqueChunks       int64   `json:"target_unique_chunks,omitempty"`
	TargetUniqueLogicalBytes int64   `json:"target_unique_logical_bytes,omitempty"`
	BaseReusedChunks         int64   `json:"base_reused_chunks,omitempty"`
	BaseReusedLogicalBytes   int64   `json:"base_reused_logical_bytes,omitempty"`
	PayloadChunks            int64   `json:"payload_chunks,omitempty"`
	PayloadLogicalBytes      int64   `json:"payload_logical_bytes,omitempty"`
	BaseReuseRatio           float64 `json:"base_reuse_ratio,omitempty"` // base-reused logical / target unique logical
	PayloadFraction          float64 `json:"payload_fraction,omitempty"` // payload logical / target unique logical
}

func writeBundleAtomic(out, tmpPattern string, write func(io.Writer) (BundleStats, error)) (st BundleStats, err error) {
	dir := filepath.Dir(out)
	tmp, err := os.CreateTemp(dir, tmpPattern)
	if err != nil {
		return BundleStats{}, err
	}
	defer func() {
		if err != nil {
			tmp.Close()
			os.Remove(tmp.Name())
		}
	}()
	bw := bufio.NewWriterSize(tmp, 1<<20)
	if st, err = write(bw); err != nil {
		return BundleStats{}, err
	}
	if err = bw.Flush(); err != nil {
		return BundleStats{}, err
	}
	if err = tmp.Sync(); err != nil {
		return BundleStats{}, err
	}
	if err = tmp.Close(); err != nil {
		return BundleStats{}, err
	}
	if err = os.Rename(tmp.Name(), out); err != nil {
		return BundleStats{}, err
	}
	if err = syncDir(dir); err != nil {
		return BundleStats{}, err
	}
	return st, nil
}
func (r *replicaRecord) add(p *ReplicaProof) {
	if p.OldestRead = p.At; p.Since > 0 {
		p.OldestRead = time.Time{}
		if i := slices.IndexFunc(r.Proofs, func(x ReplicaProof) bool { return x.Generation == p.Since }); i >= 0 {
			p.OldestRead = r.Proofs[i].OldestRead
		}
	}
	r.Proofs = slices.DeleteFunc(r.Proofs, func(x ReplicaProof) bool { return x.Generation == p.Generation })
	r.Proofs = append(r.Proofs, *p)
	slices.SortStableFunc(r.Proofs, func(a, b ReplicaProof) int { return cmp.Compare(a.Generation, b.Generation) })
}
