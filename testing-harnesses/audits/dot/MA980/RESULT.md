# MA980: qualify borrowing immutable SQLite members

Independently validated on pristine DF64. Preserve the role scan, geometry and exact digest lookup. Use the existing validated representation member roster rather than allocating and copying a redundant digest array. No range buffer, node-subset, prefetch, or wire format changes.

32 exact signed range responses and two native whole replays passed on real 1 KiB/4 KiB SQLite files. A 4,096-page synthetic structural control passed six additional exact native reads, including whole and wide boundaries. Scoped race, descriptor/producer controls, exact zero-fuzz reconstruction, and both Linux standalone builds passed. Patch SHA-256: 2795cbde2668a0a9309bef8ca5db36b833cb63e14f2aa247c25914c9048c0c27.

MA976 measures the isolated effect after stage sizing: 16 KiB saved per request on the 29,908-page SQLite fixture, mostly an allocation result with no generalized speed claim. Use independently or qualify composition on the current integration baseline. No full suite or production branch change.
