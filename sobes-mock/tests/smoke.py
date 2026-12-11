#!/usr/bin/env python3
import unittest, subprocess, time, json, os, sys, urllib.request, urllib.error, pathlib, socket
ROOT=pathlib.Path(__file__).resolve().parents[1]
class Smoke(unittest.TestCase):
 @classmethod
 def setUpClass(c):
  with socket.socket() as s:s.bind(('127.0.0.1',0));port=s.getsockname()[1]
  c.base=f'http://127.0.0.1:{port}';c.proc=subprocess.Popen([sys.executable,str(ROOT/'server.py')],env={**os.environ,'PORT':str(port),'BIND':'127.0.0.1','MOCK_TOKEN':'mock-token'},stdout=subprocess.PIPE,stderr=subprocess.PIPE)
  for _ in range(60):
   try:
    if c.call('/health')[0]==200:return
   except OSError:pass
   time.sleep(.1)
  c.proc.kill();raise RuntimeError('mock server failed to start')
 @classmethod
 def tearDownClass(c):c.proc.terminate();c.proc.communicate(timeout=5)
 @classmethod
 def call(c,path,headers=None,body=None,auth=True):
  h={'Authorization':'Bearer mock-token'} if auth else {};h.update(headers or {})
  if body is not None:h['Content-Type']='application/json'
  r=urllib.request.Request(c.base+path,headers=h,data=json.dumps(body).encode() if body is not None else None)
  try:
   with urllib.request.urlopen(r,timeout=3) as res:return res.status,json.load(res)
  except urllib.error.HTTPError as e:return e.code,json.load(e)
 def test_default_pagination(self):
  a=self.call('/hr/vacancies?page=1&limit=10&status=PUBLISHED')[1];b=self.call('/hr/vacancies?page=2&limit=10&status=PUBLISHED')[1]
  self.assertEqual(a['totalDocs'],len(json.loads((ROOT/'data/vacancies.json').read_text())));self.assertTrue(a['hasNextPage']);self.assertEqual(a['nextPage'],2);self.assertEqual(len(a['docs']),10);self.assertFalse({v['id'] for v in a['docs']}&{v['id'] for v in b['docs']})
 def test_contract_vacancies(self):
  _,d=self.call('/hr/vacancies?limit=1000');self.assertTrue(d['docs'])
  for v in d['docs']:
   self.assertEqual(v['id'],v['_id']);self.assertEqual(v['status'],'PUBLISHED');self.assertFalse(v['isHidden']);self.assertFalse(v['isDeleted']);self.assertIsInstance(json.loads(v['descriptionMarked']),list);self.assertEqual([c['id'] for c in v['cities']],v['citiesIds']);self.assertNotIn('scoringProps',v);self.assertNotIn('logsHistory',v);self.assertEqual(self.call('/hr/vacancies/'+v['id'])[1]['id'],v['id'])
 def test_full_snapshot(self):
  manifest=json.loads((ROOT/'data/source-manifest.json').read_text());self.assertTrue(manifest['complete']);self.assertEqual(manifest['totalDocs'],155)
  a=self.call('/hr/vacancies?limit=100&page=1&status=PUBLISHED')[1];b=self.call('/hr/vacancies?limit=100&page=2&status=PUBLISHED')[1]
  self.assertEqual([len(a['docs']),len(b['docs'])],[100,55]);self.assertEqual(a['totalDocs'],155);self.assertEqual(b['totalPages'],2);self.assertFalse(b['hasNextPage']);self.assertEqual(len({v['id'] for v in a['docs']+b['docs']}),155)
  self.assertEqual(sum('salaryMin' in v or 'salaryMax' in v for v in a['docs']+b['docs']),18)
  self.assertEqual(sum(v['currencyCode']=='RUB' for v in a['docs']+b['docs']),12)
 def test_pagination_extended(self):
  h={'X-Mock-Dataset':'extended'};a=self.call('/hr/vacancies?limit=100&page=1',h)[1];b=self.call('/hr/vacancies?limit=100&page=2',h)[1];self.assertEqual(len(a['docs']),100);self.assertEqual(a['totalDocs'],100+len(b['docs']));self.assertFalse(b['hasNextPage']);self.assertFalse({v['id'] for v in a['docs']}&{v['id'] for v in b['docs']})
 def test_filters(self):
  h={'X-Mock-Dataset':'extended'};v=self.call('/hr/vacancies?status=ARCHIVED',h)[1]['docs'];self.assertTrue(v);self.assertTrue(all(x['status']=='ARCHIVED' for x in v));d=self.call('/hr/vacancies?searchText=%D1%82%D0%B0%D1%80%D0%B8%D1%84%D0%B8%D0%BA%D0%B0%D1%86%D0%B8%D0%B8')[1];self.assertTrue(d['docs']);city='629856c3d77b67970227dc00';a=self.call('/hr/vacancies?cityIds='+city)[1];self.assertTrue(a['docs']);self.assertTrue(all(city in x['citiesIds'] for x in a['docs']))
 def test_auth_errors(self):
  self.assertEqual(self.call('/hr/vacancies',auth=False)[0],401);self.assertEqual(self.call('/hr/vacancies?limit=0')[0],400);self.assertEqual(self.call('/hr/vacancies/nonexistent')[0],404);self.assertEqual(self.call('/hr/vacancies',{'X-Mock-Scenario':'unavailable'})[0],503);self.assertEqual(self.call('/hr/vacancies',{'X-Mock-Scenario':'empty'})[1]['totalDocs'],0)
 def test_dictionaries(self):
  self.assertEqual(self.call('/hr/dictionaries/vacancy-categories?limit=100',auth=False)[1]['totalDocs'],175);self.assertGreaterEqual(self.call('/hr/dictionaries/cities?limit=100',auth=False)[1]['totalDocs'],5);self.assertEqual(self.call('/hr/categories')[1]['totalDocs'],6)
 def test_sparse_detail(self):
  a=self.call('/hr/vacancies',{'X-Mock-Scenario':'sparse-list'})[1]['docs'][0];b=self.call('/hr/vacancies/'+a['id'])[1];self.assertNotEqual(a['descriptionMarked'],b['descriptionMarked'])
 def test_local_response(self):
  v=next(v for v in self.call('/hr/vacancies?limit=1000')[1]['docs'] if v['type']=='RESPONSE_FORM');body={'vacancyId':v['id'],'firstname':'Test','lastname':'Mock','phone':'+12025550100','utm_source':'tele2_space','utm_campaign':None,'utm_custom':None,'ur':None,'eventSourceUrl':'http://localhost:4010/','responseFormFieldsAnswers':[{'type':t,'answer':a} for t,a in [('FIRST_NAME','Test'),('LAST_NAME','Mock'),('PHONE','+12025550100')]]};p='/api/candidate-crmboard/quick-response';self.assertEqual(self.call(p,body=body,auth=False)[1]['mock'],True);self.assertEqual(self.call(p,{'X-Mock-Scenario':'duplicate'},body,False)[0],409);self.assertEqual(self.call('/hr/vacancies',body=body)[0],405)
 def test_openapi(self):
  d=self.call('/openapi.json')[1];self.assertEqual(d['openapi'],'3.0.0');self.assertIn('/hr/vacancies/{id}',d['paths'])
if __name__=='__main__':unittest.main(verbosity=2)
