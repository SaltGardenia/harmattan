# replays Nigerian clinic situations against a stock open-source FHIR server (HAPI)
import json,urllib.request as u,urllib.error,sys
B='http://127.0.0.1:18080/fhir/'
def call(m,p,b=None,h={}):
    r=u.Request(B+p,method=m,data=json.dumps(b).encode() if b else None,headers={'Content-Type':'application/fhir+json','Cache-Control':'no-cache',**h})
    try:
        with u.urlopen(r,timeout=30) as x: return x.status,json.loads(x.read() or b'{}')
    except urllib.error.HTTPError as e: return e.code,json.loads(e.read() or b'{}')
def count(q): return call('GET',q+'&_summary=count')[1].get('total')
def pat(fam,given,phone,dob='2024-03-02',nin=None):
    ids=[{"system":"https://example.org/ids/mobile","value":phone}]+([{"system":"https://example.org/ids/nin","value":nin}] if nin else [])
    return {"resourceType":"Patient","identifier":ids,"name":[{"family":fam,"given":[given]}],"gender":"male","birthDate":dob}
def imm(pid,when,dose): return {"resourceType":"Immunization","status":"completed","vaccineCode":{"coding":[{"system":"https://nphcda.gov.ng/ig/CodeSystem/ng-vaccine-local","code":"IMMZ.Z.DE4"}]},"patient":{"reference":pid},"occurrenceDateTime":when,"protocolApplied":[{"doseNumberPositiveInt":dose}]}
print('1 same upload sent twice after a dropped connection')
p=pat('Testone','Chidi','08030000001'); a=call('POST','Patient',p)[0]; b=call('POST','Patient',p)[0]; print('  statuses',a,b,'copies stored:',count('Patient?family=Testone'))
print('1b same, with the standard safe-retry header')
p=pat('Testsafe','Chidi','08030000009'); h={'If-None-Exist':'identifier=https://example.org/ids/mobile|08030000009'}
a=call('POST','Patient',p,h)[0]; b=call('POST','Patient',p,h)[0]; print('  statuses',a,b,'copies stored:',count('Patient?family=Testsafe'))
print('2 twins sharing the mother phone, safe-retry keyed on phone')
h={'If-None-Exist':'identifier=https://example.org/ids/mobile|08030000002'}
a=call('POST','Patient',pat('Testtwin','Taiwo','08030000002'),h)[0]; b=call('POST','Patient',pat('Testtwin','Kehinde','08030000002'),h)[0]; print('  statuses',a,b,'children stored:',count('Patient?family=Testtwin'),'of 2')
print('3 vaccine record arrives before the patient record')
s,r=call('POST','Immunization',imm('Patient/late-arrival','2026-08-10T09:35:00+01:00',1)); print('  status',s,(r.get('issue') or [{}])[0].get('diagnostics','')[:140])
print('4 same dose entered at two clinics')
s,r=call('POST','Patient',pat('Testdose','Ada','08030000004')); pid='Patient/'+r['id']
x=call('POST','Immunization',imm(pid,'2026-08-10T09:35:00+01:00',1))[0]; y=call('POST','Immunization',imm(pid,'2026-08-10T11:02:00+01:00',1))[0]; print('  statuses',x,y,'first doses stored:',count('Immunization?patient='+pid))
print('5 dose 3 recorded with no dose 1 or 2'); s,r=call('POST','Patient',pat('Testthird','Bola','08030000005')); print('  status',call('POST','Immunization',imm('Patient/'+r['id'],'2026-08-10T09:35:00+01:00',3))[0])
print('6 an old offline edit overwrites a newer one')
s,r=call('POST','Patient',pat('Teststale','Old','08030000006')); i=r['id']; new=dict(r); new['name']=[{"family":"Teststale","given":["Corrected"]}]; call('PUT','Patient/'+i,new)
old=dict(r); old['name']=[{"family":"Teststale","given":["Old"]}]; s=call('PUT','Patient/'+i,old)[0]; print('  plain update status',s,'name now:',call('GET','Patient/'+i)[1]['name'][0]['given'][0])
s=call('PUT','Patient/'+i,old,{'If-Match':'W/"1"'})[0]; print('  with version check, status',s)
