# MA3144 · Avoid the full second copy during authoritative materialization

manifestBytes reserves the final output and copies all pieces from
an already-reused 256 KiB scratch buffer. For the whole authoritative
reader only, offer remaining output space as its next synchronous
read buffer after the normal primed first piece. Keep first-piece
fallback selection, output length, per-frame proofs and final object
digest exactly the same. Do not touch CDC fallback or live HTTP readers.

Measure output bytes written directly versus copied, and exact full
payloads from XD, segmented windowed, and plain fallback objects.
The first scratch allocation still exists. Do not claim RSS savings
from avoided copying; measure whole same-input timing with A/A
if the native proof and real representative reads justify it.
