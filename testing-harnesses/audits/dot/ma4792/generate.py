"""Exact current-owner test-only live delete digest differential."""
from pathlib import Path
import sys
a, b = map(Path, sys.argv[1:])
s = a.read_text()
def once(a, b):
    global s
    assert s.count(a) == 1, a
    s = s.replace(a, b)
def edit_fn(name, fn):
    global s
    start = s.index("func " + name)
    end = s.index("\nfunc ", start+5)
    s = s[:start] + fn(s[start:end]) + s[end:]
i = s.index("func appendJournalBinArchived(")
j = s.index("\nfunc readJournalBinArchived(", i)
part = s[i:j]
old = """\tif prev.ArchivedAt.Location() != time.UTC || prev.ArchivedAt.Year() < 0 || prev.ArchivedAt.Year() > 9999 {
\t\treturn nil
\t}
\toldDigest, err := decodeHexSHA256(prev.ManifestSHA256)
\tif err != nil {
\t\treturn nil
\t}
\tb = appendJournalBinRoot(b, prev.ManifestUUID, prev.VersionID, prev.ETag, prev.ContentType, prev.Size, oldDigest, v2)"""
new = """\toldDigest, err := decodeHexSHA256(prev.ManifestSHA256)
\tif err != nil {
\t\treturn nil
\t}
\treturn appendJournalBinArchivedRawMA4792(b, prev, oldDigest, v2)
}

func appendJournalBinArchivedRawMA4792(b []byte, prev *journalArchivedVersionPayload, sum [32]byte, v2 bool) []byte {
\tif prev.ArchivedAt.Location() != time.UTC || prev.ArchivedAt.Year() < 0 || prev.ArchivedAt.Year() > 9999 {
\t\treturn nil
\t}
\tb = appendJournalBinRoot(b, prev.ManifestUUID, prev.VersionID, prev.ETag, prev.ContentType, prev.Size, sum, v2)"""
assert part.count(old)==1
s = s[:i] + part.replace(old,new) + s[j:]
# Preserve stock validation and isolate the raw entry point to live DELETE.
once(
    "\treturn appendJournalBinArchived(b, &p.Archived, true)\n}",
    """	return appendJournalBinArchived(b, &p.Archived, true)
}

func journalBinDeleteRawMA4792(p journalDeleteObjectPayloadV2, sum [32]byte) []byte {
	if p.Bucket == "" || p.Key == "" || !utf8.ValidString(p.Bucket) || !utf8.ValidString(p.Key) ||
		p.Archived.Reason != historyReasonDeleted {
		return nil
	}
	b := appendManifestString([]byte(journalBinDelete), p.Bucket)
	b = appendManifestString(b, p.Key)
	return appendJournalBinArchivedRawMA4792(b, &p.Archived, sum, true)
}

func (s *Store) marshalJournalDeleteRawMA4792(p journalDeleteObjectPayloadV2, sum [32]byte) ([]byte, error) {
	if s.writeCompact2 {
		if b := journalBinDeleteRawMA4792(p, sum); b != nil && len(b) <= maxJournalPayload {
			if err := s.ensureFeature(journalCompact2Feature); err != nil {
				return nil, err
			}
			return b, nil
		}
	}
	p.Archived.ManifestSHA256 = hex.EncodeToString(sum[:])
	return json.Marshal(p)
}""")
once(
    "func archivedVersionPayload(cur *objectEntry, reason string) *journalArchivedVersionPayload {\n\tif cur == nil {",
    """func archivedVersionPayload(cur *objectEntry, reason string) *journalArchivedVersionPayload {
	p := archivedVersionNoHexMA4792(cur, reason)
	if p != nil {
		p.ManifestSHA256 = hex.EncodeToString(cur.manifestSHA256[:])
	}
	return p
}

func archivedVersionNoHexMA4792(cur *objectEntry, reason string) *journalArchivedVersionPayload {
	if cur == nil {""")
def from_arch(src):
    q = "\t\tManifestSHA256: hex.EncodeToString(cur.manifestSHA256[:]),\n"
    assert src.count(q) == 1
    return src.replace(q, "")
edit_fn("archivedVersionNoHexMA4792(", from_arch)
def group(src):
    q = "\t\t\tvar prev *journalArchivedVersionPayload"
    assert src.count(q) == 1
    src = src.replace(q, q+"\n\t\t\trawDelete := liveDeleteRawMA4792 && r.deleteRoot && s.writeCompact2")
    q = "\t\t\t\tprev = archivedVersionPayload(cur, reason)"
    assert src.count(q) == 1
    src = src.replace(q, """				if rawDelete {
					prev = archivedVersionNoHexMA4792(cur, reason)
				} else {
					prev = archivedVersionPayload(cur, reason)
				}""")
    q = "\t\t\thist, err := s.histPrepare(r.bucket, r.key, prev, prior, seen)"
    assert src.count(q) == 1
    src = src.replace(q, """			var hist *histPending
			var err error
			if rawDelete {
				hist, err = s.histPrepareCK(ck, prev, cur.manifestSHA256, prior, seen)
			} else {
				hist, err = s.histPrepare(r.bucket, r.key, prev, prior, seen)
			}""")
    q = "\t\t\t\tpayload, err := s.marshalJournalDelete(journalDeleteObjectPayloadV2{Bucket: r.bucket, Key: r.key, Archived: *prev})"
    assert src.count(q) == 1
    src = src.replace(q, """				p := journalDeleteObjectPayloadV2{Bucket: r.bucket, Key: r.key, Archived: *prev}
				var payload []byte
				if rawDelete {
					payload, err = s.marshalJournalDeleteRawMA4792(p, cur.manifestSHA256)
				} else {
					payload, err = s.marshalJournalDelete(p)
				}""")
    return src
edit_fn("(s *Store) runRootCommits(", group)
s += "\nvar liveDeleteRawMA4792 bool\n"
b.write_text(s)
