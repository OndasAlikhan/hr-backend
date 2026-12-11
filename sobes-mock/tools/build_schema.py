"""Reconstruct the relevant observed contract profile, not the original full Swagger."""
import json
from pathlib import Path
P=Path(__file__).resolve().parents[1]
def typ(t='string',**kw):return {'type':t,**kw}
def ref(n):return {'$ref':f'#/components/schemas/{n}'}
def arr(x):return typ('array',items=x)
def obj(p,req=()):return {'type':'object','properties':p,**({'required':list(req)} if req else {})}
def en(s):return typ(enum=s.split())
def date():return typ(format='date-time')
S={}; base={'createdAt':date(),'updatedAt':date(),'id':typ(),'_id':typ()}; req=['createdAt','updatedAt','id']
S['LocalizedNameDto']=obj({'language':en('ru kk en ky'),'value':typ()},['language','value'])
S['LocalizedNameResponseDto']=obj({k:typ() for k in ('ru','kk','en','id','ky')})
S['VacancyAssignedUserDto']=obj(base,req)
S['DCurrencyDto']=obj({**base,'name':typ(),'localizedNames':ref('LocalizedNameResponseDto'),'code':typ(),'symbol':typ()},req+['name','localizedNames','code','symbol'])
S['DRegionDto']=obj({**base,'name':typ(),'localizedNames':ref('LocalizedNameResponseDto'),'phoneCode':typ(),'countryCode':typ()},req+['name','localizedNames','phoneCode','countryCode'])
S['DCityPaginatedDto']=obj({**base,'name':typ(),'longitude':typ('number',nullable=True),'latitude':typ('number',nullable=True),'zoom':typ('number',nullable=True),'regionId':typ(),'region':ref('DRegionDto'),'localizedNames':ref('LocalizedNameResponseDto'),'isDeleted':typ('boolean')},req+['name','longitude','latitude','zoom','regionId','region'])
S['CategoriesResponseDto']=obj({**base,'name':typ(),'description':typ()},req+['name'])
S['DVacancyCategoryPaginatedDto']=obj({**base,'name':typ(),'localizedNames':ref('LocalizedNameResponseDto'),'isDeleted':typ('boolean')},req+['name','localizedNames'])
S['VacancyResponseFormFieldDto']=obj({'type':en('FIRST_NAME LAST_NAME PHONE EMAIL BIRTH_DATE ONE_OF TEXT'),'label':typ(),'isEnabled':typ('boolean'),'options':arr(typ())},['type','isEnabled'])
props={**base,**{k:typ() for k in 'name address city cityId description descriptionMarked userId assignedUserId videoUrl message fromHhVacancyId companyProfileId currencyCode regionCode resumeUploadHint publishedAt'.split()},'archivedAt':typ(nullable=True),'salaryMin':typ('number',nullable=True),'salaryMax':typ('number',nullable=True),'schedule':en('FULLDAY REMOTE FLEXIBLE SHIFT ROTATIONAL'),'employment':en('FULL PART PROJECT REMOTE PROBATION'),'experience':en('NOT LESS_1 FROM_1_TO_3 FROM_3_TO_6 MORE_6'),'salaryType':en('GROSS NET'),'status':typ(),'type':en('INTERVIEW_AND_TESTS LIVE_AI_INTERVIEW AI_CHAT_BOT RESPONSE_FORM'),'contractType':typ(enum=['PERMANENT','TEMPORARY','FIXED_TERM'],nullable=True),'workMode':typ('object',nullable=True),'vacancyIdNumber':typ('number'),'currency':ref('DCurrencyDto'),'assignedUser':ref('VacancyAssignedUserDto'),'cities':arr(obj({'id':typ(),'name':typ()},['id','name'])),'responseFormFields':arr(ref('VacancyResponseFormFieldDto')),'resumeAllowedFormats':arr(en('pdf doc docx rtf')),'executionOrder':arr(en('testTasks interviewTasks')),'tests':arr(typ('object')),'companyProfile':obj({'id':typ(),'name':typ(),'personalDomainName':typ()}),'metatags':typ('object'),'stats':typ('object'),'verificationTiming':en('AFTER_INTERVIEW BEFORE_INTERVIEW'),'verificationMethod':en('STANDARD TELEGRAM'),'testsRandomCount':typ('number',nullable=True)}
for k in 'localizedNames localizedAddresses localizedDescriptionsMarked'.split():props[k]=arr(ref('LocalizedNameDto'))
for k in 'citiesIds categoriesIds hhVacanciesIds'.split():props[k]=arr(typ())
for k in 'isHidden isDeleted forStudents isBotEnabled isCombinedInterview isCombinedInterviewAutoSecondStageInvitation isResponseFormEnabled isAnonymousInterview isResumeRequestEnabled isResumeRequired isRequireIin isResponseFormRefillAllowed withoutScoring isInterviewTimeRestricted isTestResultsShownToCandidate audioInterviewRequireResume'.split():props[k]=typ('boolean')
for k in 'responses views waitingResponsesCount responsesWithWaitingCount'.split():props[k]=typ('number')
# Keep only fields reliable for actual public-derived fixtures in required. Original required set is recorded in CONTRACT_DIFF.
needed=req+['name','address','schedule','employment','status','experience','salaryType','vacancyIdNumber','currencyCode','type']
S['VacancyDto']=obj(props,needed);S['PaginatedVacancysDto']=obj(props,needed+['responses'])
for schema,item,extra in [('VacanciesPaginateResultDto','PaginatedVacancysDto',True),('CategoriesPaginateResultDto','CategoriesResponseDto',True),('DCitiesPaginateResultDto','DCityPaginatedDto',False),('DVacancyCategoriesPaginateResultDto','DVacancyCategoryPaginatedDto',False)]:
 p={'docs':arr(ref(item)),**{k:typ('number') for k in ('totalDocs','limit','totalPages','page')}}
 if extra:p.update(pagingCounter=typ('number'),hasPrevPage=typ('boolean'),hasNextPage=typ('boolean'),prevPage=typ('number',nullable=True),nextPage=typ('number',nullable=True))
 S[schema]=obj(p,['docs','totalDocs','limit','totalPages','page'])
