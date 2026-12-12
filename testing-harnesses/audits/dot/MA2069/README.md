# MA2069: count borrowable dictionary spans in signed replay
Read-only instrumentation after the ordinary native dictionary read.
In the MA2063 real release lifecycle (54 signed whole/range responses and
deep verify), record whether one dictionary range resolved to an
immutable verified cached span on an auth pin body, within one CAS piece.
The probe did not replace a read or change any outcome.

Of 140 completed dictionary builds, 94 had one segment, 82 of those used a
pin body, and 71 covered a single verified span (1,859,584 bytes).
The verified view equaled the copied dictionary every time. This makes
an immediate read-only view worth testing; exact repeat-descriptor caches
are a separate negative in MA2068. A borrow must retain the original IO,
verification, trace and fallback behavior, and never persist across reads.
