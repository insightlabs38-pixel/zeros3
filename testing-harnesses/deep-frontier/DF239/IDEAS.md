# DF239 ideas (beyond the mission)
- Records in archives: an archive root kind for collections (as volumes and trees have), so owners with collections archive, detach
  with proof and move whole; captures with collections could then be sent and archived.
- Key-level three-way apply of a record collection in workspaces: RecordsDiff of base->ours and base->theirs gives the conflicts by key;
  a typed-root transaction root of kind records would publish the result with the other members at once.
- Incremental imports of records below an owner's prefix: accept nodes outside the file when they are in the closure of the owner's own
  base generation of the same collection (today such a file is refused and a whole export is needed).
- An identical re-put of an object between two captures could compare as unchanged when only its version and time differ, so that a
  sync tool that uploads everything does not make conflicts beside content changes (measured in the lab; today explicit).
