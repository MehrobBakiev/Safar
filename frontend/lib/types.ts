export type Localized=Record<string,string>;
export interface Account{id:string;name:string;email:string;role:string}
export interface Document{id:string;name:string;kind:string;mime:string;size:number;status:string;upload_state:string;error:string;created_at:string;certified:boolean}
export interface Program{id:string;title:Localized;description:Localized;degree:string;language:string;deadline:string|null;is_demo:boolean;university:Localized;country:Localized;country_code?:string}
export interface Application{id:string;status:string;title:Localized;university:Localized;country:Localized;is_demo:boolean;official_reference:string;submitted_at:string|null}
export interface Profile{data:Record<string,string>;step:number;completed:boolean}
export interface Notification{id:string;kind:string;payload:Record<string,string>;read_at:string|null;created_at:string}
export interface DashboardData{profile:Profile;documents:Document[];applications:Application[];timeline:{key:string;state:string}[];notifications:Notification[]}
export interface Event{from_status:string;to_status:string;comment:string;actor_role:string;created_at:string}
export interface Translation{id:string;content:Localized;created_at:string}
export interface DocumentRecord{id:string;name:string;kind:string;mime:string;size:number;status:string;upload_state:string;error:string;certified:boolean;created_at:string}
export interface ApplicationRecord{id:string;title:Localized;university:Localized;country:Localized;status:string;official_reference:string;submitted_at:string|null}
export interface EventRecord{from_status:string;to_status:string;comment:string;actor_role:string;created_at:string}
export interface Plan{id:string;code:string;title:Localized;description:Localized;price:number|null;currency:string}
export function localized(value:Localized|undefined,locale:string){return value?.[locale]||value?.en||'';}

export interface AccountRecord{id:string;email:string;name:string;role:string}
