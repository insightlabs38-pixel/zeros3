# MA1064: bounded prepared ZN7 bytes across migration passes

Advance clean qualification. With 8 MiB total preparation budget and checked base order, lengths, aux identities, exact options and plan staleness, the applying pass reused the already encoded candidate. No work or publication moved outside the native proof/admission path. No new persistent cache or format.

- 24 native migration arms over two real Pythia tensor subsets retained byte-identical container hashes and signed reopened bodies/ranges. An 8 MiB cap staged and reused once and removed the second materializing encode; a 512 KiB cap staged nothing and preserved old behavior. Capture unit tests enforced the actual allocation capacity bound.
- 1.59 MB container: median native apply work 304→257 ms and allocated bytes 274→221 MB. 3.21 MB container: 547→420 ms and 398→324 MB. Unchanged A/A varied in time, but exact one-encode elimination and allocation savings reproduced.
- Retention increases temporary live memory up to the cap, even though total allocated bytes fall. This is a bounded plan/apply tradeoff, not evidence that large objects should be buffered or that dry-only should write anything. MA1067 adds clean mismatch/cancellation handling and focused/race scope.
