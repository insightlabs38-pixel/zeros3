# MA1163: check a shared JSON parser before carrying the guarded candidate

The coarse guard in MA1160 helped long-key legacy reopens without increasing bytes in short controls, but its arm still kept the old and projected scanners separate. Combine the candidate's scanner into one routine, with an optional predecessor/output-key projection only for large legacy JSON payloads. Keep an exact stock copy only in this diagnostic binary for a paired comparison; a later clean patch would remove that copy and all mode instrumentation.

Cross the same small/large journal and short/long key cases, compare six paired reopens with exact live namespace and retained history, count both allocated bytes and objects, and keep the binary codec and encoding/json fallback unchanged. Do not advance merely because the duplicate diagnostic scanner was fast. No claim until the shared implementation preserves the gain and the short-key control.
