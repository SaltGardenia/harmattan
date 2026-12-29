import json,sys,urllib.request as u
name=sys.argv[1]; txt=open(f'cases/{name}.json').read()
body={"cliContext":{"sv":"4.0.1","igs":["https://build.fhir.org/ig/Nigeria-FHIR-Community/NPHCDA-ImmunizationIG/package.tgz"],"txServer":None,"locale":"en"},"filesToValidate":[{"fileName":name+".json","fileContent":txt,"fileType":"json"}]}
r=u.Request('https://validator.fhir.org/validate',data=json.dumps(body).encode(),headers={'Content-Type':'application/json','Accept':'application/json'})
try:
    with u.urlopen(r,timeout=85) as x: d=x.read(); open(f'out/r_{name}.json','wb').write(d); print(name,x.status,len(d))
except Exception as e: print(name,'ERR',e,getattr(e,'read',lambda:b'')()[:300])
