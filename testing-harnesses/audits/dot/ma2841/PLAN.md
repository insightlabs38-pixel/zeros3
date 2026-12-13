# MA2841: warm file-backed direct locator scanner

MA2840 measured a true direct-to-locator scanner shape over buffered
memory, not file reads. Use the same validated V2 originals and lab raw40
rows and write both arms as synced physical files. Time opening, reading,
checking and closing each file and optionally forming the native locator.
Identical location and index checks remain mandatory. This remains a
two-pack, warm local scanner control, not an end-to-end inventory or
server benchmark. Do not infer cold-drive or remote results.
