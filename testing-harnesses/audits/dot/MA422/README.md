# MA422: clip the final executable range window

Retain the same restart start and left look-back but read/restore only through the requested end plus bounded x86 instruction context, never past the original window. Entire earlier windows and whole-file proof stay unchanged. The native comparison uses the original implementation, checks every range against the original executable, and measures body-request bytes (not physical disk bytes).

At 4 KiB, 264 reads of the real Go tool body fetched 18.64 → 9.94 MB of total semantic body bytes. At 64 KiB, 34.12 → 25.79 MB. One- and four-byte edge ranges also matched. B9 restore-edge and DF45 passed. Copy the included native tests to MA414 and apply native-candidate.patch to isolate. Use MA422_TOOL_BINARY for the same executable. Combined qualification pending.
