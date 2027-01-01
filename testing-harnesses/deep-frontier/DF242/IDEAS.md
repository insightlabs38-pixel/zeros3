# DF242 ideas (beyond the mission)

- **Deletes written by the store.** `table delete -where` could write position delete files itself (decode the condition's columns of
  the files that may match, as selections do) instead of `remove_where`'s whole files; today only other writers and `add_deletes` make them.
- **Deletion vectors (format version 3).** Puffin blobs of roaring bitmaps per data file. They need version 3 tables, which DF212 does not
  write; DF215 already carries them. The scan rules here (one vector per data file, replacing earlier positions) would be a small step.
- **Selections that keep compression.** Rewritten row groups are plain and uncompressed (on OWID, 1.6 MB against 0.17 MB for the same selection without deletes);
  writing them with the source's codec, or the deleted rows as a filtered page index, would keep a selection near its source's size.
- **Large position files.** Files above 256 MiB are refused because they are read whole; reading them by row group with the path bounds of
  each would lift that.
