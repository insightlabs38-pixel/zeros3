package main

func ma86ReferenceReplay(env *repEnv, root [32]byte) (need repReplayNeeds, err error) {
	reach, err := env.reachable(root)
	if err != nil {
		return need, err
	}
	need.canon = len(reach.Bodies) > 0
	for id, role := range reach.Role {
		if role != repDepRep {
			continue
		}
		obj, err := env.loadRep(id)
		if err != nil {
			return need, err
		}
		if len(obj.Recipe) > 0 && (obj.Kind == repKindParquet && obj.Recipe[0] >= repPQrecipeVersionHard || obj.Kind == repKindSST && obj.Recipe[0] == repSSrecipeVersionHard) {
			need.hard = true
			need.stream = need.stream || obj.Kind == repKindParquet && obj.Recipe[0] == repPQrecipeVersionStream
		}
		if id == root {
			need.codec = obj.Kind == repKindGzip || obj.Kind == repKindZstd || obj.Kind == repKindZip
		}
		need.canon = need.canon || obj.Kind == repKindZip
		need.exe = need.exe || obj.Kind == repKindExe
		need.splice = need.splice || obj.Kind == repKindSplice
		need.bitPatch = need.bitPatch || obj.Kind == repKindBitPatch
		need.translate = need.translate || obj.Kind == repKindDeflateTranslate
		need.translateRelative = need.translateRelative || obj.Kind == repKindDeflateTranslate && len(obj.Recipe) >= 5 && obj.Recipe[4] == translateRelativeMode
		need.hard = need.hard || obj.Kind == repKindSplice && splNeedsHard(env, id, obj)
		switch obj.Kind {
		case repKindGzip:
			g, err := gzipRecipe(obj)
			if err != nil {
				return need, err
			}
			need.seek = need.seek || g.seek != nil
		case repKindZstd:
			_, sizes, rt, err := zstdRecipeReach(obj)
			if err != nil {
				return need, err
			}
			need.seek = need.seek || sizes != nil
			need.reach = need.reach || rt != nil
		}
	}
	return need, nil
}
