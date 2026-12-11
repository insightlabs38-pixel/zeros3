# MA1688 | Qualified dry-only GC metadata walker

Pinned DF77/78: `6f3505b4ce112793e6ea6245bd2485b0f8933416`, engine blob `4eda202b6796f965c3d532772ecff10648ae3a61`. This complete patch includes MA1685's dry-run path retention omission. It also omits construction of unused leaf paths during dry metadata traversal. Directories still have full paths and are read in sorted order; each trusted effect relies on the same exact live-set verification. Apply still uses the incumbent walker and deletion lists.

Nine focused and eight race tests, both Linux builds, exact zero-fuzz patch replay and unchanged producer checksums. Native controls match full metadata visitation and ordering on nested trees, symlinks, file roots and missing roots; normal dry/apply, signed retained bytes, multipart, snapshot and medium packs passed.

[MA1684](../MA1684/RESULT.md) measured about 12–13% less allocation beyond path-list omission on orphan-heavy inputs. The separate live-heavy holdout prices the deployment value; do not add percentages across separate measurements. No format or automatic lifecycle policy change.
