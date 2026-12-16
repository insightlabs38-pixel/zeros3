from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index('func repMDparseModelRecipe(')
j=s.index('type repMDmodelDecoder',i)
p=s[i:j]
head='func repMDparseModelRecipe(rep *repObject) (*repMDmodelRecipe, error) {'
assert p.count(head)==1
p=p.replace(head,head+'''
    return repMDparseModelRecipeNames(rep,true)
}

func repMDparseModelRecipeNames(rep *repObject, keepNames bool)(*repMDmodelRecipe,error){''')
old='r.Names = append(r.Names, repMDmodelName{int(o), string(b[:l])})'
assert p.count(old)==1
p=p.replace(old,'if keepNames { '+old+' }')
s=s[:i]+p+s[j:]
i=s.index('func repMDReadModelRange(')
j=s.index('func repMDreadMemberRange(',i)
p=s[i:j]
assert p.count('repMDparseModelRecipe(c.Rep)')==1
p=p.replace('repMDparseModelRecipe(c.Rep)','repMDparseModelRecipeNames(c.Rep,false)')
b.write_text(s[:i]+p+s[j:])
