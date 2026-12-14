# LR884 source fit

- [GogetaFS, FAST 2025](https://www.usenix.org/system/files/fast25-pan.pdf), §3: avoiding duplicated metadata maintenance pays when both views carry equivalent information. Here the target is duplicate *ephemeral traversal*, not a new persistent dedup map, metadata ledger or protocol.
- [Shared sub-expressions and materialized views, Information Systems Frontiers, volume 28 (2026)](https://link.springer.com/article/10.1007/s10796-024-10506-w), §§3.1–3.2: a result can be reused only when the requested rows and operations are derivable. Whole-store reachability subsumes scoped counters only if the same captured rows are observed; it does not imply reuse across arbitrary live refreshes.
- [Advancing Data Integrity in Linux, FAST 2026](https://www.usenix.org/system/files/fast26-gupta.pdf), §5: removing repeated traversal does not justify skipping integrity checks; distinguish aggregation reuse from trust in unread data.
