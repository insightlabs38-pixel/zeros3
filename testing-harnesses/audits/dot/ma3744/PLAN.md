# MA3744: reuse compact root ticket storage under repeated quiet churn

MA3722's generation-safe FIFO compacts stale tickets into a new backing
slice. Price a separate in-place filter that clears obsolete key slots
and only allocates a shorter slice when a formerly larger resident
roster left capacity beyond four live rosters plus fixed slack.

Independently test stock, copied compaction, and reused compaction on
persistent replacement and retirement churn. Track allocations and
retained ticket capacity separately from FIFO identity. Include an
actual wide-to-small admission/retirement contraction and retain the
separate MA3738 live-entry oracle for tight mixed FIFO pressure.
Do not loosen file-signature checks, entry charges, or persistent
storage. Keep the existing MA3722 signed replacement test separate; this benchmark
remains provisional until its native ordinary/race counterpart passes.
