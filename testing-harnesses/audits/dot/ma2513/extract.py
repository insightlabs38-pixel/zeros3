from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func runNativeReplWindow(')
s=s[a:]
x=s[s.index('\twant, missing := w.want,w.missing'.replace('want,w.', 'want, w.')):s.index('\tfailures := w.failures')]
y=s[s.index('\tdelivered := make(map[string]bool, len(want))'):s.index('\tif len(w.commits) != 0 {')]
h='''package main
type syncChunkDescriptor struct { SHA256 string; Length int64 }
type nativeReplWindow struct { want []syncChunkDescriptor; missing map[string]bool }
func stock2513(w *nativeReplWindow,previous map[string]bool)([]syncChunkDescriptor,map[string]bool,map[string]bool){
'''
Path(sys.argv[2]).write_text(h+x+y+'return want,missing,delivered\n}\n')
