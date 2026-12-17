import fs from 'node:fs';
import path from 'node:path';
const root=process.cwd();
const locales=['ru','en','ar'].map(l=>JSON.parse(fs.readFileSync(path.join(root,'messages',l+'.json'),'utf8')));
const keys=Object.keys(locales[0]).sort().join('|');
for(let i=1;i<3;i++)if(Object.keys(locales[i]).sort().join('|')!==keys)throw Error('Locale keys differ');
function files(dir){return fs.readdirSync(dir,{withFileTypes:true}).flatMap(f=>f.isDirectory()?files(path.join(dir,f.name)):[path.join(dir,f.name)]);}
const source=[...files(path.join(root,'components')),...files(path.join(root,'lib'))].filter(f=>/\.(ts|tsx)$/.test(f)&&!f.endsWith('schema.ts'));
for(const file of source){const text=fs.readFileSync(file,'utf8');if(text.includes("from 'lucide-react'")&&!file.endsWith('/lib/icons.ts'))throw Error('Icon import outside whitelist: '+file);if(/\p{Extended_Pictographic}/u.test(text))throw Error('Emoji in '+file);for(const match of text.matchAll(/\bt\('([^']+)'/g)){if(!locales[0][match[1]])throw Error('Missing translation: '+match[1]);}}
const icons=fs.readFileSync(path.join(root,'lib/icons.ts'),'utf8');if(/\b(User\w*|Users\w*|Contact\w*|Hand\w*|Eye\w*|Ear|Brain|Heart\w*|Bone|Skull|Smile|Frown|Baby|Accessibility|Footprints|Dog|Cat|Bird|Fish|Bug|Rabbit)\b/.test(icons))throw Error('Forbidden icon');
for(let i=0;i<3;i++)for(const [key,value] of Object.entries(locales[i]))if(/\p{Extended_Pictographic}/u.test(value))throw Error('Emoji in locale '+i+': '+key);
console.log(`${Object.keys(locales[0]).length} matching keys across ru/en/ar; icon and content checks passed.`);
