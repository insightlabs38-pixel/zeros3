# MA1431: stage-cap failure and independent dead-pack progress

Two scratch store cohorts, each with one entirely expired pack and one live compressible raw pack. A roomy stock maintenance pass establishes actual compressed output bytes. A stock floor-gated pass gets a test-only report of free space that would accommodate that output but not its conservative raw-size estimate. Another control uses the same byte allowance as the existing exact stage cap, with only the fixture's preflight floor disabled. The real device is never filled or reconfigured.

Under a deliberately inadequate stage cap, test whether the independent dead pack can retire; then test a real existing GC-only pass as the fallback. Verify actual pack bytes written/reclaimed, no abandoned current staging files, and complete retained bodies and deep proofs after reopen. These are scoped storage-progress and capacity controls, not grounds for lowering the real floor or bypassing validation.
