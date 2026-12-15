# MA3848: clean no-delta Git root streaming only
MA3818's fully materialized no-delta roots were the real memory target.
Keep the existing OFS/REF restore loop untouched. Once its existing
prepass proves that every entry is a full root, stream each still
verified InflateTo into the same object-ID hash and keep exact accounting,
duplicate handling and lazy Object reads. No changes to validation,
persistent representation or selected range work.
Check exact independent Git IDs, type/size/depth, canonical object bytes
and work on REF, OFS, and full packs from the current Go snapshot and
zlib release corpora. Independently stamp the owner and record normal,
race, both native Linux builds and patch/inverse.
