import {readFile} from 'node:fs/promises';
const doc=await readFile('docs/release-1.0-checklist.md','utf8');
const items=new Map([...doc.matchAll(/^- \[([ x])\] \*\*([ABCDE]\d+) ([^*]+)\*\*/gm)].map(([,mark,key,label])=>[key,{mark,label}]));
const groups=process.argv.includes('--desktop')?{A:7,B:6,C:4,D:4,E:4}:{A:7,B:6,C:4};
for(const [group,size] of Object.entries(groups))for(let n=1;n<=size;n++){
  const key=group+n;
  const item=items.get(key);
  if(item?.mark==='x')continue;
  console.error(key,item?.label??'Missing checklist item');
  process.exitCode=1;
}
