#!/usr/bin/env python3
"""Compare the provided original OpenAPI against the mock profile. No network."""
import json,sys
from pathlib import Path
root=Path(__file__).resolve().parents[1]
if len(sys.argv)!=2:raise SystemExit('Usage: python tools/compare_contract.py /path/to/original-openapi.json')
a=json.loads(Path(sys.argv[1]).read_text(encoding='utf-8-sig'));b=json.loads((root/'openapi.mock.json').read_text())
for path,methods in b['paths'].items():
 for method,m in methods.items():
  if method not in ('get','post'):continue
  o=a.get('paths',{}).get(path,{}).get(method)
  print(method.upper(),path, 'FOUND' if o else 'NOT IN ORIGINAL')
  if o:
   old={(p['in'],p['name']) for p in o.get('parameters',[])};new={(p['in'],p['name']) for p in m.get('parameters',[])}
   print('  missing parameters:',sorted(old-new),'mock extras:',sorted(new-old))
for name,s in b['components']['schemas'].items():
 o=a.get('components',{}).get('schemas',{}).get(name)
 if not o:continue
 op=o.get('properties',{});mp=s.get('properties',{});old=set(o.get('required',[]));new=set(s.get('required',[]))
 print('\n',name,'original required not required in mock:',sorted(old-new))
 print('  original-only properties:',sorted(set(op)-set(mp)))
 print('  mock-only properties:',sorted(set(mp)-set(op)))
 for key in sorted(set(op)&set(mp)):
  if op[key]!=mp[key]:print('  schema difference:',key,'original=',op[key],'mock=',mp[key])
