# MA1326: share prune-frame validation without live JSON re-decode

Qualified optional add-on to exact MA1317. Live apply already has
the typed values that the encoder wrote; the normal path validates
them with the same field validator replay uses. If generated values
need JSON normalization or otherwise fail validation, the original
wire parser sees the exact encoded bytes and supplies the old
decision and diagnostics. Journal boundaries, sync, format floor,
durability order, reader locking, producers, and replay layout are
unchanged.

MA1320 measured 38.04 → 30.94 MB allocated on a six-frame,
34,560-ID durable run and 19.23 → 16.16 MB on a three-frame
wide-key control, against the already-qualified borrowed JSON path.
Both produced exact journal bytes and reopened identically. The
clean patch shares one validation function, including UTF-8 fallback
and rejection of unsupported UUID spellings. Consider it alongside,
not stacked blindly with, the persisted history projection.

Seven focused groups passed normally and under race (including
whole journal/reopen, exact frame forms, deterministic history
replay, snapshot and restore-root survival). Linux amd64 and arm64
built, producer identities stayed unchanged, and both zero-fuzz
patch forms reconstruct the same exact engine bytes.
