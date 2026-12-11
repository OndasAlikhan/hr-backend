#!/usr/bin/env python3
"""Local, read-only Sobes contract simulator. No outgoing network calls."""
import copy,json,os,re,hashlib
from pathlib import Path
from http.server import BaseHTTPRequestHandler,ThreadingHTTPServer
from urllib.parse import urlsplit,parse_qs
ROOT=Path(__file__).resolve().parent
load=lambda n:json.loads((ROOT/'data'/f'{n}.json').read_text(encoding='utf-8'))
VAC=load('vacancies'); CITIES=load('cities'); CATS=load('categories'); PROF=load('vacancy-categories')
TOKEN=os.getenv('MOCK_TOKEN','mock-token'); PORT=int(os.getenv('PORT','4010'))
STATUSES={'PUBLISHED','ARCHIVED','VERIFICATION','DRAFT','APPROVAL','FARMERS_CREATED'}
# Automatically include dictionary rows for additional imported public cities.
known={c['id'] for c in CITIES}
for v in VAC:
 for c in v.get('cities',[]):
  if c['id'] not in known:
   x=copy.deepcopy(CITIES[0]); x.update(id=c['id'],_id=c['id'],name=c['name'],localizedNames={'ru':c['name']},longitude=None,latitude=None,zoom=None); CITIES.append(x);known.add(c['id'])

def extended():
 rows=copy.deepcopy(VAC)
 # Synthetic data only, deliberately marked in titles. Seven isolated cases; base data already exercises pagination.
 for i in range(7):
  v=copy.deepcopy(VAC[i%len(VAC)]); ident=f'feed{i:020x}';v.update(id=ident,_id=ident,vacancyIdNumber=900000+i,name=f'[MOCK] {v["name"]} #{i+1}',responses=0,views=0,stats={'views':0,'responses':0},localizedNames=[{'language':'ru','value':f'[MOCK] {v["name"]} #{i+1}'}]);
  if i==0:v.update(status='ARCHIVED',archivedAt='2026-12-10T00:00:00.000Z')
  elif i==1:v.update(isHidden=True)
  elif i==2:v.update(status='DRAFT')
  elif i==3:v.update(status='PUBLISHED',isDeleted=True)
  elif i==4:v.update(salaryMin=196000,salaryMax=250000,schedule='SHIFT',employment='PART',experience='NOT',name='[MOCK] Консультант салона',city=CITIES[2]['name'],cityId=CITIES[2]['id'],citiesIds=[CITIES[2]['id']],cities=[{'id':CITIES[2]['id'],'name':CITIES[2]['name']}],localizedNames=[{'language':'ru','value':'[MOCK] Консультант салона'}])
  elif i==5:v.update(descriptionMarked='[{"insert":"\\n"}]',localizedDescriptionsMarked=[],address='',localizedAddresses=[])
  elif i==6:v.update(isResumeRequestEnabled=True,isResumeRequired=True,resumeAllowedFormats=['pdf','docx'])
  rows.append(v)
 return rows
EXT=extended()

