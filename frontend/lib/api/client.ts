import type {components} from './schema';
export type ApiError=components['schemas']['Error'];
let csrf='';
export function setCSRF(value:string){csrf=value;}
export async function api<T>(path:string,options:RequestInit={}):Promise<T>{const headers=new Headers(options.headers);if(options.body)headers.set('Content-Type','application/json');if(!['GET','HEAD'].includes(options.method||'GET'))headers.set('X-CSRF-Token',csrf);const response=await fetch(`/api${path}`,{...options,credentials:'include',headers});if(!response.ok){const e=await response.json().catch(()=>({code:'connection_error'}));throw new Error(e.code||'connection_error');}if(response.status===204)return undefined as T;return response.json();}
export function putFile(url:string,file:File,progress:(n:number)=>void):Promise<void>{return new Promise((resolve,reject)=>{const xhr=new XMLHttpRequest();xhr.open('PUT',url);xhr.upload.onprogress=e=>{if(e.lengthComputable)progress(Math.round(e.loaded/e.total*100));};xhr.onload=()=>xhr.status>=200&&xhr.status<300?resolve():reject(new Error('upload_failed'));xhr.onerror=()=>reject(new Error('upload_failed'));xhr.send(file);});}
