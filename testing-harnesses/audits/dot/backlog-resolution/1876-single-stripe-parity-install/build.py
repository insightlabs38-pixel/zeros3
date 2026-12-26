from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def repl(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b)
sig='func recoverPackParity(pack io.ReaderAt, packSize int64, sidecar io.Reader, sideSize int64, dst io.Writer) (packParityReport, error) {'
repl(sig,sig+'''
 return recoverPackParityKeep(pack,packSize,sidecar,sideSize,dst,nil)
}

// For a single stripe, retain the already read and fully verified recovered
// bytes only when an install needs them. The normal streaming output stays
// identical; no prefix is ever read again to construct the staged file.
func recoverPackParityKeep(pack io.ReaderAt, packSize int64, sidecar io.Reader, sideSize int64, dst io.Writer, retained *[]byte) (packParityReport,error) {''')
repl('''if size < packFixedBytes || sideSize != packParitySize(size) || packSize > size {''','''if size < packFixedBytes || sideSize != packParitySize(size) || packSize > size || retained != nil && size > packParityStripe {''')
repl('''return packParityReport{PackBytes: size, SidecarBytes: sideSize, PackSHA256: hex.EncodeToString(expected[:]), RestoredBlocks: restored}, nil''','''if retained != nil && restored != 0 { *retained=stripe[:size] }
 return packParityReport{PackBytes: size, SidecarBytes: sideSize, PackSHA256: hex.EncodeToString(expected[:]), RestoredBlocks: restored}, nil''')
a=s.index('func installPackParity(');b=s.index('\n// locRec',a)
old=s[a:b]
helper='''// verifySingleStripeInstall validates exactly the sidecar and recovered
// bytes. A healthy immutable pack receives the same native pack proof as
// the old stage, without creating/writing that disposable file.
func verifySingleStripeInstall(pack,sidecar string)(report packParityReport,retained []byte,err error) {
 f,err:=openPackScan(pack);if err!=nil{return report,nil,err};defer f.Close()
 p,err:=os.Open(sidecar);if err!=nil{return report,nil,err};defer p.Close()
 fi,err:=f.Stat();if err!=nil{return report,nil,err}; pi,err:=p.Stat();if err!=nil{return report,nil,err}
 report,err=recoverPackParityKeep(f,fi.Size(),p,pi.Size(),io.Discard,&retained)
 if err!=nil{return report,nil,err}
 if report.RestoredBlocks==0 {
  info,_,err:=verifyPackFile(pack);if err!=nil{return report,nil,err}
  report.PackID=info.id
 }
 return report,retained,nil
}

'''
needle='''stage, err := os.MkdirTemp(parent, ".parity-stage-")'''
new='''pi,err:=os.Stat(sidecar)
 if err!=nil{return report,err}
 single:=info.Size() <= packParityStripe && pi.Size() <= packParitySize(packParityStripe)
 var retained []byte
 if single {
  report,retained,err=verifySingleStripeInstall(pack,sidecar)
  if err!=nil{return report,err}
  if report.RestoredBlocks==0 {
   if report.PackID!=packID{return report,errors.New("parity output belongs to a different pack")}
   return report,nil
  }
 }
 stage, err := os.MkdirTemp(parent, ".parity-stage-")'''
assert old.count(needle)==1;out=old.replace(needle,new)
needle='''report, err = restorePackParity(pack, sidecar, recovered)'''
new='''if single {
  report,err=stagePackParityOutput(recovered,func(dst *os.File)(packParityReport,error){
   if int64(len(retained))!=report.PackBytes{return report,errors.New("missing recovered stripe")}
   n,err:=dst.Write(retained)
   if err==nil && n!=len(retained){err=io.ErrShortWrite}
   return report,err
  },true)
 } else { report,err=restorePackParity(pack,sidecar,recovered) }'''
assert out.count(needle)==1
s=s[:a]+helper+out.replace(needle,new)+s[b:]
Path(sys.argv[2]).write_text(s)
Path(sys.argv[3]).write_text('package main\nimport ("os";"path/filepath";"encoding/hex";"errors")\n'+old.replace('func installPackParity(', 'func stockInstallPackParity1876('))
