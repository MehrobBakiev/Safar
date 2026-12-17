import {test,expect} from '@playwright/test';

test('registration, profile, encrypted upload, demo translation, staff review and cabinet',async({page,browser})=>{
  const email=`journey-${Date.now()}@example.test`;
  await page.goto('/en/register');
  await page.getByLabel('Your name').fill('Demo Applicant');
  await page.getByLabel('Email address').fill(email);
  await page.locator('input[name=password]').fill('Safar-Test-Password-2026!');
  await page.getByLabel('I consent to personal data processing').check();
  await page.getByLabel('I consent to preliminary AI document processing').check();
  await page.getByRole('button',{name:'Create account',exact:true}).click();
  await expect(page).toHaveURL(/\/en\/dashboard/);
  await page.goto('/en/profile');
  await page.getByLabel('First name',{exact:true}).fill('Demo');
  await page.getByLabel('Last name',{exact:true}).fill('Applicant');
  await page.getByLabel('Date of birth').fill('2002-04-12');
  await page.getByLabel('Citizenship').fill('Demo country');
  await page.getByRole('button',{name:/^(Continue|Next)$/,exact:true}).click();
  await page.getByRole('combobox',{name:'Education document',exact:true}).selectOption('school');
  await page.getByLabel('Institution',{exact:true}).fill('Demo institution');
  await page.getByLabel('Graduation year').fill('2024');
  await page.getByRole('button',{name:/^(Continue|Next)$/,exact:true}).click();
  await page.locator('form').getByRole('combobox',{name:'Language',exact:true}).selectOption('en');
  await page.getByRole('combobox',{name:'Language proficiency',exact:true}).selectOption('B2');
  await page.getByRole('button',{name:/^(Continue|Next)$/,exact:true}).click();
  await page.getByRole('combobox',{name:'Country',exact:true}).selectOption('sa');
  await page.getByRole('combobox',{name:'Degree level',exact:true}).selectOption('bachelor');
  await page.getByLabel('Field of study').fill('Information technology');
  await page.getByRole('button',{name:/^(Continue|Next)$/,exact:true}).click();
  await page.getByRole('button',{name:'Save changes',exact:true}).click();
  await expect(page.getByRole('status')).toContainText('Profile completed');
  await page.goto('/en/documents');
  await page.getByRole('button',{name:'or browse your files',exact:true}).first().click();
  await page.locator('input[type=file]').setInputFiles({name:'demo-document.png',mimeType:'image/png',buffer:Buffer.from('iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+aYJkAAAAASUVORK5CYII=','base64')});
  await expect(page.getByText('Uploaded',{exact:true})).toBeVisible({timeout:45000});
  await page.getByRole('button',{name:'Preview',exact:true}).click();
  await expect(page.frameLocator('iframe').locator('img')).toHaveJSProperty('naturalWidth',1);
  await page.getByRole('dialog').getByRole('button',{name:'Close',exact:true}).click();
  await page.goto('/en/translations');
  await page.getByRole('button',{name:'Preliminary translation',exact:true}).click();
  await expect(page.locator('.translation-text')).toContainText('prepared sample',{timeout:45000});
  await page.getByRole('button',{name:'Send for review',exact:true}).click();
  await expect(page.getByRole('status')).toContainText('Under review');
  const staff=await browser.newContext();
  const staffPage=await staff.newPage();
  await staffPage.goto('/en/login');
  await staffPage.getByLabel('Email address').fill('docs@safar.demo');
  await staffPage.locator('input[name=password]').fill('Safar-Demo-2026!');
  await staffPage.getByRole('button',{name:'Sign in',exact:true}).click();
  await expect(staffPage).toHaveURL(/\/en\/admin/);
  await staffPage.getByPlaceholder('Search',{exact:true}).fill(email);
  await staffPage.getByRole('row').filter({hasText:email}).getByRole('button',{name:'Preview',exact:true}).click();
  await staffPage.getByLabel('Change status',{exact:true}).selectOption('approved');
  await expect(staffPage.locator('.badge-approved')).toBeVisible();
  await page.goto('/en/documents');
  await expect(page.getByText('Specialist approved',{exact:true})).toBeVisible();
  await staff.close();
});

for(const width of [375,768,1440])test(`public layout and Arabic RTL at ${width}px`,async({page})=>{
  await page.setViewportSize({width,height:960});
  for(const locale of ['en','ru','ar']){
    const errors:string[]=[];page.on('pageerror',e=>errors.push(e.message));
    await page.goto('/'+locale);
    await expect(page.locator('h1')).toBeVisible();
    await expect(page.locator('html')).toHaveAttribute('dir',locale==='ar'?'rtl':'ltr');
    expect(await page.evaluate(()=>document.documentElement.scrollWidth<=window.innerWidth+1)).toBeTruthy();
    expect(errors).toEqual([]);
  }
});

for(const width of [375,768,1440])test(`workspace layout and Arabic RTL at ${width}px`,async({page})=>{
  await page.setViewportSize({width,height:960});
  await page.goto('/en/login');
  await page.getByRole('button',{name:'Explore the demo workspace',exact:true}).click();
  await expect(page).toHaveURL(/\/en\/dashboard/);
  for(const locale of ['en','ar']){
    await page.goto('/'+locale+'/dashboard');
    await expect(page.locator('.timeline-card')).toBeVisible();
    await expect(page.locator('html')).toHaveAttribute('dir',locale==='ar'?'rtl':'ltr');
    expect(await page.evaluate(()=>document.documentElement.scrollWidth<=window.innerWidth+1)).toBeTruthy();
  }
  if(width===1440)await page.screenshot({path:'test-results/dashboard-ar-1440.png',fullPage:true});
});
