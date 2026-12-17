import {PublicShell} from '@/components/public';
import {ProgramDetail} from '@/components/catalog';
export default async function Page({params}:{params:Promise<{id:string}>}){const {id}=await params;return <PublicShell><main className="public-inner"><ProgramDetail id={id}/></main></PublicShell>;}
