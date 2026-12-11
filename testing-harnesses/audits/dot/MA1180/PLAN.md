# MA1180: clean binary-throughout tier status

Remove the throwaway map conversion at the real CLI caller and retain the
legacy fallback for a manually supplied receipt. Test exact JSON and
human reports including native loose data and hot/warm packs, legacy
receipt, original move/reopen checks, signed replay and exact producer
identity under normal and race. Separate from MA1179 planning and MA1178
copy scratch. No changing tier status API or other reachability readers.
