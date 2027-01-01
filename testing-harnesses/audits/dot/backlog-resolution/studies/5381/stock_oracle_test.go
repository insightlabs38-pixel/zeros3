package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"time"
)

func parseRecordsRootLegacy5381(b []byte) (*RecordsRoot, error) {
	bad := func(why string) (*RecordsRoot, error) { return nil, fmt.Errorf("%w: %s", errRecordsRoot, why) }
	le := binary.LittleEndian
	if len(b) < recRootFixed || len(b) > recRootFixed+recTypedFixed+recMaxNote || string(b[:8]) != recRootMagic {
		return bad("header")
	}
	if crc32.Checksum(b[:len(b)-4], castagnoliTable) != le.Uint32(b[len(b)-4:]) {
		return bad("checksum")
	}
	version := le.Uint16(b[8:])
	if version < recRootVersion || version > recRootVersion+2 || version != recRootVersion && len(b) < recRootFixed+recTypedFixed {
		return bad(fmt.Sprintf("version %d (this build reads %d to %d)", version, recRootVersion, recRootVersion+2))
	}
	p := b[16 : len(b)-4]
	take := func(n int) []byte { x := p[:n]; p = p[n:]; return x }
	u64 := func() uint64 { return le.Uint64(take(8)) }
	id := func(u []byte) string { return string(nsAppendUUID(nil, u)) }
	r := &RecordsRoot{ID: id(take(16)), Gen: u64()}
	r.Created = time.Unix(0, int64(u64())).UTC()
	r.ParentGen = u64()
	copy(r.Parent[:], take(32))
	if o := take(16); [16]byte(o) != ([16]byte{}) {
		r.OriginID = id(o)
	}
	r.OriginGen = u64()
	copy(r.Origin[:], take(32))
	r.Records, r.KeyBytes, r.ValueBytes = int64(u64()), int64(u64()), int64(u64())
	copy(r.tree.sum[:], take(32))
	r.tree.n, r.tree.level = le.Uint32(take(4)), take(1)[0]
	if version != recRootVersion {
		r.Vectors = version == recRootVersion+2
		r.Schema = le.Uint32(take(4))
		copy(r.SchemaHash[:], take(32))
		r.Rows = int64(u64())
		if r.Schema == 0 || r.Schema > typedMaxSchemas || r.Rows < 0 || r.Rows > r.Records-int64(r.Schema) {
			return bad("schema")
		}
	}
	if n := int(le.Uint16(take(2))); n != len(p) {
		return bad("note")
	}
	r.Note = string(p)
	switch {
	case !validSnapshotUUID(r.ID) || r.Gen == 0:
		return bad("identity")
	case r.ParentGen >= r.Gen, (r.ParentGen == 0) != (r.Parent == [32]byte{}), (r.OriginID == "") != (r.OriginGen == 0),
		r.OriginID != "" && !validSnapshotUUID(r.OriginID):
		return bad("lineage")
	case r.tree.n == 0 && r.tree != (volRef{}), r.tree.n > cdcMaxChunkSize, r.tree.level > ftMaxLevel, r.tree.n > 0 && r.tree.n <= ftNodeHeader:
		return bad("tree reference")
	case r.Records < 0 || r.KeyBytes < 0 || r.ValueBytes < 0, (r.Records == 0) != (r.tree.n == 0), r.KeyBytes < r.Records:
		return bad("counts")
	}
	raw := bytes.Clone(b)
	if r.seal(); !bytes.Equal(raw, r.raw) {
		return bad("not canonical")
	}
	return r, nil
}

func oldUnknownFeature5381(f storeFormat) string {
	for _, x := range f.Features {
		if x != authZN7Feature && x != authHardFeature && x != authIQ3Feature && x != authStreamFeature && x != authZW2Feature && x != authXD2Feature && x != authXD3Feature && x != authXD4Feature && x != authXD5Feature && x != authJointFeature && x != authStackFeature && x != packStaticFeature && x != packNumFeature && x != packTableFeature && x != packCodeFeature && x != authZW3Feature && x != authSeekFeature && x != authReachFeature && x != authCanonFeature && x != packBlockedFeature && x != packPresetFeature && x != packRefFeature && x != packRef2Feature && x != packRef3Feature && x != packJoinFeature && x != packNativeFeature && x != nativeDictFeature && x != journalGroupFeature && x != agFeature && x != authExeFeature && x != spliceFeature && x != bitPatchFeature && x != deflateTranslateFeature && x != deflateTranslateRelativeFeature && x != zipSeekFeature && x != dfxFeature && x != authExePclnFeature && x != authManagedFeature && x != parquetExtFeature && x != sourceFeature && x != manifestBinFeature && x != manifestCompactFeature && x != journalBinFeature && x != journalSealFeature && x != journalCompactFeature && x != journalCompact2Feature && x != journalPartPagesFeature && x != multipartAdoptFeature && x != snapshotPagesFeature && x != remotePackFeature && x != remoteManagedFeature && x != packHeaderV2Feature && x != segHeaderV2Feature && x != packRootFeature && x != txnPubFeature && x != handoffFeature && x != volumeFeature && x != fileTreeFeature && x != ftWeaveFeature && x != volExtFeature && x != volNoteFeature && x != volLogFeature && x != journalFoldFeature && x != manifestPagesFeature && x != snapCatFeature && x != transactionFeature && x != rootTxnFeature && x != recTxnFeature && x != objectVersionsFeature && x != objectLifecycleFeature && x != lifecycleShiftFeature && x != ftMetaFeature && x != ftMergeFeature && x != recFeature && x != recTypedFeature && x != recVectorFeature {
			return x
		}
	}
	return ""
}
