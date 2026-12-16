# MA4182: clean unused-name allocation removal for model ranges

Independently apply the candidate patch to pristine DF110/111
aad58753eed8bee18da5e77d9fccb7a55d18a853. It validates each serialized name
owner, bounded length and tail exactly as before, but does not create a
name string/list for range serving. Full replay and catalog callers still
receive their names. No operation filtering, other MA stamps, or wire change.

BERT/Llama/T5 full official fixtures preserve the original codec source
sequence and known touch counts; signed range and whole bytes match,
and malformed tails/exhausted work fail before source I/O. Native owner
range work, DF110 controls and producer stamp passed. 4 ordinary and
2 race groups, Linux amd64/arm64 and exact inverse independently sealed.
The cloud interruption came after the Go test receipts; both were retained
and the unfinished platform build resumed. [MA4168](../ma4168/RESULTS.md)
contains the independent allocation factorial; no release speed claim.
