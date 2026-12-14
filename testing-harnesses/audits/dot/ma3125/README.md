# MA3125 · Hold universal no-fill for compiled programs

DF96 isolates the serving chunk cache from background fills. The
separate compiled-program cache can still admit programs while
materializing full background bodies. This experiment compares
stock, resident-only lookup without touching admission/recency, and
no compiled-program reuse. No optimizer or serving defaults change.

The normal and race checks cover XD plus actual segmented windowed
bodies at 128 KiB and 16 MiB. Each lane validates complete bodies and
foreground ranges; each phase checks 96 exact background reads. The
resident-only arm leaves admission, ghost state, scan tracking, and
LRU order unchanged. It still reuses 8 initialized XD and 4–12
windowed programs across the corresponding repeated probes.

In this native windowed fixture, at 16 MiB stock admitted 192
programs with no evictions and allocated about 323 MB over the
replay. Resident-only allocated about 706 MB. The 128 KiB case did
not show that allocation penalty. Elapsed results are not a stable
CPU claim. No evictions in this screened fixture are not a guarantee
against interference under other working sets.

The production full-source path is manifestBytes; many optimizer
ReaderAt contexts never use the compiled-program cache, and the
windowed source pool can avoid repeated whole materializations.
Do not infer an optimizer throughput result from repeated direct
reads. MA3140 checks actual plan-only optimizer work alongside
signed foreground traces; LR860 remains an equal-budget model.
