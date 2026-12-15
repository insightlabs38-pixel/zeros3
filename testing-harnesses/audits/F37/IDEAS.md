# F37 ideas beyond scope

Only work that looks valuable and that this audit could not do within its scope.

1. **Targeted repair in the engine.** Turn `f37ScopedRepair` into the default repair path when the damage is
   already located: lost pack files from a presence scan, corrupt records from a scrub report or a failed
   read. Open design points: a durable hint file written by scrub and by the read path, the policy for when
   the full deep verify still runs (always, or on a schedule as F36's proof-freshness model suggests), and
   falling back to the incumbent when a pack's own index is unreadable. Measured gain on 2.1 GB: 5.5 s to
   0.3 s, CPU 19 s to 0.6 s.

2. **Keep manifests in two places.** A lost pack is expensive mostly because it takes inline manifests with
   it, which makes intact chunks unreachable. Writing each inline manifest record into two different packs
   (or into the journal and a pack) would cost little space, since manifests are small, and would remove the
   largest blast-radius term. Not measured here: the inventories do not separate manifest bytes from chunk
   bytes cleanly enough to price it without a new export.

3. **Cross-pack coding for stable tiers.** `stream-rs2` (RS(8,2) over packs laid end to end) covered every
   single-pack loss at 25% on all held-out stores, but repacking churn makes it 7 to 8 times the I/O of copies
   on hot data. The natural home is data that no longer changes: warm and cold packs, and packs offloaded to
   the bucket, with parity files fenced like the existing pack-parity sidecar. Needs a parity file format,
   a stripe membership record, and a rule for re-striping when a member pack retires.

4. **A real second domain.** Every cross-domain number here is modelled. A two-host or two-site experiment,
   with a peer that is actually independent (separate power, disk and account), plus field failure rates
   instead of assumed ones, would turn section 6 into a measurement.

5. **Range-only decode.** The physical decoder reads whole shards; the model shows that only the lost ranges
   are needed (84 KB instead of 10 MB in one case). Worth doing before any coded tier ships.

6. **Repair-on-read from a peer or from parity.** F34's demand-first idea applied to recovery: when a read
   hits a missing or corrupt chunk, fetch or rebuild just that chunk before answering. Demand-first ordering
   in a batch repair gained little here (0.15 to 0.10 s), because the targeted repair is already short; a
   read-path repair would matter for very large damage.
