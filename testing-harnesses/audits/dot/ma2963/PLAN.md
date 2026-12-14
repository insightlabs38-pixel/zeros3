# MA2963 · Qualify narrow multi-group regroup scratch

Use completed MA2961 only as evidence to qualify the existing
retained-vector mode. Do not include the two-pass prototype or
validation-only parser. Hold buffers only inside the regroup
callback path and only when there is another group; drop capacity
above the configured target plus half or 32,768 row entries.
The ordinary no-callback append path does not retain either buffer.
No output, cap, format, sync or retirement changes. Verify the
normal and abrupt test paths, cross-process, race and both builds.
