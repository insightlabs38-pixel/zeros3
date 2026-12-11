# MA1187: verify buffer reuse at constant payload and 256 packs

MA1182 measured ~441 MB allocated while applying 256 small packs
carrying only ~25 MB; planning and source lookup were under 1% CPU.
Retest the already-qualified buffer reuse with the same 256-pack
physical geometry instead of extrapolating the 32-pack result.
Hold exact IDs, unchanged syncs and verification, signed restore,
clone per timed arm, and already-moved retries. No new patch or
larger cache by default, and keep any verification-workspace idea
separate until this attribution is checked.
