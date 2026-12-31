# DF238: derivations (section 16zu2) and branch bases kept by retention

Pin: research/next b811b52a (DF232-235 integrated), engine blob 1baf52ab. Candidate: research/df238 (see DF238_READY commit).
Selected (STATE has the comparison): `zeros3 derive`, /_zeros3/v1/derive, discovery `derive` 1. A recipe (data: inputs are tree
generations or the objects below a prefix; steps `copy` or `unpack` tar, tar.gz, tar.bz2, gz, zip/whl/jar) makes a file tree.
Each selected file of a step is a unit keyed by operator version, parameters and the file's SHA-256. A derivation is a series of
captures (16zj): capture.json names the inputs and the output generation, derive.json the recipe, IDs and work, derive-units.jsonl
every unit's key, place and zip members' keys. A run starts from the last output: same key at the same place is kept, a key found in
any kept record is copied by naming chunks, zip members are reused by the SHA-256 of their compressed bytes, the rest is decoded;
uncompressed tar members and stored zip members name the input's chunks. Conflicts and unsafe or unknown members publish nothing.
`derive verify` decodes the recorded inputs again and compares every path, type, mode, owner, time, link, xattr and SHA-256.
Supplementary (DF208): `retain` keeps the newest common generation of a tree and every tree it took from or that took from it while
both exist (generation 1 of a fork stands in once the original is gone); a merge or sync moves the hold, so at most one per pair.

Lab (tag df238lab, code/HOLDOUT.md fixed before data; raw/lab.jsonl, 3 interleaved rounds, medians [min max]; 4-core cloud host):
- A, botocore 1.35.40-45 wheels+sdists (145 MB in, 752 MB/29706 files out): cold 4.63 s [4.47 4.69] vs incumbent (GET, extract,
  SyncDir) 5.68 s [5.68 5.73]. Warm, one release at a time: 0.83 s per release, the new wheel and sdist only (units kept 10 of 13 at
  the last). E1 (<=25% of cold per release, 0.77 s) missed: a new release is decoded whole; what did not change costs nothing.
- Zip member reuse (E2, >=90% of deflated members) missed as stated, but at the bound: 935 of 1783 deflated members per new wheel are
  reused, exactly the members whose compressed bytes recur (raw/zip-reuse-bound.txt, independent Python); the other 848 changed.
- B, CPython 3.12.6-8 (306 MB, 14056 files out): tar cold 1.12 s vs incumbent 1.57 s, 504 MB named, 54 MB written (17.6%; E3 <=5%
  missed: files under 16 KiB are copied, DF199's rule), store grew 23 MB; tgz cold 2.59 s, all decoded. Warm tar 0.38 s, tgz 0.83 s.
- E4: code/check.py (Python tarfile/zipfile) found 0 differences on all 4 exported outputs (42817, 45423, 15168, 15168 paths). E6: B
  closure archive (record, inputs, output) 57 MB, imported into an empty store and verified; records 0.22% (A) and 0.001% (B) of output.
- Memory: B cold tar alone peaks at 139 MB heap, 53 MB live after (raw/mem.txt); the lab column also holds earlier rows of the process.
- Retention with branch bases reads every tree's head: 0.46 ms at 12 trees, 6.9 ms at 302, 41 ms at 2002 per retain (raw/retain.jsonl).
Regression (raw/tests.txt): TestDF238Derive|Refused|Trees|BranchBase|Server|Concurrent, FuzzDF238Decode, normal and retire-all,
race x3, fuzz 3.5 min, 36 retention tests; elapsed under 1 min each lane. Two fixtures changed for kept bases (TestDF208Lineage,
TestDF200GenerationTiers: the kept generation is deleted by number to reach the same assertions).
Found and fixed here: a resent `new` request made a second derivation (now the series is named by the operation, and a resend
answers present); a damaged zip could make the reader read at a negative offset (refused); flags after SERIES were not parsed.
Limits: owner-scoped endpoints are not offered (the route is the store's, as captures); one writer at a time, a second run or a
prune beside a run is refused with VolumeBusy; retention cost above is linear in trees; units are whole archives (a changed tar is
unpacked again, its unchanged members named, not skipped); no lazy views, no other operators.
Handoff to DF239: typed root layer reconciliation; derive owner scoping; a capture series kind "derive" for listings.
