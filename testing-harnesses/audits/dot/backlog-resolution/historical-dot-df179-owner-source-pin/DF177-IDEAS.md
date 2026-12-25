# DF177 ideas beyond this assignment

1. **Go on behind a bad record.** Recovery ends a store segment at the first record whose bytes do not have its digest, and moves the rest away, also records that are
   whole and were acknowledged. Telling a torn tail from one bad record in the middle (whole records and publication units follow it) would keep them.
2. **Existing objects as segments.** A catalog row could take a log object that is there already, made by composing it from its own chunks; only its index is new.
3. **Series over thousands of segments.** A rare series reads every index in its time range (0.2 to 1.6% of the bytes). A set per segment in the catalog would skip most.
