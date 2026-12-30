# Original indexed/nested table geometry holdout

Extend 4739 exact metadata grammar to six real v1.5/v2.0 checkpoint sources with updates/deletions, two block and row-group sizes, and nested decimal/list/struct values. All twelve table streams: 29 row groups, 173 column metadata pointers, ten actual delete pointers and twenty packed per-column metadata descriptors. Row-group counts and physical totals independently agree with the original DuckDB storage information. Deliberately retain deletion metadata as pointers, not a visible-row scan. No full DDL or index semantic decode.
