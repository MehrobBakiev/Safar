import {PublicShell} from '@/components/public';
import {Catalog} from '@/components/catalog';
import {countryCodes} from '@/lib/countries';
export default async function Page({searchParams}:{searchParams:Promise<{country?:string|string[]}>}){const requested=(await searchParams).country;const country=typeof requested==='string'&&countryCodes.some(code=>code===requested)?requested:'';return <PublicShell><main className="public-inner"><Catalog initialCountry={country}/></main></PublicShell>;}
