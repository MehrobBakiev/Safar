import {getRequestConfig} from 'next-intl/server';
export default getRequestConfig(async({requestLocale})=>{const requested=await requestLocale;const locale=requested&&['ru','en','ar'].includes(requested)?requested:'ru';return {locale,messages:(await import(`../messages/${locale}.json`)).default,timeZone:'Europe/Moscow'};});
