# MA1114: signed compact SST under the same 4 MiB cache (staged)

Apply LR417's narrow rows as a test-only immutable view and expand only accessed blocks. Use LR416's sparse marks to avoid allocating dense starts for a compact hit. Compare fresh checked parse, full typed plus sparse memo, and compact plus sparse memo at the same global/per-entry limits. Include both wide native SSTs and the narrow LZ4HC exceptional control, exact signed bytes, charge and race.
