# MA1067: qualified bounded numeric prepared-plan reuse

Independent clean patch on integrated DF65/66 097a411. Put up to 8 MiB of prepared numeric payloads in the existing per-migration cache, only when the caller intends to apply. Scope first successful candidates by exact target, ordered base identities and lengths, aux identities, options and live plan state. No persistent cache, proof skip or format change.

- Bounded chunk capacity and over-budget fallback, identity/order/size/options mismatch rejection, exact native stock container SHA on two packed real tensor subsets, signed full+ranges and deep verification passed. Five focused and four race tests passed; Linux amd64/arm64 builds passed.
- MA1064 observed one fewer encode per eligible object, 16–23% lower measured migration time and ~19% lower allocated bytes on two cases. Temporary retained bytes remain capped, not free. No speed claim for dry-only, cached-size-only, compact option, or over-cap paths.
- MA1073 tests sharing the same bounded budget with windowed preparation, rather than multiplying retention.
