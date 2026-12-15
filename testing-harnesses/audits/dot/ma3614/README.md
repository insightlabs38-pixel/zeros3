# MA3614: bounded version CLI output for large histories
Only histories with at least 4,096 archived rows route
through the one-row formatter and bounded output writer.
This changes neither history load/ordering nor the JSON or
human-readable schema. Small/empty listings keep the old
path. Report MA3604's formatting-memory evidence separately
from full-process RSS or decoding allocation.

Five ordinary and four race groups plus both Linux builds,
exact producer and forward/inverse. A fresh store archived
4,101 real roots; the compiled CLI reopened and emitted all
4,102 current/history records with exact JSON and text byte
oracles. Normal existing small versions/restore/GC and
delete/restart checked. The archive count and file layout
are unchanged. This is a read-only CLI patch.
