# DF64 CAR audit: reusable patches and held experiments
Baseline `3089901d308b78e293f0abfff2a24fd3626db12c`, pristine `zeros3.go` Git blob `ad9afa57e2e55ac025a9e11593dc69d628a9de5d`. Only `audit/dot` was changed.

| Outcome | Exact independent artifact | What it does |
|---|---|---|
| Qualified | [MA907](MA907/RESULT.md) | Defer the optional derived suffix if the range doesn't reach it. Parsed-cache cold warm-up is the main win; no disk-cold claim. |
| Qualified | [MA909](MA909/RESULT.md) | In-place sorting of exclusively owned derived index rows and exact output capacity. Both index codecs and existing representation modes checked. |
| Qualified | [MA911](MA911/RESULT.md) | Stateless base-128 varint width counting instead of materializing throwaway bytes. Warm wide CPU benefit is measured independently in MA908. |
| Scope: warm tail | [MA915](MA915/RESULT.md) | Skip payload iteration for post-data ranges without a directory; cold and peer controls do not justify universal defaults. |
| Qualified | [MA919](MA919/RESULT.md), [MA914 measured screen](MA914/RESULT.md) | Allocate bounded private parser slices using verified packed row counts. Leave the separate direct-copy optimization out of the recommendation. |
| Cache constraint measured | [MA912](MA912/RESULT.md), [MA918](MA918/RESULT.md), [MA922](MA922/RESULT.md) | Materialized index capacities were uncharged; accurate FIFO changed resident peers. No replacement policy selected. |
| Storage policy held | [MA913](MA913/RESULT.md) | Native table CDC outperformed fixed digest-prefix splitting except negligible savings with more objects. |

**Reusable verified stack:** [MA925](MA925/RESULT.md) composes MA907/909/911/919 with one producer stamp. It excludes optional [warm-tail MA921](MA921/RESULT.md) and [cold assembly MA924](MA924/RESULT.md). [MA929 timed the exact stack](MA929/RESULT.md): 84–86% lower CPU for fresh typed-cache wide body reads and 50–54% lower CPU for warm wide mix. Cold disk, v1, or universal gains not claimed.

The qualified patches independently target the pinned source blob and each includes a producer stamp. Remove the stamp hunks before combining sources, regenerate exactly one stamp, and rerun standard race/byte/standalone proof. Do not add component speedups or infer a joint benchmark. For reproducibility, the included scripts run from an external audit directory with lowercase stage names; place the pristine engine and native tests under `ma879/pristine` from the named DF64 commit, use Go 1.27, and keep each fixture hash pinned. Start from original commit copies, not the current tip of an active development branch.

[Earlier MA30 and LR20 crossover](CAR-CAMPAIGN-CROSSCHECK.md) explains why the isolated DF64 validations are not a repeat of older bundled timing claims.
