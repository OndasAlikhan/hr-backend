#!/usr/bin/env python3
"""Offline normalization of public catalogue export; never accesses Sobes."""
import argparse, json, re, copy, hashlib
from pathlib import Path
ROOT=Path(__file__).resolve().parents[1]
DATA=ROOT/'data'
PUBLIC_FIELDS='name localizedNames address localizedAddresses salaryType salaryMin salaryMax schedule employment workMode contractType experience status statusDateAt publishedAt archivedAt createdAt updatedAt citiesIds city cityId description descriptionMarked localizedDescriptionsMarked currencyCode forStudents isHidden isDeleted type isBotEnabled isCombinedInterviewAutoSecondStageInvitation isResponseFormEnabled isAnonymousInterview responseFormFields isResumeRequestEnabled isResumeRequired isResponseFormRefillAllowed resumeAllowedFormats resumeUploadHint isRequireIin executionOrder testsRandomCount isInterviewTimeRestricted isTestResultsShownToCandidate verificationTiming verificationMethod categoriesIds metatags vacancyIdNumber regionCode region regionId companyProfileId isCombinedInterview audioInterviewRequireResume'.split()
SYNTH_USER='0000000000000000000000a1'
SYNTH_TIME='2026-01-01T00:00:00.000Z'
COMPANY='69478609c65ce20f4d88d30b'
def read(p): return json.loads(Path(p).read_text(encoding='utf-8'))
def write(p,d): Path(p).write_text(json.dumps(d,ensure_ascii=False,indent=2)+'\n',encoding='utf-8')
def safe_text(x):
    if not isinstance(x,str): return x
    return re.sub(r'(?i)[\w.+-]+@[\w.-]+\.[a-z]{2,}|(?:\+7|\+77|8\s*\()\s*[\d() -]{9,15}', '[redacted]',x)
def safe_delta(x):
    if not isinstance(x,str): return x
    try:
        ops=json.loads(x)
        if not isinstance(ops,list): return '[]'
        out=[]
        for op in ops:
            if not isinstance(op,dict) or not isinstance(op.get('insert'),str): continue
            row={'insert':safe_text(op['insert'])}
            attrs=op.get('attributes',{})
            if isinstance(attrs,dict):
                attrs={k:v for k,v in attrs.items() if k in ('bold','italic','underline','strike','list','header','indent','align','blockquote','code-block') and isinstance(v,(str,int,bool))}
                if attrs: row['attributes']=attrs
            out.append(row)
        return json.dumps(out,ensure_ascii=False,separators=(',',':'))
    except (ValueError,TypeError): return '[]'
