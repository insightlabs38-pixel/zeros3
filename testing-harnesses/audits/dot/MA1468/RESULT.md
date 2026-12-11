# MA1468: qualify smaller ZMF4 text materialization

This standalone read patch sizes the shared text slab from the validated forms and reuses the object digest string for the identical single chunk when the caller requests both text and full chunk references. It preserves canonical validation, binary rows, output fields, storage format and producer keys. It does not change the served-cache layout or add the experimental implicit-end representation.

Five focused tests passed normally and with race, including 21 native signed PUT/GET pairs, differential/golden compact records and mixed manifest generations. The final source reconstructed at zero fuzz and built for Linux amd64 and arm64. The isolated ordinary full decoder allocated 168 instead of 280 bytes and one fewer allocation; actual cache-miss requests benefit only from the text-slab size because their row index already avoids materializing chunks. No broad GET latency claim.

[Patch](zmf4-compact-read-materialization-df7172.patch) · [Isolated decoder](../MA1458/RESULT.md) · [Actual request controls](../MA1460/RESULT.md) · [Warm implicit-end control, excluded](../MA1464/RESULT.md)
