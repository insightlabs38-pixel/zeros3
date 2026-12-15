# MA3444: compact the durable recovery manifest without schema changes
All 6,587 paths, aliases, object identities and profile classifications
stayed unchanged. Removed indentation and separator spaces, reducing
the manifest from 908,351 to 730,494 bytes before adding this receipt.
The active DF104/105 planner selects the same 552 exact files before
and after. The old DF103-only scope already selected 1,026 against an
existing 1,024 cap in both representations; that is a separate scope
issue, not a serialization regression. Older helpers still parse the
same JSON.
