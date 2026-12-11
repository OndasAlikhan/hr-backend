// Run manually in browser DevTools on https://tele2.sobes.kz/employer/69478609c65ce20f4d88d30b
// Read-only; no cookies, no application POST, no personal/internal data in the export.
(async () => {
  const company = '69478609c65ce20f4d88d30b';
  if (location.origin !== 'https://tele2.sobes.kz') throw Error('Open the public Tele2 catalogue first');
  const initial = JSON.parse(document.getElementById('__NEXT_DATA__').textContent);
  if (!initial.buildId) throw Error('Next.js build ID not found');
  const fields = 'id _id name localizedNames address localizedAddresses salaryType salaryMin salaryMax schedule employment workMode contractType experience status statusDateAt publishedAt archivedAt createdAt updatedAt citiesIds cities city cityId description descriptionMarked localizedDescriptionsMarked currencyCode forStudents isHidden isDeleted type isBotEnabled isCombinedInterviewAutoSecondStageInvitation isResponseFormEnabled isAnonymousInterview responseFormFields isResumeRequestEnabled isResumeRequired isResponseFormRefillAllowed resumeAllowedFormats resumeUploadHint isRequireIin executionOrder testsRandomCount isInterviewTimeRestricted isTestResultsShownToCandidate verificationTiming verificationMethod categoriesIds metatags vacancyIdNumber regionCode companyProfileId isCombinedInterview audioInterviewRequireResume'.split(' ');
  const pick = (x, keys) => Object.fromEntries(keys.filter(k => Object.hasOwn(x,k)).map(k=>[k,x[k]]));
  const redact = x => typeof x === 'string' ? x.replace(/[\w.+-]+@[\w.-]+\.[a-z]{2,}/gi,'[redacted]').replace(/(?:\+7|8\s*\()\s*[\d() -]{9,15}/g,'[redacted]') : x;
  const delta = x => { try {return JSON.stringify(JSON.parse(x).filter(a=>typeof a.insert==='string').map(a=>({insert:redact(a.insert),...(a.attributes ? {attributes:pick(a.attributes,['bold','italic','underline','strike','list','header','indent','align','blockquote','code-block'])}: {})})));} catch {return '[]';} };
  const clean = v => {
    const row = pick(v,fields);
    for(const k of ['name','address','description','resumeUploadHint']) if(k in row) row[k]=redact(row[k]);
    if('descriptionMarked' in row) row.descriptionMarked=delta(row.descriptionMarked);
    for(const k of ['localizedNames','localizedAddresses','localizedDescriptionsMarked']) if(Array.isArray(row[k])) row[k]=row[k].map(a=>({language:a.language,value:k==='localizedDescriptionsMarked'?delta(a.value):redact(a.value)}));
    if(row.metatags) row.metatags=pick(row.metatags,['domain','occupation','seniority','createdAt','updatedAt']);
    if(Array.isArray(row.responseFormFields)) row.responseFormFields=row.responseFormFields.map(x=>({ ...pick(x,['type','isEnabled']), ...(x.label?{label:redact(x.label)}:{}), ...(Array.isArray(x.options)?{options:x.options.map(redact)}:{})}));
    row.cities=(v.cities||[]).map(x=>typeof x==='string'?x:pick(x,['id','name']));
    if(v.currency) row.currency=pick(v.currency,['id','_id','name','localizedNames','code','symbol','createdAt','updatedAt']);
    return row;
  };
  const rows=new Map(); let totalPages=1,totalDocs=null;
  for(let page=1;page<=totalPages;page++){
    const url=new URL(`/_next/data/${encodeURIComponent(initial.buildId)}/ru/employer/${company}.json`,location.origin);
    url.searchParams.set('userId',company);url.searchParams.set('page',String(page));
    const r=await fetch(url,{credentials:'omit',headers:{accept:'application/json','x-nextjs-data':'1'}});
    if(!r.ok) throw Error(`Page ${page}: HTTP ${r.status}`);
    const p=(await r.json()).pageProps?.vacanciesProps;
    if(!Array.isArray(p?.docs)||!Number.isInteger(p.totalPages)||p.totalPages>100) throw Error(`Unexpected shape: page ${page}`);
    if(page===1){totalPages=p.totalPages;totalDocs=p.totalDocs;}else if(totalDocs!==p.totalDocs||totalPages!==p.totalPages) throw Error('Catalogue changed during export. Restart for a coherent snapshot.');
    for(const v of p.docs) if(v.companyProfileId===company&&v.status==='PUBLISHED'&&v.isHidden===false&&v.isDeleted===false) rows.set(v.id||v._id,clean(v));
    console.log(`Page ${page}/${totalPages}: ${rows.size} unique vacancies`);
    if(page<totalPages) await new Promise(resolve=>setTimeout(resolve,400));
  }
  if(rows.size!==totalDocs) throw Error(`Expected ${totalDocs}, got ${rows.size}; catalogue changed or contains filtered records.`);
  const out={totalDocs,exportedAt:new Date().toISOString(),docs:[...rows.values()]};
  const url=URL.createObjectURL(new Blob([JSON.stringify(out,null,2)],{type:'application/json'}));
  const a=document.createElement('a');a.href=url;a.download='tele2-public-vacancies.json';a.click();setTimeout(()=>URL.revokeObjectURL(url),1000);
  console.log('Done',rows.size);
})().catch(console.error);