def pagination(rows,q,extra=True):
 def integer(k,d):
  x=int(q.get(k,[str(d)])[0]);
  if x<1:raise ValueError(f'{k} must be positive')
  return x
 p=integer('page',1);limit=integer('limit',10)
 if limit>1000:raise ValueError('mock limit <= 1000')
 t=len(rows);pages=max(1,(t+limit-1)//limit); d={'docs':rows[(p-1)*limit:p*limit],'totalDocs':t,'limit':limit,'totalPages':pages,'page':p}
 if extra:d.update(pagingCounter=(p-1)*limit+1,hasPrevPage=p>1,hasNextPage=p<pages,prevPage=p-1 if p>1 else None,nextPage=p+1 if p<pages else None)
 return d

def vals(q,k):return [v for s in q.get(k,[])+q.get(k+'[]',[]) for v in s.split(',') if v]
def filter_rows(rows,q,isvac=False):
 rows=list(rows);search=q.get('searchText',[''])[0].strip().casefold()
 if search:rows=[r for r in rows if search in str(r.get('name','')).casefold()]
 if isvac:
  st=vals(q,'statuses')+vals(q,'status');
  if set(st)-STATUSES:raise ValueError('unknown status')
  if st:rows=[v for v in rows if v.get('status') in st]
  cities=set(vals(q,'cityIds'))
  if cities:rows=[v for v in rows if cities.intersection(v.get('citiesIds',[]))]
  for key in ['filialsIds','departmentsIds','divisionsIds','assignedHrUserIds']:
   f=set(vals(q,key)); field='assignedUserId' if key=='assignedHrUserIds' else key
   if f: rows=[v for v in rows if f.intersection([v.get(field)] if isinstance(v.get(field),str) else v.get(field,[]))]
  if 'isBotConfigured' in q:
   flag=q['isBotConfigured'][0].lower()
   if flag not in ('true','false'):raise ValueError('isBotConfigured supports true/false in mock')
   rows=[v for v in rows if bool(v.get('isBotEnabled'))==(flag=='true')]
 sort=q.get('sortField',['_id'])[0]; sv=q.get('sortValue',['1'])[0]
 if sv not in ('1','-1'):raise ValueError('sortValue must be 1 or -1')
 if sort not in ('id','_id','name','createdAt','updatedAt','publishedAt','vacancyIdNumber','status'):raise ValueError('unsupported sortField in mock')
 return sorted(rows,key=lambda v:(v.get(sort) is None, (int(v.get(sort) or 0) if sort=='vacancyIdNumber' else str(v.get(sort) or '').casefold())),reverse=sv=='-1')

class H(BaseHTTPRequestHandler):
 def log_message(self,*a):pass # do not log request bodies or tokens
 def send(self,status,payload,ctype='application/json; charset=utf-8'):
  body=json.dumps(payload,ensure_ascii=False).encode() if not isinstance(payload,bytes) else payload
  self.send_response(status);self.send_header('Content-Type',ctype);self.send_header('Content-Length',str(len(body)));self.send_header('Cache-Control','no-store');self.end_headers();self.wfile.write(body)
 def fail(self,code,msg):self.send(code,{'statusCode':code,'message':msg})
 def scenario(self):
  s=self.headers.get('X-Mock-Scenario','')
  errors={'unauthorized':401,'forbidden':403,'rate-limit':429,'server-error':500,'unavailable':503,'timeout':504}
  if s in errors:self.fail(errors[s],f'Synthetic mock scenario: {s}');return True
  return False
 def auth(self):
  if self.headers.get('Authorization')!=f'Bearer {TOKEN}':self.fail(401,'Mock bearer token required');return False
  return True
 def rows(self):return EXT if self.headers.get('X-Mock-Dataset')=='extended' else VAC
 def do_GET(self):
  u=urlsplit(self.path);p=u.path.rstrip('/') or '/';q=parse_qs(u.query)
  if p=='/health':return self.send(200,{'status':'ok','vacancies':len(VAC),'mode':'offline-mock'})
  if p=='/openapi.json':return self.send(200,(ROOT/'openapi.mock.json').read_bytes())
  if p.startswith('/hr/vacancies') or p=='/hr/categories':
   if not self.auth():return
  if self.scenario():return
  try:
   if p=='/hr/vacancies':
    rows=[] if self.headers.get('X-Mock-Scenario')=='empty' else filter_rows(self.rows(),q,True)
    if self.headers.get('X-Mock-Scenario')=='sparse-list':
     rows=copy.deepcopy(rows)
     for x in rows:x['descriptionMarked']='[{"insert":"\\n"}]';x.pop('localizedDescriptionsMarked',None)
    return self.send(200,pagination(rows,q))
   if p.startswith('/hr/vacancies/'):
    ident=p.split('/')[-1];v=next((x for x in self.rows() if x['id']==ident),None)
    return self.send(200,v) if v else self.fail(404,'Vacancy not found (mock)')
   dictionaries={'/hr/categories':CATS,'/hr/dictionaries/cities':CITIES,'/hr/dictionaries/vacancy-categories':PROF}
   if p in dictionaries:return self.send(200,pagination(filter_rows(dictionaries[p],q),q,p=='/hr/categories'))
   if re.fullmatch(r'/vacancy/\d+(?:/quick-response)?',p):
    n=int(p.split('/')[2]);v=next((x for x in self.rows() if x['vacancyIdNumber']==n and x.get('status')=='PUBLISHED' and not x.get('isHidden') and not x.get('isDeleted')),None)
    if not v:return self.fail(404,'Vacancy unavailable (mock)')
    return self.send(200,{'mock':True,'name':v['name'],'message':'Local placeholder only; never redirects to production'})
   return self.fail(404,'Unsupported mock route')
  except (ValueError,TypeError) as e:return self.fail(400,str(e))
 def do_POST(self):
  # Deliberately only a local simulated quick-response. No persistence of PII.
  if urlsplit(self.path).path!='/api/candidate-crmboard/quick-response':return self.fail(405,'Write routes disabled')
  if self.scenario():return
  try:
   n=int(self.headers.get('Content-Length','0'))
   if not 0<n<=32768:raise ValueError('invalid body length')
   b=json.loads(self.rfile.read(n));
   if not isinstance(b,dict):raise ValueError('expected object')
   v=next((x for x in self.rows() if x['id']==b.get('vacancyId')),None)
   if not v or v.get('status')!='PUBLISHED' or v.get('isHidden') or v.get('isDeleted'):return self.fail(404,'Vacancy unavailable (mock)')
   if v.get('type')!='RESPONSE_FORM':return self.fail(422,'Not a quick-response vacancy (mock)')
   if any(not isinstance(b.get(k),str) or not b[k].strip() for k in ('firstname','lastname','phone')):raise ValueError('firstname, lastname, phone required')
   if not re.fullmatch(r'\+\d{7,15}',b['phone']):raise ValueError('phone must be E.164-like in mock')
   a=b.get('responseFormFieldsAnswers');
   if not isinstance(a,list) or any(not isinstance(x,dict) for x in a):raise ValueError('answers array required')
   if any(not any(x.get('type')==t and x.get('answer')==b[k] for x in a) for t,k in [('FIRST_NAME','firstname'),('LAST_NAME','lastname'),('PHONE','phone')]):raise ValueError('base answers must match top-level fields')
   if v.get('isResumeRequired'):return self.fail(422,'Resume upload not simulated')
   if self.headers.get('X-Mock-Scenario')=='duplicate':return self.fail(409,'Synthetic duplicate')
   return self.send(200,{'mock':True,'success':True,'responseId':'mock-response-'+v['id'][-8:]})
  except (ValueError,TypeError,KeyError) as e:return self.fail(400,str(e))
 def do_PUT(self):self.fail(405,'Write routes disabled')
 do_PATCH=do_DELETE=do_PUT
if __name__=='__main__':
 print(f'Sobes mock: {len(VAC)} source vacancies; {len(EXT)} extended records; listening on {PORT}',flush=True)
 ThreadingHTTPServer((os.getenv('BIND','127.0.0.1'),PORT),H).serve_forever()
