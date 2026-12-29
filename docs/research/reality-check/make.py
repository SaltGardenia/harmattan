import json,copy,os,sys
src,out=sys.argv[1],sys.argv[2]
P=json.load(open(src+'/example/Patient-patient-001.json')); I=json.load(open(src+'/example/Immunization-immunization-001.json'))
for r in (P,I): r.pop('text',None)
CS='https://nphcda.gov.ng/ig/ValueSet/patient-identifier-cs'
def ident(code,val): return {"type":{"coding":[{"system":CS,"code":code}]},"system":CS,"value":val}
P.pop('link',None); P.pop('contact',None); P['identifier']=[ident('NIN','12345678901')]
I.pop('extension',None); I.pop('reaction',None); I['protocolApplied']=[{"series":"RI Infant","doseNumberPositiveInt":1}]
I['patient']={"reference":"Patient/patient-001"}; I.pop('performer',None); I.pop('manufacturer',None)
cases=[]
def add(name,want,why,base,fn):
    r=copy.deepcopy(base); fn(r); r['id']=name; json.dump(r,open(f'{out}/{name}.json','w'),indent=1); cases.append(dict(name=name,want=want,why=why))
def s(k,v): return lambda r: r.__setitem__(k,v)
nop=lambda r:None
add('p00-ordinary-child','accept','control',P,nop)
def unnamed(r): r['name']=[{"family":"Okafor"}]; r['identifier']=[ident('MOBILE','08031234567')]; r['birthDate']='2026-12-20'
add('p01-newborn-not-yet-named','accept','vaccinated before naming',P,unnamed)
add('p02-single-name-adult','accept','person uses one name',P,s('name',[{"family":"Hauwa"}]))
add('p03-no-id-at-all','accept','no NIN, card or phone',P,lambda r:r.pop('identifier'))
add('p04-nin-10-digits','reject','NIN must have 11 digits',P,s('identifier',[ident('NIN','1234567890')]))
add('p05-nin-has-letters','reject','NIN must be digits',P,s('identifier',[ident('NIN','1234567890A')]))
def mism(r): r['address'][0].update(state='KD',district='en-aninri')
add('p06-lga-in-wrong-state','reject','Aninri is in Enugu, not Kaduna',P,mism)
add('p07-born-in-future','reject','birth date 2031',P,s('birthDate','2031-01-01'))
add('p08-made-up-lga','reject','control: LGA not in national list',P,lambda r:r['address'][0].update(district='en-nowhere'))
add('i00-ordinary-dose','accept','control',I,nop)
add('i01-paper-record-no-lot','accept','old paper card has no lot number',I,lambda r:(r.pop('lotNumber'),r.pop('expirationDate')))
add('i02-expired-vaccine-used','reject','given after expiry date',I,s('expirationDate','2024-01-31'))
add('i03-dose-in-future','reject','given in 2031',I,s('occurrenceDateTime','2031-08-10T09:35:00+01:00'))
add('i04-made-up-vaccine','reject','control: vaccine not in national list',I,lambda r:r['vaccineCode']['coding'][0].update(code='NOPE'))
json.dump(cases,open(out+'/../cases.json','w'),indent=1); print(len(cases),'cases')
