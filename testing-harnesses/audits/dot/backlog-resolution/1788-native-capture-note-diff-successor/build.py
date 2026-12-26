from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a='Resized bool            `json:"resized,omitempty"`'
assert s.count(a)==1;s=s.replace(a,a+'\n\tNoteChanged bool `json:"note_changed,omitempty"` // volume generation note changed, irrespective of data ranges')
a='if x.Resized = old.Size != now.Size; old.commit == now.commit {'
assert s.count(a)==1;s=s.replace(a,'x.NoteChanged = !bytes.Equal(old.Note,now.Note)\n\t\t\t\t'+a)
a='if summary.count == 0 && !x.Resized {'
assert s.count(a)==1;s=s.replace(a,'if summary.count == 0 && !x.Resized && !x.NoteChanged {')
Path(sys.argv[2]).write_text(s)
