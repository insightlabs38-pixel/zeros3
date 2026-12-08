# MA643: large snapshot cost belongs to a tracked serving cache

All 16 exact native arms used the same 83,886,080 physical cache bytes and the same signed remote verification for ordinary 8/24-pack offloads. The fresh arms reopened the physical directory and used offline offload; the live arms kept the previously tracked entries and used the real online reader lease, context, and complete native publication. All afterwards read current payloads exactly.

The 4,096-file cache reopened with exactly **zero tracked entries**, so all 9/25 status snapshots visited zero existing cache files despite correctly reporting disk bytes. The live online cache kept all 4,096 tracked entries and visited **36,864/102,400** files in its matched 9/25 snapshots. Thus the scale ceiling from MA642 is relevant to a long-lived serving process with many tracked files, not evidence for changing the fresh command. No engine default changed.
