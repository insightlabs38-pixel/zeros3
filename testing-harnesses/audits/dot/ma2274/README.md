# MA2274: Filtering before sorting loses to the simpler path deferral
DF82/DF83 read-only GC enumeration. Read native directory entries and drop
only definitively live or invalid non-directory names before lexical sort.
Keep directories and potential leaves ordered together. Age/Info checks
still happen at their original position, and traversal does not change
authority, liveness, epoch or deletion budget. No unlink executed.

Same native store and setup as MA2273. All 42 ordered lists were exact.

| Case | Paired CPU | Paired allocated bytes | MA2273 paired CPU, separate experiment |
|--|--:|--:|--:|
| Quiet / live | 0.928× | 0.734× | 0.873× |
| 512 expired | 1.051× | 0.794× | 0.919× |
| Budget 32 | 1.127× | 0.925× | 0.906× |

Medians relative to each experiment's stock arm. Prefiltering does not
provide additional stable memory savings over constructing paths lazily.
The bounded expired case was worse in six of seven CPU pairs. Some doomed
leaf names also do the liveness predicate twice. Reject this second
change rather than combining it with the simpler MA2273 candidate.
