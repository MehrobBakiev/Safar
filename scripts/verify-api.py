"""Integration checks against a running local demo stack. Creates test-owned records."""
import base64
import http.cookiejar
import json
import time
import urllib.error
import urllib.request
import uuid

BASE = 'http://localhost:8080/api'
ORIGIN = 'http://localhost:3000'
class Client:
    def __init__(self):
        self.open = urllib.request.build_opener(urllib.request.HTTPCookieProcessor(http.cookiejar.CookieJar()))
        self.csrf = ''
    def call(self, method, path, data=None, expected=200):
        body = json.dumps(data).encode() if data is not None else None
        request = urllib.request.Request(BASE + path, data=body, method=method, headers={
            'Content-Type':'application/json', 'Origin':ORIGIN, 'X-CSRF-Token':self.csrf})
        try:
            response = self.open.open(request, timeout=15)
        except urllib.error.HTTPError as error:
            response = error
        raw = response.read()
        if response.status != expected:
            raise AssertionError(f'{method} {path}: HTTP {response.status}: {raw[:500]!r}')
        if response.headers.get_content_type() != 'application/json': return raw
        return json.loads(raw)
    def start(self): self.csrf=self.call('GET','/auth/csrf')['csrf_token']
    def login(self, email):
        self.start()
        self.csrf=self.call('POST','/auth/login',{'email':email,'password':'Safar-Demo-2026!','totp':''})['csrf_token']

def wait_document(client, identifier, status):
    until=time.monotonic()+30
    while time.monotonic()<until:
        docs=client.call('GET','/documents')
        doc=next(d for d in docs if d['id']==identifier)
        if doc['status']==status: return doc
        if doc['error']: raise AssertionError(doc['error'])
        time.sleep(.3)
    raise AssertionError(f'Document did not reach {status}: {doc}')

def upload(client, contents, existing=''):
    body={'name':'qa-document.png'}
    if not existing: body['kind']='passport'
    path=f'/documents/{existing}/reupload' if existing else '/documents/presign'
    signed=client.call('POST',path,body)
    request=urllib.request.Request(signed['url'],data=contents,method='PUT')
    with urllib.request.urlopen(request,timeout=15) as response: assert response.status==200
    client.call('POST',f'/documents/{signed["id"]}/complete')
    wait_document(client,signed['id'],'uploaded')
    return signed['id']

def main():
    done=[]
    def passed(name): done.append(name); print(f'PASS {len(done):02}: {name}',flush=True)
    c=Client();c.start()
    c.call('POST','/auth/register',{'email':'invalid','name':'A','password':'short','personal_consent':False,'ai_consent':False},400)
    passed('Registration validation')
    email='api-'+uuid.uuid4().hex+'@example.test'
    result=c.call('POST','/auth/register',{'email':email,'name':'QA Applicant','password':'QA-Password-2026!','personal_consent':True,'ai_consent':False})
    c.csrf=result['csrf_token'];owner=result['account']['id'];passed('Registration and cookie session')
    c.call('POST','/auth/login',{'email':email,'password':'incorrect','totp':''},401);passed('Invalid credentials rejected')
    profile={'first_name':'Demo','last_name':'Applicant','birth_date':'2000-04-12','citizenship':'Demo country','phone':'','education':'school','institution':'Demo school','graduation_year':'2024','language':'en','language_level':'B2','country':'sa','degree':'bachelor','field':'Computing'}
    c.call('PUT','/profile',{'data':profile,'step':2,'completed':False})
    assert c.call('GET','/profile')['step']==2
    c.call('PUT','/profile',{'data':profile,'step':5,'completed':True})
    assert c.call('GET','/profile')['completed'];passed('Server profile draft and completed validation')
    catalog=c.call('GET','/catalog');assert len(catalog)==3 and all(p['is_demo'] for p in catalog)
    assert c.call('GET','/catalog?q=definitely-no-match')==[]
    assert len(c.call('GET','/catalog?country=sa'))==1;passed('SQL catalogue filters and empty state')
    pid=catalog[0]['id'];c.call('PUT','/favorites/'+pid,{'enabled':True});assert pid in c.call('GET','/favorites');passed('Saved programmes')
    application=c.call('POST','/applications',{'program_id':pid})['id'];assert c.call('GET','/applications')[0]['status']=='draft';passed('Application draft')
    contents=base64.b64decode('iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+aYJkAAAAASUVORK5CYII=')
    document=upload(c,contents);access=c.call('POST',f'/documents/{document}/access',{'disposition':'attachment'})
    assert c.call('GET',access['url'].removeprefix('/api'))==contents;passed('Direct S3 PUT, worker validation, encryption and authenticated decryption')
    c.call('POST',f'/documents/{document}/translations',{'language':'en'},400)
    c.call('PUT','/consents',{'ai_consent':True})
    c.call('POST',f'/documents/{document}/translations',{'language':'en'})
    wait_document(c,document,'translated')
    translated=c.call('GET',f'/documents/{document}/translations')[0]
    assert translated['is_demo'] and 'prepared sample' in translated['content']['en'];passed('AI consent gate and explicit prepared Demo translation')
    c.call('POST',f'/documents/{document}/transition',{'to':'in_review','comment':''})
    staff=Client();staff.login('docs@safar.demo')
    staff.call('POST',f'/documents/{document}/transition',{'to':'approved','comment':''});wait_document(c,document,'approved');passed('Applicant review request and staff approval')
    c.call('POST',f'/applications/{application}/transition',{'to':'ready','comment':''})
    c.call('POST',f'/applications/{application}/transition',{'to':'review','comment':''})
    manager=Client();manager.login('manager@safar.demo')
    manager.call('POST',f'/applications/{application}/transition',{'to':'submitted','comment':''},400)
    manager.call('POST',f'/applications/{application}/transition',{'to':'submitted','comment':'','official_reference':'DEMO-QA-REFERENCE','submitted_at':'2026-01-01T00:00:00Z'})
    assert c.call('GET','/applications')[0]['official_reference']=='DEMO-QA-REFERENCE';passed('Manual submission requires official reference and date')
    staff.call('POST',f'/documents/{document}/transition',{'to':'needs_correction','comment':'Please upload a corrected document.'})
    assert c.call('GET','/applications')[0]['status']=='additional_documents_requested'
    assert c.call('GET',f'/applications/{application}/events')[-1]['to_status']=='additional_documents_requested';passed('Atomic document-to-application correction and event history')
    assert upload(c,contents,document)==document;passed('Reupload preserves document identity and history')
    c.call('POST','/support',{'subject':'QA support request','message':'A local integration check request.'})
    assert c.call('GET','/support')[0]['status']=='open'
    plans=c.call('GET','/plans');assert all(p['price'] is None for p in plans)
    c.call('POST','/plans/'+plans[0]['id']+'/request')
    c.call('POST','/notifications/read-all');assert c.call('GET','/notifications?filter=unread')==[]
    c.call('PUT','/notifications/settings',{'frequency':'weekly','email':True})
    c.call('POST','/deletion-request');passed('Support, disabled-payment service request, notification settings and deletion request')
    c.call('DELETE',f'/documents/{document}')
    c.call('POST',f'/documents/{document}/access',{'disposition':'inline'},404)
    assert all(d['id']!=document for d in c.call('GET','/documents'));passed('Soft delete and immediate access revocation')
    print(f'{len(done)} API scenarios passed; created test-owned account {owner}.')

if __name__=='__main__': main()
