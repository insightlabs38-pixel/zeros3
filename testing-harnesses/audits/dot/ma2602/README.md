# MA2602: HEAD size is not a response body

LR761's cold 84 MB file sync succeeded. All nine warm arms
failed before scanning because native single-file sync routed
HEAD's Content-Length through the generic 64 MiB response body
cap. A HEAD carries headers only and describes hypothetical GET
length. Use the existing signed header-only round trip, close
its body, and preserve status/ETag semantics. Keep all payload
response limits. Exercise an actual 65 MiB repeated-file resync
and the existing signed absent/unchanged conflict checks.

All three focused and three race groups passed on the exact
final-DF88 source plus this patch. Signed 65 MiB round one
uploaded ~1.10 MB of unique fixture chunks; round two uploaded
zero, reusing all 976 occurrences. Both commits were counted,
two versions retained, and all 68,157,440 bytes passed the exact
SHA-256. The LR761 receipt intentionally records the older red
warm arms; all nine old 84 MB cold arms completed.
