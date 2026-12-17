import {defineConfig,globalIgnores} from 'eslint/config';
import nextVitals from 'eslint-config-next/core-web-vitals';
import nextTs from 'eslint-config-next/typescript';
export default defineConfig([...nextVitals,...nextTs,{files:['**/*.{ts,tsx}'],ignores:['lib/icons.ts'],rules:{'no-restricted-imports':['error',{paths:[{name:'lucide-react',message:'Use the neutral icon whitelist in @/lib/icons.'}]}]}},globalIgnores(['.next/**','next-env.d.ts','lib/api/schema.ts','test-results/**','playwright-report/**'])]);
