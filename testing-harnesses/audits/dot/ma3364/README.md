# MA3364: split owner recovery before the combined manifest fills

The combined checkpoint reached its 1,024-file safety cap.
The new read-only preview counted the projected paths:
847 for DF99/100 and 191 for DF103 (some helpers overlap).
The old-owner profile filters only the later stage families
and retains historical dependencies. Its launcher uses the
same pinned compiler bootstrap. It does not replace the
current-owner profile or permit a different publication branch.

MA3363 performed the separate actual DF103 restore. This stage
tested the profile plan, not a second 847-file transfer.
