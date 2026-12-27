# DF226 state

- Status: DF226_READY. Contributor slot 3 of group DF224-DF227; DF227 integrates, qualifies and publishes. Report: README.md.
- Owner token: df226-7200ec6af9da. Lease RELEASED 2026-12-27T07:52:38Z; renewal stopped.
- Baseline pin: research/next a2580d871c2e4e888d3cf5f89c25d539a144a59b (DF220_COMPLETE DF221_COMPLETE DF222_COMPLETE DF223_COMPLETE DF220_DF221_DF222_DF223_INTEGRATED, all leases released), source 82ee840a634fd01462f0507af8aafb545572fc82, engine blob ac32978f4668135edb6a7102af576b2c78bcff34.
  Pin gates (DF223 raw/gate.txt): authority clean 1079 s on 82ee840a; fast ran once on 9b506151 and failed 1 of 3256 (TestProbe, fixed in the test at 82ee840a, rerun passed, also inside authority); fast not rerun on 82ee840a. Not a clean fast gate.
- Predecessor slot DF222: READY c00cdc14, released, integrated at the pin. No recovery needed.
- Candidate: 2445c5829dc11ceaf67d5cf60f2bdc9d88bf4e27, engine blob 15d1bb451d69cd3fb860807ea33f1d1aef74172b, tests zeros3_df226_test.go dc716631b61d39bd42500ca531203d912d56e5e6, lab zeros3_df226_lab_test.go (tag df226lab). The READY commit changes this file only.
- **Taken:** section 16zh2 (after 16zh), commands `stream consume|consumers|release`, objects STREAM/consumers/NAME, pin names consumer/NAME/until/TIME, StreamStats.proof_bytes,
  StreamRetention.expired_holds. No route, discovery key, error code, store feature, root kind or journal record.
- **Changed shared code:** 16zh stream read (readFrom, plan, pieces, openPieces, emit, retain via commitRows), streamFrames marks frame ends, streamBlock/streamPiece/StreamQuery fields, the stream
  command's switch and usage; srcmap.py row; docs OPERATIONS "Consumers" and ARCHITECTURE "Ordered streams".
- For the integrator: regenerated here: source map, producer source. Not regenerated: test costs (raw/tests.txt has the times). Race, fuzz and the lab ran on engine e8ac3ff7 (the candidate but for
  `stream consumers` printing [] instead of null).
- Not run, by assignment: fast, authority, any blanket gate. Nothing pending.
