# MA705: application-level retry on closed DF60

Use signed single and multi-delete. Inject one journal short-write ENOSPC only while a real 2 MiB named or staged reserve remains; check the response and exact reopened object state, native deep verification, and actual attempt counts. Run both baseline and clean candidate twice. No full-device fill or physical power-loss claim.