def normalize(v,detail=None):
    if not isinstance(v,dict): raise ValueError('invalid vacancy')
    x={k:copy.deepcopy(v[k]) for k in PUBLIC_FIELDS if k in v}
    ident=v.get('id') or v.get('_id')
    if not isinstance(ident,str) or not re.fullmatch('[0-9a-fA-F]{24}',ident): raise ValueError('invalid id')
    x.update(id=ident,_id=ident)
    if detail and (detail.get('id') or detail.get('_id'))==ident:
        for k in ('isResumeRequestEnabled','isResumeRequired','isResponseFormRefillAllowed','isRequireIin','resumeAllowedFormats','resumeUploadHint','executionOrder','testsRandomCount','isInterviewTimeRestricted','responseFormFields','isResponseFormEnabled','categoriesIds','isCombinedInterview'):
            if k in detail: x[k]=copy.deepcopy(detail[k])
    for k in ('descriptionMarked',):
        if k in x: x[k]=safe_delta(x[k])
    for k in ('localizedNames','localizedAddresses','localizedDescriptionsMarked'):
        if k in x: x[k]=[{'language':a['language'],'value':safe_delta(a['value']) if k=='localizedDescriptionsMarked' else safe_text(a['value'])} for a in x[k] if isinstance(a,dict) and 'language' in a and 'value' in a]
    for k in ('name','address','description','resumeUploadHint'):
        if k in x: x[k]=safe_text(x[k])
    if 'responseFormFields' in x:
        x['responseFormFields']=[{k:copy.deepcopy(y[k]) for k in ('type','label','isEnabled','options','dependentOptions') if k in y} for y in x['responseFormFields'] if isinstance(y,dict)]
        for y in x['responseFormFields']:
            if 'label' in y: y['label']=safe_text(y['label'])
            if 'options' in y: y['options']=[safe_text(z) for z in y['options']]
            # Dependent options may contain arbitrary form content; don't expose unreviewed values.
            y.pop('dependentOptions',None)
    # Only retain known metadata keys, not arbitrary internal scoring or recruiter content.
    if isinstance(x.get('metatags'),dict): x['metatags']={k:x['metatags'][k] for k in ('domain','occupation','seniority','createdAt','updatedAt') if k in x['metatags']}
    city_ids=x.get('citiesIds') or ([x['cityId']] if x.get('cityId') else [])
    x['citiesIds']=city_ids; x['cities']=[]
    for i,c in enumerate(v.get('cities') or []):
        if isinstance(c,dict) and c.get('id') and c.get('name'): x['cities'].append({'id':c['id'],'name':c['name']})
        elif isinstance(c,str) and i<len(city_ids): x['cities'].append({'id':city_ids[i],'name':c})
    if not x['cities'] and city_ids and x.get('city'): x['cities']=[{'id':city_ids[0],'name':x['city']}]
    if city_ids: x['cityId']=city_ids[0]
    cur=v.get('currency') or {}; cid=cur.get('id') or cur.get('_id')
    x['currency']={k:cur[k] for k in ('name','localizedNames','code','symbol','createdAt','updatedAt') if k in cur}
    if cid: x['currency'].update(id=cid,_id=cid)
    for k in ('createdAt','updatedAt'): x['currency'].setdefault(k,SYNTH_TIME)
    # Synthetic required service fields. Unknown business fields are not inferred.
    x.update(userId=SYNTH_USER,assignedUserId=SYNTH_USER,assignedUser={'id':SYNTH_USER,'_id':SYNTH_USER,'createdAt':SYNTH_TIME,'updatedAt':SYNTH_TIME},companyProfile={'id':COMPANY,'_id':COMPANY,'name':'Tele2','personalDomainName':'tele2'},companyProfileId=COMPANY,hhVacanciesIds=[],responses=0,views=0,stats={'views':0,'responses':0},waitingResponsesCount=0,responsesWithWaitingCount=0)
    # Preserve public aggregate counts when supplied; no individual response records.
    if isinstance(v.get('stats'),dict):
        for k in ('views','responses'):
            if isinstance(v['stats'].get(k),int) and not isinstance(v['stats'][k],bool):
                x[k]=v['stats'][k]; x['stats'][k]=v['stats'][k]
    for k,val in {'videoUrl':'','message':'','fromHhVacancyId':'','executionOrder':[],'tests':[],'isInterviewTimeRestricted':False,'isCombinedInterview':False,'withoutScoring':False,'isCombinedInterviewAutoSecondStageInvitation':False}.items(): x.setdefault(k,val)
    # Explicitly preserve omissions of salary, resume settings, categories, archivedAt etc.
    x['tests']=[] # never copy production test tasks
    return x

def main():
    a=argparse.ArgumentParser();a.add_argument('catalog');a.add_argument('--detail');a.add_argument('--out',default=str(DATA/'vacancies.json'));args=a.parse_args()
    raw=read(args.catalog); p=raw.get('pageProps',{}).get('vacanciesProps',raw) if isinstance(raw,dict) else {'docs':raw}; docs=p['docs']; details={}
    if args.detail:
        d=read(args.detail); d=d.get('pageProps',{}).get('vacancySnapshot',d);details[d.get('id')]=d
    unique={}
    for v in docs:
        if v.get('companyProfileId')!=COMPANY or v.get('status')!='PUBLISHED' or v.get('isHidden') is not False or v.get('isDeleted') is not False: continue
        row=normalize(v,details.get(v.get('id')));unique[row['id']]=row
    if not unique: raise SystemExit('no verified public Tele2 vacancies')
    if p.get('complete') is False or p.get('errors'):
        raise SystemExit('incomplete export; existing data unchanged')
    if p.get('complete') is True and len(unique)!=p.get('totalDocs'):
        raise SystemExit('complete export count mismatch; existing data unchanged')
    write(args.out,list(unique.values()));print('Imported',len(unique),'unique public vacancies; source total:',p.get('totalDocs','unknown'))
if __name__=='__main__': main()
