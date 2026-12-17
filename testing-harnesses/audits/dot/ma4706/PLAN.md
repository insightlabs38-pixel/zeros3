# MA4706: carry verified binary fork chunk refs into the commit verifier

A direct follow-up to the fresh-fork gap: stock expands authenticated
binary digest bytes to text, decodes the strings again, then emits new
canonical strings for publication. The test-only candidate keeps the
same served proof, accesses its binary refs, preserves the full length
check, hashes each CAS payload and still builds identical references,
whole SHA and ETag. Restore and old text normalization stay on stock.
Measure stock/candidate/stock through the signed mixed holdout, verify
request counts and readbacks, and report fresh separately from reruns.
No adoption or integrity relaxation based on a planning-only result.
