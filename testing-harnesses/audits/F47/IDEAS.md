# F47 ideas beyond scope

Only work that looks valuable and that this audit could not do within its scope.

1. **Coded managed backup.** Domain-mode sets protect pack bytes only; the journal, snapshots, authority logs,
   namespace pages and manifest files (0.1% to 15% of store bytes here) need copies, and a consistent copy of
   them is what DF119's managed backup already makes. Composing the two -- a backup generation whose packs are
   stored as ZSPS1 columns across several remote targets and whose metadata is copied -- would give "lose the
   store and any m targets" at (k+m)/k of pack bytes instead of m+1 full copies. Needs a capture fence shared
   by both (a generation names the sets it relies on) and restore through column decode.

2. **Encode at publication.** A pass protects a pack by verifying it (one read, every record decoded and
   hashed) and then encoding it (a second read, every slice hashed): SHA-256 is 54% of the pass. Encoding from
   the publication path's own verified bytes, before the pack leaves the page cache, would halve the reads and
   remove one hash pass. Needs one hook in each pack writer (seal, repack, tier move, repair).

3. **Repair on read from sets.** `protSetReader` already decodes any byte range of a pack from k verified
   columns. Wiring it under the pack reader when a record fails its hash (or the pack file is gone) would serve
   the request first and leave the rebuild to repair -- F37's demand-first idea without a peer.

4. **Per-pack class by closure density.** The catalog already records k and m per set. The placement model
   shows one more parity column on the densest ~20% of pack bytes (records per byte, no closure scan) cuts
   mean roots lost beyond tolerance at about +4.5% space. A policy that sets m per pack needs a stable rule for
   when a pack's class changes (its set is re-encoded) and a status line per class.

5. **A real second domain.** Every domain here is a directory on one disk. Remote targets (several buckets or
   hosts with separate failure causes) and their request costs (E1) would turn the domain results into
   availability evidence and price helper reads, which this lab counts only as bytes.

6. **The store as one domain.** Domain mode copies the data columns into the domains as well, so it costs
   (k+m)/k on top of the store and a single peer copy (1.0) is cheaper at one-failure tolerance. Counting the
   store's own pack file as the data columns of one domain (as local mode already does) would cut D(k,m) to
   about m/k extra for "lose the store's device or any m-1 domains", but a lost store then leaves k columns
   spread across the remaining domains, so the domain count and placement rule change and must be re-proved.
