# Primary methods and controls
- [Git pack format](https://git-scm.com/docs/gitformat-pack): entry streams are zlib; a delta stream contains instructions and is not the decoded target Git object. Group only byte-identical verified inflated streams.
- [git-pack-objects](https://git-scm.com/docs/git-pack-objects): force new object/delta compression for level variants so existing compressed data isn't reused.
- [Go compress/zlib](https://pkg.go.dev/compress/zlib): native standard-library level catalogue. Match byte-for-byte before marking eligible and never assume library versions reproduce Git's own zlib output.
- [Previous release-tree fixture receipts](../LR-GIT-PATH/RESULT.md) establish exact native replay for the ordinary observed history.
