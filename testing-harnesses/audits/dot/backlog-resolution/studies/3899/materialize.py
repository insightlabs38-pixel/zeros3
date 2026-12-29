from pathlib import Path
import sys,subprocess,difflib
p=Path(__file__).parent;old=Path(sys.argv[1]).read_text()
code='''// FileTreePathHistoryEvent is the exact logical state of one requested path
// at a selected immutable generation. Digest is a logical SHA-256 for regular
// files (zero otherwise), not a physical extent or root commitment. Directory
// state includes its inode metadata and xattrs, not a recursive listing.
type FileTreePathHistoryEvent struct {
 Generation uint64
 Commitment [32]byte
 Path string
 Found bool
 Info FileTreeInfo
 Xattrs []FileTreeXattr
 Digest [32]byte
}

// FileTreePathHistoryStats describes successful refresh, logical content read,
// and delivered event counts. The caller budget applies to logical bytes
// hashed, not to total process memory or metadata traversal.
type FileTreePathHistoryStats struct {
 Refreshed,Events int64
 ContentBytes int64
}

type ftHistoryState struct{
 event FileTreePathHistoryEvent
 entries []string
 ids []uint64
}

func ftHistorySame(a,b FileTreePathHistoryEvent)bool{
 return a.Found==b.Found&&reflect.DeepEqual(a.Info,b.Info)&&reflect.DeepEqual(a.Xattrs,b.Xattrs)&&a.Digest==b.Digest
}

// ftHistoryResolve records exact old path dependencies, including a missing
// entry or a non-directory ancestor. A known unchanged terminal byte sequence
// reuses its prior logical digest; extent/size/identity changes re-read it.
func ftHistoryResolve(r *FileTreeReader,path string,prior *ftHistoryState,contentChanged map[uint64]bool,stats *FileTreePathHistoryStats,maxContentBytes int64)(x ftHistoryState,err error){
 x.event=FileTreePathHistoryEvent{Generation:r.root.Gen,Commitment:r.root.commit,Path:path}
 names,e:=ftSplit("path history",path);if e!=nil{return x,e}
 e=func()error{
  defer r.st.s.beginRead()()
  ino,typ:=uint64(ftRootIno),uint8(ftDir);x.ids=append(x.ids,ino)
  for _,name:=range names{
   if typ!=ftDir{return nil}
   x.entries=append(x.entries,ftEntryKey(ino,name))
   var found bool;var e error
   typ,ino,found,e=r.st.entry(ino,name);if e!=nil{return e};if !found{return nil}
   x.ids=append(x.ids,ino)
  }
  in,e:=r.st.inode(ino);if e!=nil{return e}
  if in.typ!=typ{return fmt.Errorf("tree history: inode type")}
  x.event.Found=true;x.event.Info=ftInfo(path,ino,&in)
  xs,e:=r.xattrs(ino);if e!=nil{return e}
  for _,v:=range xs{x.event.Xattrs=append(x.event.Xattrs,FileTreeXattr{Name:v.Name,Value:bytes.Clone(v.Value)})}
  return nil
 }();if e!=nil{return x,e}
 if !x.event.Found||x.event.Info.Type!=0{return x,nil}
 i:=x.event.Info
 if prior!=nil&&prior.event.Found&&prior.event.Info.Type==0&&prior.event.Info.Ino==i.Ino&&prior.event.Info.Size==i.Size&&!contentChanged[i.Ino]{x.event.Digest=prior.event.Digest;return x,nil}
 if i.Size<0||i.Size>maxContentBytes-stats.ContentBytes{return x,fmt.Errorf("tree history: content budget")}
 f,e:=r.openInfo(i);if e!=nil{return x,e};h:=sha256.New()
 n,e:=io.Copy(h,io.NewSectionReader(f,0,i.Size));stats.ContentBytes+=n
 if e!=nil{return x,e};if n!=i.Size{return x,io.ErrUnexpectedEOF};copy(x.event.Digest[:],h.Sum(nil));return x,nil
}

// FileTreePathHistory walks an explicitly ordered, contiguous first-parent
// generation chain in one tree. It emits each initial path state and later
// logical changes in caller path order. Absent paths are explicit, and
// symlinks are not followed. Root commitments and generation links are
// checked, not inferred from ordinal proximity. No durable index is created.
// Changed native rows select refreshes using only preceding path dependencies.
// A refused generation/read/callback leaves already delivered events visible;
// callers must treat a nonnil error as incomplete. No history mutation.
func(s *Store) FileTreePathHistory(tree string,generations []uint64,paths []string,maxContentBytes int64,emit func(FileTreePathHistoryEvent)error)(stats FileTreePathHistoryStats,err error){
 if maxContentBytes<0||emit==nil{return stats,fmt.Errorf("tree history: budget or emitter")}
 for i,g:=range generations{if g==0||i>0&&g<=generations[i-1]{return stats,fmt.Errorf("tree history: explicit ordered generations")}}
 for _,path:=range paths{if _,e:=ftSplit("path history",path);e!=nil{return stats,e}}
 if len(generations)==0||len(paths)==0{return stats,nil}
 cache:=make([]ftHistoryState,len(paths))
 var prev *FileTreeReader
 defer func(){if prev!=nil{prev.Close()}}()
 for _,gen:=range generations{
  cur,e:=s.FileTreeOpenReader(tree,gen);if e!=nil{return stats,e}
  e=func()error{
   entries:=map[string]bool{};terminal:=map[uint64]bool{};types:=map[uint64]bool{};content:=map[uint64]bool{}
   if prev!=nil{
    if cur.root.ParentGen!=prev.root.Gen||cur.root.Parent!=prev.root.commit{return fmt.Errorf("tree history: noncontiguous generation")}
    e:=func()error{
     defer s.beginRead()()
     keys,e:=s.ftDiffKeys(prev.root,cur.root);if e!=nil{return e}
     a,b:=ftNear{v:&prev.st.view},ftNear{v:&cur.st.view}
     for _,k:=range keys{
      av,okA,e:=a.get(k);if e!=nil{return e};bv,okB,e:=b.get(k);if e!=nil{return e}
      if okA==okB&&bytes.Equal(av,bv){continue}
      ino:=ftKeyIno(k)
      switch k[8]{
      case ftKindEntry:entries[k]=true
      case ftKindInode:
       terminal[ino]=true
       if !okA||!okB{types[ino]=true;continue}
       x,e:=ftDecodeInode(av);if e!=nil{return e};y,e:=ftDecodeInode(bv);if e!=nil{return e};if x.typ!=y.typ{types[ino]=true}
      case ftKindExtent:terminal[ino]=true;content[ino]=true
      default:terminal[ino]=true
      }
     }
     return nil
    }();if e!=nil{return e}
   }
   forceAll:=prev==nil||cur.root.woven!=prev.root.woven||cur.root.meta!=prev.root.meta
   for i,path:=range paths{
    old:=&cache[i];pick:=forceAll
    if !pick{
     for _,k:=range old.entries{if entries[k]{pick=true;break}}
     if !pick{for _,id:=range old.ids{if types[id]{pick=true;break}}}
     if old.event.Found&&terminal[old.event.Info.Ino]{pick=true}
    }
    if !pick{continue}
    stats.Refreshed++
    prior:=old;if forceAll{prior=nil}
    x,e:=ftHistoryResolve(cur,path,prior,content,&stats,maxContentBytes);if e!=nil{return e}
    changed:=prev==nil||!ftHistorySame(old.event,x.event)
    cache[i]=x
    if changed{
     event:=x.event
     // Callbacks own their event slices; do not expose cached xattr bytes.
     event.Xattrs=slices.Clone(event.Xattrs);for j:=range event.Xattrs{event.Xattrs[j].Value=bytes.Clone(event.Xattrs[j].Value)}
     if e=emit(event);e!=nil{return e};stats.Events++
    }
   }
   return nil
  }()
  if e!=nil{cur.Close();return stats,e}
  if prev!=nil{prev.Close()};prev=cur
 }
 return stats,nil
}

'''
part=subprocess.check_output(['gofmt'],input=('package main\n\n'+code).encode()).decode().split('package main\n',1)[1]
marker='// TreeDiff is what differs between two generations of trees, as a CaptureDiff says it of a member.'
assert old.count(marker)==1
new=old.replace(marker,part+marker)
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),new.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
