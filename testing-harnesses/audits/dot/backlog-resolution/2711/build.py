from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
where='func runJournal(args []string) {'
code=r'''// ManifestFormatReport describes an explicit future-writer upgrade, not a
// conversion of any root or manifest already committed to the store.
type ManifestFormatReport struct {
	Store string `json:"store"`
	Previous string `json:"previous"`
	Next string `json:"next"`
	Fence string `json:"fence"`
	WouldChange bool `json:"would_change"`
	Applied bool `json:"applied"`
	Changed bool `json:"changed"`
	ExistingRecordsUnchanged bool `json:"existing_records_unchanged"`
}

func manifestFormatPlan(root string)(ManifestFormatReport,storeFormat,error){
	var rep ManifestFormatReport
	var f storeFormat
	// Do not initialize a missing store or implicitly repair FORMAT.json.
	data,e:=os.ReadFile(filepath.Join(root,"FORMAT.json"))
	if e!=nil{return rep,f,e}
	if e=json.Unmarshal(data,&f);e!=nil{return rep,f,e}
	if !supportedStoreFormat(f.StoreFormatVersion)||f.CDCFormatVersion!=cdcFormatVersion||f.HashAlgorithm!="sha256"{
		return rep,f,errors.New("manifest-format: unsupported existing store format")
	}
	if x:=f.unknownFeature();x!=""{return rep,f,fmt.Errorf("manifest-format: unsupported existing feature %q",x)}
	old:="json"
	switch f.ManifestBinary{
	case "":
	case journalSealAuto:old="zmf2"
	case manifestCompactMarker:old="zmf4"
	default:return rep,f,errors.New("manifest-format: unsupported existing manifest writer marker")
	}
	rep=ManifestFormatReport{Store:f.StoreID,Previous:old,Next:"zmf4",Fence:manifestCompactFeature,
		WouldChange:f.ManifestBinary!=manifestCompactMarker||!slices.Contains(f.Features,manifestCompactFeature),ExistingRecordsUnchanged:true}
	return rep,f,nil
}

func manifestFormatUpgrade(root string,apply bool)(rep ManifestFormatReport,err error){
	rep,_,err=manifestFormatPlan(root)
	if err!=nil||!apply{return rep,err}
	// Take the existing offline ownership locks before reading and replacing
	// FORMAT.json again. No owner open is required, so no journal redo or
	// manifest migration runs as a side effect of changing the policy.
	lock,e:=acquireStoreLock(root,true)
	if e!=nil{return rep,fmt.Errorf("manifest-format requires the offline store: %w",e)}
	defer lock.release()
	writer,e:=flockStore(root,writerLockDir,syscall.LOCK_EX,false)
	if e!=nil{return rep,fmt.Errorf("manifest-format requires the offline writer: %w",e)}
	defer writer.release()
	rep,f,e:=manifestFormatPlan(root)
	if e!=nil{return rep,e}
	if !rep.WouldChange{rep.Applied=true;return rep,nil}
	f.ManifestBinary=manifestCompactMarker
	if !slices.Contains(f.Features,manifestCompactFeature){
		f.Features=append(slices.Clone(f.Features),manifestCompactFeature)
	}
	data,e:=json.MarshalIndent(f,"","  ")
	if e!=nil{return rep,e}
	if e=writeFormatFile(root,data);e!=nil{return rep,e}
	if e=syncDir(root);e!=nil{return rep,e}
	rep.Applied,rep.Changed=true,true
	return rep,nil
}

func runManifestFormat(args []string){
	fs:=flag.NewFlagSet("manifest-format",flag.ExitOnError)
	root:=fs.String("store","./zeros3-data","path to an existing offline store")
	apply:=fs.Bool("apply",false,"upgrade future manifest writes to compact ZMF4 and fence older builds; existing roots and manifest bytes are unchanged")
	fs.Parse(args)
	if fs.NArg()!=0{log.Fatal("zeros3: manifest-format: unexpected arguments")}
	report,err:=manifestFormatUpgrade(*root,*apply)
	if err!=nil{log.Fatalf("zeros3: manifest-format: %v",err)}
	data,_:=json.MarshalIndent(report,"","  ")
	fmt.Println(string(data))
}

'''
assert s.count(where)==1;s=s.replace(where,code+where)
a='''	case "namespace-checkpoint":
		runNamespaceCheckpoint(args)'''
b='''	case "manifest-format":
		runManifestFormat(args)
	case "namespace-checkpoint":
		runNamespaceCheckpoint(args)'''
assert s.count(a)==1;s=s.replace(a,b)
p.write_text(s)
