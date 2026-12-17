'use client';
import {useCallback,useEffect,useState} from 'react';
import {api} from './api/client';
export function useResource<T>(path:string,poll=false){const [data,setData]=useState<T|null>(null);const [error,setError]=useState('');const reload=useCallback(async()=>{try{const value=await api<T>(path);setData(value);setError('');}catch(e){setError(e instanceof Error?e.message:'unknown');}},[path]);useEffect(()=>{const id=setTimeout(()=>void reload(),0);const interval=poll?setInterval(()=>void reload(),4000):null;return ()=>{clearTimeout(id);if(interval)clearInterval(interval);};},[reload,poll]);return {data,error,reload};}
