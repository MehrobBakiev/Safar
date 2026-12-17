import type {Metadata} from 'next';
import {NextIntlClientProvider} from 'next-intl';
import {setRequestLocale} from 'next-intl/server';
import {notFound} from 'next/navigation';
import '@fontsource/manrope/400.css';
import '@fontsource/manrope/500.css';
import '@fontsource/manrope/600.css';
import '@fontsource/manrope/700.css';
import '@fontsource/manrope/800.css';
import '@fontsource/ibm-plex-sans-arabic/400.css';
import '@fontsource/ibm-plex-sans-arabic/600.css';
import '../globals.css';
export const metadata:Metadata={title:'SAFAR — Your education journey',description:'A considered path to international education. Applicant workspace, documents and applications.'};
export default async function Layout({children,params}:{children:React.ReactNode;params:Promise<{locale:string}>}){const {locale}=await params;if(!['ru','en','ar'].includes(locale))notFound();setRequestLocale(locale);const messages=(await import(`../../messages/${locale}.json`)).default;return <html lang={locale} dir={locale==='ar'?'rtl':'ltr'}><body><NextIntlClientProvider locale={locale} messages={messages} timeZone="Europe/Moscow">{children}</NextIntlClientProvider></body></html>;}
