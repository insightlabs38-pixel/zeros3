# MA4682: right-size full verification scratch without skipping proof

Screen on DF122's genuine sealed-carry packs. The test-only verifier clone
sizes stored/decoded buffers from the already checked index; it reads exactly
the same records and keeps full body SHA, header and decoded-payload checks.
Controls: raw, plain compressed, mixed and cold fixtures, stock/candidate/stock
rotated, ordinary/race. Report observed codec mix and exact proof. Scope only
the verifier, not the whole repack or the online/remote peak.
