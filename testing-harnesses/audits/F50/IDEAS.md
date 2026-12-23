# F50 ideas (beyond this audit's scope; not held work)

- Two-phase group capture: return a capture token inside a cross-owner barrier and publish after it, so the barrier
  costs one round trip instead of the descriptors' fsyncs (measured 16.7-17.8 ms for 9-16 scopes over 4 owners).
- Durable group record: bind members and the journal cursor (chain digest, not only the sequence) in a sealed file the
  snapshot catalog accepts, so a crash leaves a detectable partial group (needs a versioned catalog entry and a fence).
- Layout-stable settlement: identical inputs settled 14-15% apart across rounds; packing by bucket or key family inside
  one store may recover the locality that separate owners got (p4aff 23.7 vs p1 26.1 MB packed). Local persistence work.
- Bucket export with history (versions, version ids, retention) as a bundle kind: the missing primitive for moving one
  bucket between owners without moving a whole store.
- Byte-weighted sketches for affinity planning: count-based bottom-k lost 3 points to the exact plan held out (11.4 vs
  8.3%) and left one of four owners empty under the 0.3 slack.
