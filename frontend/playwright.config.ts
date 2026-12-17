import {defineConfig} from '@playwright/test';
export default defineConfig({testDir:'./tests',workers:1,timeout:90000,expect:{timeout:15000},use:{actionTimeout:15000,baseURL:process.env.E2E_BASE_URL||'http://localhost:3000',trace:'retain-on-failure',screenshot:'only-on-failure'},reporter:[['list'],['html',{open:'never'}]]});
