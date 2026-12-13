# MA2633: characterize native namespace replica recovery

Use signed source and destination on the exact final DF88
source. The server completes a native batch but the client
does not get an acknowledgement. Observe exact destination
bytes and history, subsequent per-file calls, and a later
independent destination write. A second window remains
unaffected. This is distinct from directory sync: its native
replication driver may discard the original per-key plan and
fall back to a fresh precondition. Test only; no proposed
change to ordinary replication selection here.

The stock signed result reproduced on both repetitions. The
window issued four fresh point commits after losing the first
reply; the next two objects stayed native. Without another
writer there was one unnecessary archived version; with an
independent intervening write the original source body became
current and two versions were archived. Other objects were
byte-exact, and the unmodified overlapping-window control
continued to pass. The regression assertions deliberately
produce test exit 1; the audit wrapper checks the receipts.
