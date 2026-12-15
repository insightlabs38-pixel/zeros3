# MA3646: clean bounded JSON frame reuse for large prune
At >=8,192 selected versions, reuse bounded output and
row buffers only until synchronous serial apply completes.
The existing small-prune builder remains. Payload parse,
namespace mutation and FORMAT/journal sync barrier stay
in the same order. No format, replay or retention change.

Seven ordinary and six runtime race groups, current
producer, forward/inverse and both Linux builds. 8,320
actual selected archives, v1 and J2: exact stock journal
bytes before retry and after completion for normal apply
and a controlled second sync failure. Exact durable current
and retained history after reopen. This is not a power-
loss claim or whole prune performance claim. MA3626
prices only constructing the JSON frames in isolation.
