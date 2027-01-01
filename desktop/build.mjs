import {packager} from '@electron/packager';
import {readFile} from 'node:fs/promises';
const pkg = JSON.parse(await readFile('package.json','utf8'));
for (const [platform,arch] of [['win32','x64'],['darwin','arm64'],['darwin','x64']]) {
  console.log(await packager({
    dir:'.', out:'out', platform, arch, name:'Arc Reactor',
    electronVersion:pkg.devDependencies.electron, appBundleId:'com.021flow.arcreactor',
    overwrite:true, asar:true, prune:false, ignore:/^\/(node_modules|out|package-lock\.json|build\.mjs|sync\.mjs|check-bundles\.mjs|soak\.ps1|archive\.sh|README\.md)/,
  }));
}
