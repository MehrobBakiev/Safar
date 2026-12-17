'use client';
import {useLocale,useTranslations} from 'next-intl';
import {useResource} from '@/lib/use-resource';
import {DocumentRecord,EventRecord} from '@/lib/types';
import {Check,Clock} from '@/lib/icons';
import {ErrorBox,Status} from './ui';
const sequence=['checking','uploaded','translating','translated','in_review','approved','certified'];
export function DocumentHistory({doc}:{doc:DocumentRecord}){const t=useTranslations();const locale=useLocale();const {data,error}=useResource<EventRecord[]>(`/documents/${doc.id}/events`);const status=doc.status==='certified'&&!doc.certified?'approved':doc.status;const current=sequence.indexOf(status);return <><div className="document-summary"><strong>{doc.name}</strong><Status status={status}/></div><div className="document-status-flow">{sequence.map((state,i)=><div className={i<=current?'done':''} key={state}><span>{i<current?<Check size={13}/>:i+1}</span><small>{t(state)}</small></div>)}</div>{status==='needs_correction'&&<div className="notice">{t('needs_correction')}</div>}<h3>{t('history')}</h3>{error&&<ErrorBox error={error}/>}<div>{data?.map((event,i)=><div className="history-row" key={i}><Clock size={14}/><span>{t.has(event.to_status)?t(event.to_status):event.to_status}</span><time>{new Intl.DateTimeFormat(locale,{dateStyle:'medium',timeStyle:'short',timeZone:'Europe/Moscow'}).format(new Date(event.created_at))}</time></div>)}</div></>;}
