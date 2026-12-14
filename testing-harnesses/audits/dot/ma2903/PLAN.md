# MA2903 — Borrow the already-owned first authority append frame

DF91 routes ordinary authority publication through grouped append.
That path copies an already serialized first frame into a new
buffer even when it is the only frame in the append. Try using the
existing bytes until synchronous WriteAt/fsync completes. Clip its
capacity so adding another frame always gets a separate owned
buffer. Keep the original parse and checksum work, locks, hooks,
failure writes, durability and grouping decisions.

Compare real single-record publication and a 64-record retirement
batch on paired ext4 clones at closed DF91. Native group bytes,
signed object ranges and deep verify must match. Measure the actual
sync-containing path before considering a clean patch.
