# MA2155: Reuse sealed authority index buffers within reload

Reserve the verified encoded entry count up to the bounded ordinary case. Reuse raw seal bytes and entry slices only inside a single reload. The reloader consumes verified sealed entries into the index before reuse; active groups fall back to their original owning decoder arrays. Header, CRC, trailer, offset checks and file format remain unchanged.

[MA2149](../ma2149/) measured 39% less allocation on one actual sealed group, unsealed unchanged. [MA2150](../ma2150/) measured 34% less allocation across repeated eight-group store reopens (seven of seven pairs), with exact indices. Its pre-existing holdout covered source release records rather than an index payload in isolation.

Apply the standalone diff on pinned DF81 `4074ce8`; engine `02a816ac78fa626a77be965e697e875d701d49dc`. The targeted aliasing test loads mixed sealed and active groups repeatedly and verifies the active entries, all winners and exact object reads. Ten focus, eight race, 144 exact proof/layout comparisons, 54 signed responses, both Linux builds, and clean portable application.
