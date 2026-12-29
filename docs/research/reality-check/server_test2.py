# Nigerian clinic situations against a stock FHIR server: plain use, then the standard's own safety features.
import json,sys,time,urllib.request as u,urllib.error
B='http://127.0.0.1:18080/fhir/'; RUN=sys.argv[1]; res=[]
X='https://example.org/ids/'; VAC='https://nphcda.gov.ng/ig/CodeSystem/ng-vaccine-local'
def call(m,p,b=None,h={}):
    r=u.Request(B+p,method=m,data=json.dumps(b).encode() if b is not None else None,headers={'Content-Type':'application/fhir+json','Cache-Control':'no-cache',**h})
    try:
        with u.urlopen(r,timeout=30) as x: return x.status,json.loads(x.read() or b'{}')
    except urllib.error.HTTPError as e:
        t=e.read()
        try: return e.code,json.loads(t or b'{}')
        except ValueError: return e.code,{}
n=[0]
def phone(): n[0]+=1; return f'080{RUN}{n[0]:05d}'
def total(q): return call('GET',q+'&_summary=count')[1].get('total')
def pat(tag,given,ph,dob='2024-03-02',extra=()): return {"resourceType":"Patient","identifier":[{"system":X+"mobile","value":ph},*extra],"name":[{"family":f"Zz{tag}{RUN}","given":[given]}],"gender":"male","birthDate":dob}
def imm(ref,when,dose,ident=None):
    r={"resourceType":"Immunization","status":"completed","vaccineCode":{"coding":[{"system":VAC,"code":"IMMZ.Z.DE4"}]},"patient":{"reference":ref},"occurrenceDateTime":when,"protocolApplied":[{"doseNumberPositiveInt":dose}]}
    if ident: r["identifier"]=[{"system":X+"dose","value":ident}]
    return r
def rec(name,mode,ok,got): res.append(dict(name=name,mode=mode,handled=bool(ok),got=got)); print(f"{'HANDLED' if ok else 'GAP    '} {name} [{mode}] {got}")
def new(tag,given='Ada',**k): p=phone(); return p,call('POST','Patient',pat(tag,given,p,**k))[1]['id']
T='2026-08-10T09:35:00+01:00'
# 1 repeated upload after dropped connection
for mode in('plain','safe'):
    p=phone(); h={'If-None-Exist':f'identifier={X}mobile|{p}'} if mode=='safe' else {}
    b=pat('Retry'+mode,'Chidi',p); s=[call('POST','Patient',b,h)[0] for _ in 'ab']; c=total(f'Patient?family=ZzRetry{mode}{RUN}'); rec('same upload sent twice',mode,c==1,f'statuses {s}, copies {c}')
# 2 twins on mother phone: safe retry keyed on phone, then on phone+name
for mode,q in(('safe, by phone',''),('safe, by phone and name','&given=')):
    p=phone(); tag='Twin'+('B' if q else 'A')
    s=[call('POST','Patient',pat(tag,g,p),{'If-None-Exist':f'identifier={X}mobile|{p}'+(q+g if q else '')})[0] for g in('Taiwo','Kehinde')]; c=total(f'Patient?family=Zz{tag}{RUN}'); rec('twins sharing one phone',mode,c==2,f'statuses {s}, children stored {c} of 2')
# 3 newborn first recorded as Baby, returns with a name
p=phone(); [call('POST','Patient',pat('Name',g,p,dob='2026-08-01'),{'If-None-Exist':f'identifier={X}mobile|{p}&given={g}'}) for g in('Baby','Emeka')]
c=total(f'Patient?family=ZzName{RUN}'); rec('baby returns after naming','safe, by phone and name',c==1,f'records for one child {c}')
# 4 vaccine arrives before patient
s,r=call('POST','Immunization',imm(f'Patient/late{RUN}',T,1)); rec('vaccine record arrives first','plain',s in(200,201),f'status {s}')
p=phone(); b={"resourceType":"Bundle","type":"transaction","entry":[{"fullUrl":"urn:uuid:11111111-1111-4111-8111-111111111111","resource":pat('Late','Ada',p),"request":{"method":"POST","url":"Patient"}},{"resource":imm('urn:uuid:11111111-1111-4111-8111-111111111111',T,1),"request":{"method":"POST","url":"Immunization"}}]}
s,_=call('POST','',b); rec('vaccine record arrives first','safe, sent together',s==200,f'status {s}')
# 5 one dose entered by two clinics
_,i=new('Dose'); [call('POST','Immunization',imm('Patient/'+i,t,1)) for t in(T,'2026-08-10T11:02:00+01:00')]; c=total(f'Immunization?patient=Patient/{i}'); rec('one dose entered at two clinics','plain',c==1,f'first doses {c}')
_,i=new('DoseS'); [call('POST','Immunization',imm('Patient/'+i,t,1,k),{'If-None-Exist':f'identifier={X}dose|{k}'}) for t,k in((T,f'clinicA-{RUN}'),('2026-08-10T11:02:00+01:00',f'clinicB-{RUN}'))]; c=total(f'Immunization?patient=Patient/{i}'); rec('one dose entered at two clinics','safe, each clinic own number',c==1,f'first doses {c}')
# 6 impossible histories: is anything warned about?
def warned(r): return any(x.get('severity') in('warning','error') for x in r.get('issue',[]))
for nm,dob,when,dose in(('dose 3 with no dose 1 or 2','2024-03-02',T,3),('dose given before birth','2026-09-01',T,1),('dose dated 2031','2024-03-02','2031-08-10T09:35:00+01:00',1)):
    _,i=new('Hist',dob=dob); s,r=call('POST','Immunization',imm('Patient/'+i,when,dose),{'Prefer':'return=OperationOutcome'}); rec(nm,'plain',s>=400 or warned(r),f'status {s}, warning {warned(r)}')
# 7 stale offline edit
for mode in('plain','safe'):
    _,i=new('Stale'+mode,'Old'); old=call('GET','Patient/'+i)[1]; v=old['meta']['versionId']; newer=json.loads(json.dumps(old)); newer['name'][0]['given']=['Corrected']; call('PUT','Patient/'+i,newer)
    s,_=call('PUT','Patient/'+i,old,{'If-Match':f'W/"{v}"'} if mode=='safe' else {}); g=call('GET','Patient/'+i)[1]['name'][0]['given'][0]; rec('old edit arrives after a newer one',mode,g=='Corrected',f'status {s}, name now {g}')
# 8 power cut: one bad record inside a clinic day upload
for mode in('batch','transaction'):
    ps=[phone() for _ in range(3)]; e=[{"resource":pat('Day'+mode,'P'+str(k),p),"request":{"method":"POST","url":"Patient"}} for k,p in enumerate(ps)]; e[1]={"resource":imm(f'Patient/missing{RUN}',T,1),"request":{"method":"POST","url":"Immunization"}}
    s,_=call('POST','',{"resourceType":"Bundle","type":mode,"entry":e}); c=total(f'Patient?family=ZzDay{mode}{RUN}'); rec('one bad record in a day of uploads',mode,c==2,f'status {s}, good records kept {c} of 2')
json.dump(res,open(f'{sys.argv[2]}/server_{RUN}.json','w'),indent=1); print('handled',sum(r['handled'] for r in res),'of',len(res))
