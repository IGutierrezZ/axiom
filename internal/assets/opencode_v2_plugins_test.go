package assets

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func runV2Plugin(t *testing.T, name, harness string) {
	t.Helper()
	source, err := Read("opencode/plugins-v2/" + name + ".ts")
	if err != nil {
		t.Fatal(err)
	}
	source = strings.Replace(source, `import { spawn } from "node:child_process"`, `const spawn = (...args: any[]) => (globalThis as any).__spawn(...args)`, 1)
	source = strings.Replace(source, `import { Plugin } from "@opencode/plugin"`, `const Plugin = { define: (value: any) => value }`, 1)
	source = strings.Replace(source, `import { execFile } from "node:child_process"`, `const execFile = (...args: any[]) => (globalThis as any).__exec(...args)`, 1)
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "plugin.mts"), []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "harness.mjs"), []byte("import plugin from './plugin.mts'\n"+harness), 0600); err != nil {
		t.Fatal(err)
	}
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node unavailable")
	}
	cmd := exec.Command(node, "--experimental-strip-types", filepath.Join(dir, "harness.mjs"))
	cmd.Env = append(os.Environ(), "CI=0", "GITHUB_ACTIONS=0", "HOME="+dir, "XDG_CONFIG_HOME="+dir, "XDG_DATA_HOME="+dir, "TMPDIR="+dir, "TEMP="+dir, "TMP="+dir)
	if out, err := cmd.CombinedOutput(); err != nil || strings.Contains(string(out), "SECRET") {
		t.Fatalf("V2 harness: %v\n%s", err, out)
	}
}

func TestOpenCodeV2CatalogAndRegistry(t *testing.T) {
	legacy, err := Read("opencode/plugins/skill-registry.ts")
	if err != nil {
		t.Fatal(err)
	}
	native, err := Read("opencode/plugins-v2/skill-registry.ts")
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(legacy, "\n") {
		if strings.HasPrefix(line, "const PROJECT_MARKERS =") && !strings.Contains(native, line) {
			t.Fatal("V2 project marker guard diverged")
		}
	}

	runV2Plugin(t, "model-variants", `
const fs=await import('node:fs/promises');const path=await import('node:path');const os=await import('node:os');const crypto=await import('node:crypto');
const root=await fs.mkdtemp(path.join(os.tmpdir(),'catalog-v2-'));process.env.HOME=root;process.env.USERPROFILE=root;
let signal,wake;const queue=[];let revision=0;let subscribed=false;let refreshSettled=false;
const barrier={type:'test.barrier'};
const location={directory:'/project',workspaceID:'one'};
const ctx={location,model:{async list(){if(!subscribed)throw Error("snapshot before subscription");return {location:{directory:location.directory},data:[{providerID:'openai',id:'model',variants:[{id:revision?'high':'low'}]}]}}},event:{subscribe(opts){signal=opts.signal;signal.addEventListener('abort',()=>wake?.());return {[Symbol.asyncIterator]:async function*(){subscribed=true;while(!signal.aborted){if(!queue.length)await new Promise(r=>wake=r);while(queue.length){const event=queue.shift();yield event;
// The plugin prefetches the next event while it handles one, so resuming after the barrier (not yielding it) means the update queued before it has been fully handled.
if(event===barrier)refreshSettled=true}}}}}}};
const cleanup=await plugin.setup(ctx);
// Poll for the observable condition instead of sleeping a fixed time.
const waitFor=async(label,probe)=>{const deadline=Date.now()+15000;let last;while(Date.now()<deadline){try{if(await probe())return}catch(error){last=error}await new Promise(r=>setTimeout(r,20))}throw Error(label+' timed out'+(last?': '+last.message:''))};
// The plugin writes <cache>.<hex>.tmp and renames it: only published names count.
const dir=path.join(root,'.axiom','cache','opencode-v2');const finals=async()=>(await fs.readdir(dir)).filter(f=>!f.endsWith('.tmp')).sort();
let entry;await waitFor('catalog',async()=>(entry=(await finals())[0])!==undefined);
// Read the published file only while no write is in flight: an open reader can block the atomic replacement on Windows.
const variant=async()=>JSON.parse(await fs.readFile(path.join(dir,entry),'utf8')).openai?.model?.[0];
if(await variant()!=='low')throw Error('initial catalog did not publish low');
revision=1;queue.push({type:'model.updated',location},barrier);wake?.();
await waitFor('refresh',()=>refreshSettled);
if(await variant()!=='high')throw Error('refreshed catalog did not publish high');
if(await fs.stat(path.join(root,'.axiom','cache','model-variants.json')).then(()=>true,()=>false))throw Error('legacy cache overwritten');await cleanup();if(!signal.aborted)throw Error('catalog disposal');
const second=await plugin.setup({location:{...location,workspaceID:'two'},model:ctx.model,event:{subscribe(opts){return {[Symbol.asyncIterator]:async function*(){await new Promise(r=>opts.signal.addEventListener('abort',r))}}}}});
await waitFor('workspace caches',async()=>(await finals()).length===2);await second();await fs.rm(root,{recursive:true});
`)
	runV2Plugin(t, "skill-registry", `
const fs=await import('node:fs/promises');const os=await import('node:os');const path=await import('node:path');const root=await fs.mkdtemp(path.join(os.tmpdir(),'registry-v2-'));await fs.mkdir(path.join(root,'.git'));
const calls=[];globalThis.__exec=(cmd,args,opts,cb)=>{const child={kill(){this.killed=true}};calls.push({cmd,args,opts,child});return child};
const cleanup=await plugin.setup({location:{directory:root,project:{directory:'/wrong'}}});if(calls.length!==1||calls[0].args.at(-1)!==root||calls[0].opts.cwd!==root)throw Error('registry location');await cleanup();if(!calls[0].child.killed)throw Error('registry child cleanup');await plugin.setup({location:{directory:os.homedir()}});if(calls.length!==1)throw Error('home guard');await fs.rm(root,{recursive:true});
`)
}
