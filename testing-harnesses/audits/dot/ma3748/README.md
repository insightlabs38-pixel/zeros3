# MA3748: exact generation verification in half the logical reads

On the real 6,266,213-byte generation, stock full SHA plus page
validation issued about 12.525 MB of logical read bytes. Both one-pass
routes issued 6.266 MB, still checked all page/row payloads, bucket
counts, and the complete ordered digest. The smaller native race lane
confirmed the same separation. The unchanged pages plus altered footer
digest control was rejected by every arm.

Serial reduced median allocation from 1.248 MB to .232 MB. The bounded
parallel-wave route instead spent 2.174 MB; neither candidate beat both
stocks in more than one of five ordinary elapsed pairs. This fixture
was already OS-cache warm. Keep serial as a guarded allocation
candidate only; parallel waves and new defaults are not justified.
MA3764 measures whole reopen under zero application page cache and
verifies the unchanged adoption/journal contract separately.
