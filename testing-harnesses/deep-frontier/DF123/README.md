# DF123: S3 request and control paths, cost and independent-client interoperability
Baseline research/next fe1f3f01 (DF121_DF122_INTEGRATED). Odd integrator; DF124 (CLI/server/client lifecycle).

## Cost map (pin, in-process signed requests, code/zeros3_df123_lab_test.go.txt, raw/panel-base.txt)
HEAD/GET/HEAD-304/HeadBucket/ListBuckets 4.3-5.7 us (SigV4 verify ~28%); presigned GET 7.9-11.7 us, 62 allocs
(query decoded three times); PUT/Copy/UploadPart/MPU create 90-400 us, fsync-bound; 412 paths 6-14 us before
ingest; ListParts/ListUploads already direct XML. Two consequential costs: DeleteObjects of 1000 keys 2.0-2.2 ms,
80% in reflective xml.Unmarshal; LIST 1000 rows 1.5-1.8 ms, 80% manifest creation-time reads, and concurrent LISTs
did not scale (list/100: 150 us at 1 CPU, 121 us at 4) because every row took and gave back pack descriptors
under the one packFDCache mutex (~99% of mutex delay).

## Changes (zeros3.go; no wire, auth, error, history or format change)
- LIST keeps its serving packHandles for the whole page and closes them once (also on the error path); a held
  descriptor the cache evicted (unlink/rename) is given back and re-got before the next read (packFD.dead is
  atomic), so a replaced pack is still never read through its old inode once the cache drops it.
- DeleteObjects reads the plain body shape directly (optional UTF-8 declaration, `<Delete>` with at most a default
  namespace, Quiet, Object with Key and VersionId, predefined and numeric character references). Anything else
  (comments, CDATA, CR, `]]>`, repeated or unknown members, attributes, self-closing tags, bad references or
  characters) falls back to xml.Unmarshal, so accepted values and refusals are encoding/xml's.
- Presign parameters decode without copies when there is no `%`; the X-Amz-Signature exclusion compares in place.

## Measured (interleaved base/cand, raw/ab-*.txt, raw/panel-ab-summary.txt)
| case | base | candidate |
|---|---|---|
| DeleteObjects 10 / 100 / 1000 keys | 31-38 / 211-234 / 1988-2237 us | 11-23 / 63-74 / 534-571 us |
| allocs (1000 keys) | 21076 | 5054 |
| parallel LIST 100 rows, 4 CPUs | 115-134 us | 97-109 us |
| presigned GET | 8.4-11.7 us, 62 allocs | 7.2-9.2 us, 33 allocs |
Other panel rows within A/A noise (0.86-1.17 both directions, rechecked where outside 0.9-1.1).

## Independent clients (local disposable store, synthetic credentials; raw/conformance-*.txt, raw/boto3-*.txt)
Core Client Profile v1 via code/panel.sh: AWS SDK Go v2 133/0, minio-go 129/0 (1 skip), AWS CLI 9/0,
restart 2/0, identical on base and candidate. code/boto3_panel.py (boto3/botocore 1.45.2): tricky keys,
paged and url-encoded LIST, presigned GET/PUT and tampered/repeated signatures, conditional 304/412, CopyObject
with special keys and copy-source-if-match, multipart list/abort/complete, DeleteObjects with versions, missing
keys, 300 quiet and 1001 refused: 12/0 on both. botocore and SDK Go v2 bodies take the direct parser (tested).

## Tests (zeros3_df123_test.go; normal and ZEROS3_G1_RETIRE_ALL=1)
Held descriptor eviction; LIST releases every descriptor and opens each pack at most once, also on a manifest
failure; DeleteObjects parser vs xml.Unmarshal on 200k generated and mutated bodies, 2000 xml.Marshal bodies and
client shapes, plus FuzzDF123DeleteObjectsParser (2 min, 1.13M execs, clean); query decoders vs the incumbent
parser. zeros3_df68_test.go's reference LIST closes its handles once per page like the handler.

## Integration (DF123 + DF124, raw/qualification.txt)
DF124_READY dbcaba76 merged into DF123_READY 909e8ee8 with no conflict (476742f7); Source map, Test map (DF124's
test edit had shifted entries 33-40) and rgProducerSource regenerated. validate.sh fast PASS 184 s. validate.sh
authority FAIL 950 s on one test, TestDF80Readahead/sequential overfetch: the known load flake, failing base and
candidate 12/72 each under heavy load (raw/readahead-load.txt); strict DF80 rerun passes, acknowledged prior-failure.

## Thin spots
Single 4-vCPU host, no PMU; LIST still scales poorly past 2 CPUs (pread syscalls, ~19% of CPU). End-to-end
throughput over sockets was not separately measured. rclone could not be downloaded here (proxy refused).
Beyond-mission ideas: IDEAS.md.