S['MockError']=obj({'statusCode':typ('integer'),'message':typ()},['statusCode','message'])
S['QuickResponseRequestObserved']=obj({**{k:typ() for k in ('vacancyId','firstname','lastname','phone')},**{k:typ(nullable=True) for k in ('utm_source','utm_campaign','utm_custom','ur','eventSourceUrl')},'responseFormFieldsAnswers':arr(obj({'type':typ(),'answer':typ()},['type','answer']))},['vacancyId','firstname','lastname','phone','responseFormFieldsAnswers'])
S['QuickResponseMockResult']=obj({'mock':typ('boolean'),'success':typ('boolean'),'responseId':typ()},['mock','success','responseId'])
def param(n,s,loc='query',req=False):return {'name':n,'in':loc,'required':req,'schema':s}
common=[param('page',typ('number',default=1)),param('limit',typ('number',default=10)),param('sortField',typ(default='_id')),param('searchText',typ(default='')),param('sortValue',typ(enum=['1','-1'],default='1'))]
st=en('PUBLISHED ARCHIVED VERIFICATION DRAFT APPROVAL FARMERS_CREATED')
vparams=common+[param('status',st),param('statuses',arr(st)),param('cityIds',arr(typ())),param('isBotConfigured',typ())]+[param(k,arr(typ())) for k in ['filialsIds','departmentsIds','divisionsIds','assignedHrUserIds']]
headers=[param('X-Mock-Dataset',en('extended'),'header'),param('X-Mock-Scenario',en('empty sparse-list unauthorized forbidden rate-limit server-error unavailable timeout duplicate'),'header')]
def resp(k):return {'description':'Mock response','content':{'application/json':{'schema':ref(k)}}}
def op(name,params,ret,auth=False):return {'operationId':name,'parameters':params+headers,'security':[{'bearer':[]}] if auth else [],'responses':{'200':resp(ret),**{str(k):resp('MockError') for k in (400,401,403,404,422,429,500,503,504)}}}
paths={}
for path,name,params,ret,auth in [('/hr/vacancies','VacanciesController_paginate',vparams,'VacanciesPaginateResultDto',True),('/hr/vacancies/{id}','mockVacancyDetail',[param('id',typ(),'path',True)],'VacancyDto',True),('/hr/categories','mockCategories',common,'CategoriesPaginateResultDto',True),('/hr/dictionaries/cities','mockCities',common,'DCitiesPaginateResultDto',False),('/hr/dictionaries/vacancy-categories','mockProfessions',common,'DVacancyCategoriesPaginateResultDto',False)]:paths[path]={'get':op(name,params,ret,auth)}
post=op('mockQuickResponse',[],'QuickResponseMockResult');post['description']='Observed browser request; NOT an official HR Swagger method. Response entirely synthetic.';post['requestBody']={'required':True,'content':{'application/json':{'schema':ref('QuickResponseRequestObserved')}}};post['responses']['409']=resp('MockError');paths['/api/candidate-crmboard/quick-response']={'post':post}
result={'openapi':'3.0.0','info':{'title':'Tele2 Space — Sobes mock contract profile','version':'2.0.0','description':'Reduced reconstructed mock profile of original HR Swagger and actual wire examples. Not the original full Swagger. Local only. See CONTRACT_DIFF.md.'},'servers':[{'url':'http://localhost:4010'}],'paths':paths,'components':{'securitySchemes':{'bearer':{'type':'http','scheme':'bearer'}},'schemas':S}}
(P/'openapi.mock.json').write_text(json.dumps(result,ensure_ascii=False,indent=2)+'\n')
