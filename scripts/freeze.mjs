import {readFile,writeFile,mkdir} from 'node:fs/promises';
const {version}=JSON.parse(await readFile('package.json','utf8'));
const previous=await readFile('graphics/version.txt','utf8');
const dir='graphics/versions/'+version;
await mkdir(dir);
await writeFile(dir+'/arc-reactor.js',await readFile('graphics/arc-reactor.js'),{flag:'wx'});
for(const path of ['README.md','graphics/demo.html','cmd/arc-demo/main_test.go']){
  const text=await readFile(path,'utf8');
  await writeFile(path,text.replaceAll('/v/'+previous+'/','/v/'+version+'/')
    .replaceAll('-'+previous+'.tgz','-'+version+'.tgz')
    .replaceAll('ARC REACTOR CORE · '+previous,'ARC REACTOR CORE · '+version)
    .replaceAll('badge/version-'+previous.replaceAll('-','--')+'-', 'badge/version-'+version.replaceAll('-','--')+'-')
    .replaceAll('/releases/tag/v'+previous,'/releases/tag/v'+version)
    .replaceAll('controls.js?v='+previous,'controls.js?v='+version));
}
await writeFile('graphics/version.txt',version);
