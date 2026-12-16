# MA4360: qualify only the bounded non-retaining commit sizing
Use counting JSON Encoder for the planning cap, excluding its
newline. Keep all actual transmission and proof parsing on the
ordinary Marshal/sign path. No retained planning body, no protocol
or accounting edits. Test concrete omitted and escaped fields,
nil/empty batches, boundary 16 MiB−1, exact, and +1; re-run
incumbent signed native batching and authority replication in
ordinary/race. The MA4350 serialization timing is not a whole
replication speed claim. One stamp and both Linux builds.
