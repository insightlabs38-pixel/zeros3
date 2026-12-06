# MA117 active after lifetime and stream-ablation checkpoint

- The simple eviction correction and encoder no-alias control both reduce peak Roslyn row index arrays from 16,024,929 to 4,118,057 bytes and leave zero index arrays after each reset. Reflection.Metadata, Json.NET and System.Text.Json also return to one live row directory with byte-exact output. The decoder's alias cache is unaffected by encoder reset.
- Typed/direct and linear grouping controls retain exact wire in the scoped encode replay but change scheduling; do not promote them purely because a sorter looks cheaper. Group binding and decoder span/filter controls matched 24 native receipts each.
- The selected combination under qualification uses the small eviction fix plus decoder table-span and map-lookup scheduling. Scope and static fallback proof preserve original reference ordering. Full ordinary and held-out native qualification and controlled timing remain pending.
