
const debugTabs=['Сравнение выездов','Пакет выезда','Сверка GTSE / GTSR','Инженерный журнал','Симулятор подключения'];
const catalogTabs=['Каталог сигналов','Анализ HEX'];
let debugVisible=true;
function bindDebugVisibility(){
 const input=$('debugVisibility'), status=$('debugVisibilityStatus');
 input.onchange=async()=>{
  input.disabled=true;
  try{debugVisible=(await post('diagnostic-tabs',{visible:input.checked})).visible;nav();status.textContent='Настройка сохранена.'}
  catch(e){input.checked=debugVisible;status.textContent=e.message}
  finally{input.disabled=false}
 };
}

function addChoices(select,items,placeholder){
 if(placeholder)select.add(new Option(placeholder,''));
 for(const [label,value] of items)select.add(new Option(label,value));
}
function bindOutput(panel,task){
 const button=panel.querySelector('button'), status=panel.querySelector('[aria-live]');
 button.onclick=async()=>{
  button.disabled=true; status.textContent='Обработка…';
  try{await task(status)}catch(e){status.textContent=e.message}finally{button.disabled=false}
 };
}
function renderOutingComparison(c){
 c.innerHTML='<section class="card"><p>Выберите два Health Check и архивы GTSE и J2534, которые относятся к каждому выезду.</p><div class="grid">'+
 ['До','После'].map(label=>'<fieldset><legend>'+label+'</legend><label>Health Check <select aria-label="Health Check · '+label+'"></select></label><br><label>GTSE <select aria-label="GTSE · '+label+'"></select></label><br><label>J2534 <select aria-label="Запись J2534 · '+label+'"></select></label></fieldset>').join('')+
 '</div><button id="compareOutings" disabled>Сравнить выезды</button><p aria-live="polite"></p><div class="field-result"></div></section>';
 const panel=c.firstElementChild, fields=[...panel.querySelectorAll('fieldset')], out=panel.querySelector('.field-result');
 api('session-sources').then(sources=>{
  if(!panel.isConnected)return;
  const health=sources.filter(s=>s.kind==='Health Check').sort((a,b)=>a.time.localeCompare(b.time));
  const captures=[...new Set(dataRecords().flatMap(r=>r.sources||[r.source]))].reverse();
  for(const field of fields){
   const [h,g,j]=field.querySelectorAll('select');
   addChoices(h,health.map(x=>[x.time+' · '+x.name,x.id]),'Выберите снимок');
   addChoices(g,captures.map(x=>[x,x]),'Без GTSE');
   addChoices(j,sources.filter(x=>x.kind==='J2534').map(x=>[x.name,x.name]),'Без J2534');
  }
  if(health.length){fields[0].querySelector('select').value=health[0].id;fields[1].querySelector('select').value=health.at(-1).id;}
  panel.querySelector('button').disabled=false;
  bindOutput(panel,async status=>{
   out.replaceChildren();
   const sides=fields.map(f=>[...f.querySelectorAll('select')].map(x=>x.value));
   if(sides.some(x=>!x[0]))throw Error('Выберите Health Check для обеих сторон.');
   if(sides[0].every((x,i)=>x===sides[1][i]))throw Error('Выберите разные исходные данные.');
   const [before,after]=await Promise.all(sides.map(async ([h,g,j])=>{
    const [health,replay]=await Promise.all([api('coverage?health='+encodeURIComponent(h)+(g?'&signals=1&gtse='+encodeURIComponent(g):'')),j?api('replay?name='+encodeURIComponent(j)):null]);
    return {health,replay,gtse:g,source:h};
   }));
   const identity=e=>e.id+'|'+e.name;
   const left=new Map(before.health.ecus.map(e=>[identity(e),e])), right=new Map(after.health.ecus.map(e=>[identity(e),e]));
   const stateOf=e=>e?.connected===true?'Ответил':e?.connected===false?'Без ответа':e?'Статус неизвестен':'Нет в снимке';
   const confirmed=new Map((after.replay?.summary?.candidateResults||[]).filter(x=>x.state==='confirmed').map(x=>[x.ecuId,x]));
   const rows=[...new Set([...left.keys(),...right.keys()])].map(key=>{
    const a=left.get(key), b=right.get(key);
    const pair=arr=>[...new Set(arr)].sort();
    const ac=pair(a?.calibrations||[]), bc=pair(b?.calibrations||[]);
    const labels=e=>(e?.signals||[]).filter(x=>x.points>0).map(x=>x.name+' ['+x.id+']');
    const added=before.gtse&&after.gtse?pair(labels(b).filter(x=>!labels(a).includes(x))):[];
    const calibration=ac.length&&bc.length&&ac.join('|')===bc.join('|')?'Совпали · '+bc.join(', '):[ac.join(', ')||'—',bc.join(', ')||'—'].join(' → ');
    const r=dataRecords().findLast(r=>(r.sources||[r.source]).includes(after.gtse)&&r.ecu?.ecuId===b?.id&&r.ecu?.ecuName===b?.name);
    return [r?.id,b?.name||a.name,stateOf(a)+' → '+stateOf(b),calibration,added.join(', ')||(before.gtse&&after.gtse?'—':'Выберите оба GTSE'),confirmed.has(b?.id)?'Подтверждён в J2534':'—'];
   });
   const newReplies=after.health.ecus.filter(e=>e.connected===true&&left.get(identity(e))?.connected!==true).length;
   status.textContent='Блоков с новым ответом: '+newReplies+'. Сравнение охватывает выбранные файлы.';
   out.innerHTML=table(['Блок','Ответ до → после','Калибровки','Новые параметры GTSE','Маршрут','Источник'],rows.map(([id,...cells])=>tr(cells.map(esc).concat(id?'<button data-outing-record="'+esc(id)+'">Data List</button>':'—'))));
   out.querySelectorAll('[data-outing-record]').forEach(b=>b.onclick=()=>{selected=b.dataset.outingRecord;switchTab('Data List')});
   for(const [i,side] of [before,after].entries()){
    const heading=document.createElement('h3');heading.textContent=i?'После':'До';out.append(heading);
    const healthButton=document.createElement('button');healthButton.textContent='Открыть Health Check';healthButton.onclick=()=>{pendingHealth='health-record?name='+encodeURIComponent(side.source);switchTab('Health Check Cache')};out.append(healthButton);
    if(side.gtse){
     const picker=document.createElement('select');picker.setAttribute('aria-label','Исходный Data List GTSE');
     const records=dataRecords().filter(r=>(r.sources||[r.source]).includes(side.gtse));
     addChoices(picker,records.map(r=>[r.ecu?.ecuName+' · '+date(r),r.id]),'Открыть Data List');
     picker.onchange=()=>{if(picker.value){selected=picker.value;switchTab('Data List')}};out.append(picker);
    }
    if(!side.replay)continue;
    const d=document.createElement('div'), summary=side.replay.summary;
    d.innerHTML='<p>Тайм-ауты OBD: '+esc(summary.timeouts)+' · ошибки: '+esc(summary.errors)+'</p>'+
     (summary.candidateResults?.length?candidateResultsTable(summary.candidateResults):'');
    const replayButton=document.createElement('button');replayButton.textContent='Открыть запись в Replay';
    replayButton.onclick=()=>{pendingReplay=side.replay.name;switchTab('Recording Replay')};d.append(replayButton);out.append(d);
   }
  });
 }).catch(e=>panel.querySelector('[aria-live]').textContent=e.message);
}
function renderOutingZip(c){
 c.innerHTML='<section class="card"><h2>Пакет выезда</h2><p class="warn"><strong>Личные данные:</strong> полный диагностический ZIP может содержать VIN, даты, пути пользователя и другие сведения. Перед передачей проверьте получателя и состав.</p><p>GTSE группируется по идентификатору сессии из архива; если файл содержит несколько сессий, он показан отдельно. Для GTSR и J2534 дата из имени файла не доказывает принадлежность к одному сеансу.</p><label>Health Check <select name="health" aria-label="Health Check" title="Выберите сохранённый отчёт проверки блоков или оставьте пустым."></select></label><div class="grid">'+
 ['GTSE','GTSR','J2534'].map(k=>'<fieldset><legend>'+k+'</legend><div class="row"><button type="button" data-select-kind="'+k+'" data-value="all" title="Выбирает все файлы этой категории.">Выбрать все</button><button type="button" data-select-kind="'+k+'" data-value="none" title="Снимает выбор файлов этой категории.">Снять выбор</button></div><div data-files="'+k+'"></div></fieldset>').join('')+
 '</div><label><input type="checkbox" name="log" id="outingLog"> Последние до 200 строк общего журнала</label><p><label><input type="checkbox" id="outingAnonymous" title="Вместо исходных файлов создаёт отдельные сводки только из разрешённых полей без VIN, путей и имён файлов. Исходные архивы не включаются и не пригодны для импорта."> Только сводки без VIN и имён файлов</label><br><small>Полный ZIP выбран по умолчанию. Сводка ограничена разрешёнными данными, не содержит исходных архивов и не заменяет их для диагностики; даты и измерения могут оставаться чувствительными.</small></p><div class="row"><button id="outingPreview" disabled title="Показывает точный состав и размер выбранного варианта до сжатия.">Показать состав ZIP</button><button id="outingDownload" disabled title="Скачивает ранее проверенный состав на этот компьютер. Перед передачей учитывайте предупреждение о личных данных.">Скачать ZIP выезда</button></div><p aria-live="polite"></p><div class="field-result"></div></section>';
 const panel=c.firstElementChild,preview=panel.querySelector('#outingPreview'),downloadButton=panel.querySelector('#outingDownload'),out=panel.querySelector('.field-result'),status=panel.querySelector('[aria-live]');let previewed=null,revision=0;
 panel.onchange=()=>{revision++;previewed=null;downloadButton.disabled=true;out.replaceChildren();status.textContent='Состав изменён. Обновите предпросмотр.'};
 panel.querySelectorAll('[data-select-kind]').forEach(btn=>btn.onclick=()=>{for(const box of panel.querySelectorAll('input[name="'+btn.dataset.selectKind+'"]'))box.checked=btn.dataset.value==='all';panel.dispatchEvent(new Event('change',{bubbles:true}))});
 api('outing-files').then(({gtse,sources})=>{
  if(!panel.isConnected)return;addChoices(panel.querySelector('select'),sources.filter(x=>x.kind==='Health Check').map(x=>[x.time+' · '+x.name,x.id]),'Без Health Check');
  for(const [kind,names] of Object.entries({GTSE:gtse,GTSR:sources.filter(x=>x.kind==='GTSR').map(x=>x.name),J2534:sources.filter(x=>x.kind==='J2534').map(x=>x.name)})){
   const group=panel.querySelector('[data-files="'+kind+'"]'),buckets=new Map();
   for(const name of [...names].reverse()){
    const records=kind==='GTSE'?(state.records||[]).filter(r=>r.vin===state.catalog?.['vehicle-profile']?.vin&&(r.sources||[r.source]).includes(name)):[];
    const days=[...new Set(records.map(r=>date(r).slice(0,10)))],sessions=[...new Set(records.map(r=>r.session).filter(Boolean))],match=name.match(/(20\d{2})(\d{2})(\d{2})/),day=kind==='GTSE'&&sessions.length===1?'GTSE сессия '+sessions[0]:kind==='GTSE'&&sessions.length>1?'GTSE · несколько сессий':days.length===1?days[0]:days.length>1?'Несколько дат':match?match[1]+'-'+match[2]+'-'+match[3]+' · по имени файла':'Дата / сессия неизвестна';
    if(!buckets.has(day))buckets.set(day,[]);buckets.get(day).push({name,records});
   }
   for(const [day,items] of buckets){const details=document.createElement('details');const heading=document.createElement('summary');heading.textContent=day+' · файлов: '+items.length;details.append(heading);
    for(const {name,records} of items){const label=document.createElement('label'),input=document.createElement('input');input.type='checkbox';input.name=kind;input.value=name;const ecus=[...new Set(records.map(r=>r.ecu?.ecuName).filter(Boolean))],sessionNames=[...new Set(records.map(r=>r.session).filter(Boolean))];label.append(input,' '+(sessionNames.length>1?'Сессии '+sessionNames.join(', ')+' · ':'')+(ecus.length?ecus.slice(0,3).join(', ')+(ecus.length>3?' и другие':'')+' · ':'')+name);details.append(label,document.createElement('br'))}group.append(details)}
   if(!names.length)group.textContent='Файлов нет.';
  }
  preview.disabled=false;
  preview.onclick=async()=>{const current=revision,checked=kind=>[...panel.querySelectorAll('input[name="'+kind+'"]:checked')].map(x=>x.value),selection={health:panel.querySelector('select').value,gtse:checked('GTSE'),gtsr:checked('GTSR'),recording:checked('J2534'),log:panel.querySelector('#outingLog').checked,anonymous:panel.querySelector('#outingAnonymous').checked};previewed=null;downloadButton.disabled=true;out.replaceChildren();preview.disabled=true;status.textContent='Подготовка состава…';
   try{const files=await post('outing-preview',selection);if(current!==revision)return;status.textContent=files.length?files.length+' файлов · '+fmt(files.reduce((n,f)=>n+f.size,0)/1048576,2)+' МиБ до сжатия. '+(selection.anonymous?'Сводка без VIN и исходных файлов.':'Полные исходные данные могут содержать VIN и другие личные сведения.'):'Файлы не выбраны.';out.innerHTML=table(['Файл','Источник','Статус','Байт'],files.map(f=>textrow([f.name,f.kind,f.status,f.size])));if(files.length){previewed=selection;downloadButton.disabled=false}}catch(e){status.textContent=e.message}finally{if(panel.isConnected)preview.disabled=false}
  };
  downloadButton.onclick=async()=>{if(!previewed)return;const submitted=previewed;downloadButton.disabled=true;try{const response=await fetch('api/outing-zip',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(submitted)});if(!response.ok)throw Error(await response.text());download(submitted.anonymous?'mytoyota-summary-no-vin.zip':'mytoyota-outing.zip',await response.blob())}catch(e){status.textContent=e.message}finally{downloadButton.disabled=!previewed}};
 }).catch(e=>status.textContent=e.message);
}
function savedClock(d){
 if(!d?.year||!d.month||!d.day)return NaN;
 return Date.UTC(d.year,d.month-1,d.day,d.hour||0,d.minute||0,d.second||0,d.millisecond||0);
}
function transportClock(value){
 const part=String(value).match(/^(\d{4})-(\d{1,2})-(\d{1,2}) (\d{2}):(\d{2}):(\d{2})\.(\d{3})$/);
 return part?savedClock(Object.fromEntries(['year','month','day','hour','minute','second','millisecond'].map((key,i)=>[key,Number(part[i+1])]))):NaN;
}
function fieldCandidates(points,responses){
 const fields=new Map();
 for(const frame of responses){
  let lo=0,hi=points.length;
  while(lo<hi){const m=(lo+hi)>>>1;if(points[m].time<frame.time)lo=m+1;else hi=m}
  let nearest=null, distance=121, tie=false;
  for(const point of [points[lo-1],points[lo]]){
   if(!point)continue;
   const delta=Math.abs(point.time-frame.time);
   if(delta<distance){nearest=point;distance=delta;tie=false}
   else if(delta===distance)tie=true;
  }
  if(!nearest||tie)continue;
  for(let offset=0;offset<frame.bytes.length-1;offset++){
   for(const [endian,raw] of [['BE',frame.bytes[offset]*256+frame.bytes[offset+1]],['LE',frame.bytes[offset+1]*256+frame.bytes[offset]]]){
    const key=frame.did+'|'+offset+'|'+endian;
    if(!fields.has(key))fields.set(key,{did:frame.did,offset,endian,matched:new Set(),conflicts:new Set()});
    const field=fields.get(key);
    (raw===nearest.raw?field.matched:field.conflicts).add(nearest.raw);
   }
  }
 }
 return [...fields.values()].filter(f=>f.matched.size>=3&&!f.conflicts.size).sort((a,b)=>b.matched.size-a.matched.size);
}
function renderTransportCheck(c){
 c.innerHTML='<section class="card"><p>Сверка тока HV Battery (GTSE Signal ID 295) с ответами блока в GTSR. Используйте файлы одной записи. Сдвиг прибавляется к времени GTSE.</p><div class="row"><select aria-label="GTSE батареи"></select><select aria-label="Отчёт GTSR"></select><label>Сдвиг часов, мс <input type="number" id="transportOffset" min="-86400000" max="86400000" step="1" value="0"></label><button id="transportCompare" disabled>Сверить сигнал</button></div><p aria-live="polite"></p><div class="field-result"></div></section>';
 const panel=c.firstElementChild,[capture,report]=panel.querySelectorAll('select'),out=panel.querySelector('.field-result');
 const records=dataRecords().filter(r=>r.ecu?.ecuName==='HV Battery').slice().reverse();
 addChoices(capture,records.map(r=>[date(r)+' · '+r.source,r.id]),'Выберите GTSE');
 api('gtsr').then(names=>{
  addChoices(report,names.reverse().map(n=>[n,n]),'Выберите GTSR');
  panel.querySelector('button').disabled=!records.length||!names.length;
  bindOutput(panel,async status=>{
   out.replaceChildren();
   if(!capture.value||!report.value)throw Error('Выберите GTSE и GTSR.');
   const shift=panel.querySelector('input').valueAsNumber;
   if(!Number.isInteger(shift)||Math.abs(shift)>86400000)throw Error('Введите целый сдвиг от −86400000 до 86400000 мс.');
   const reportName=report.value;
   const [gtse,mapping]=await Promise.all([api('record?id='+encodeURIComponent(capture.value)),api('ecu-routes')]);
   const start=savedClock(gtse.record.date)+shift;
   const metadata=gtse.data.signalInfoList?.find(s=>s.signalId===295&&s.unitName==='A'&&s.bitLength===16);
   const route=mapping.routes.find(r=>r.id===gtse.record.ecu?.ecuId&&r.name==='HV Battery');
   if(!Number.isFinite(start)||!metadata||!metadata.mul||!metadata.div||!route)throw Error('Для сверки нужны дата GTSE, метаданные тока и известный маршрут батареи.');
   const series=gtse.data.signalDataList?.find(x=>x.signalId===295)?.dataList||[];
   const points=series.filter(p=>String(p.data??'').trim()&&Number.isFinite(Number(p.data))&&Number.isFinite(p.recordTime)).map(p=>{
    const raw=(Number(p.data)-metadata.offset)*metadata.div/metadata.mul;
    return {time:start+p.recordTime,raw:Math.round(raw),exact:Math.abs(raw-Math.round(raw))<1e-5};
   }).filter(p=>p.exact&&p.raw>=0&&p.raw<=65535).sort((a,b)=>a.time-b.time);
   if(!points.length)throw Error('В GTSE нет подходящих точек тока.');
   const first=points[0].time,last=points.at(-1).time;
   const address=route.responseCan.toUpperCase().padStart(8,'0')+(route.rxExt==null?'':' / '+route.rxExt.toString(16).toUpperCase().padStart(2,'0'));
   const query=new URLSearchParams({name:reportName,address,from:first-120,to:last+120});
   const logs=await api('gtsr-window?'+query);
   const clockText=t=>new Date(t).toISOString().replace('T',' ').replace('Z','');
   const interval='<p>GTSE: '+esc(clockText(first-shift))+' — '+esc(clockText(last-shift))+'; сдвиг '+esc(shift)+' мс; после сдвига '+esc(clockText(first))+' — '+esc(clockText(last))+'.</p>'+table(['GTSR','Начало','Конец'],logs.map(l=>textrow([l.name,l.firstClock,l.lastClock])));
   const overlapping=logs.filter(l=>transportClock(l.firstClock)<=last+120&&transportClock(l.lastClock)>=first-120);
   if(!overlapping.length){
    status.textContent='Окна записи не перекрываются с указанным сдвигом. При следующей записи сохраните GTSE Data List и транспортный журнал GTSR одного сеанса.';
    out.innerHTML=interval+'<p>Ответов известного маршрута в общем окне: 0.</p>';
    return;
   }
   const responses=overlapping.flatMap(l=>l.responses||[]).filter(r=>r.can===address).map(f=>({did:f.did,time:transportClock(f.clock),bytes:f.payload.split(' ').map(x=>parseInt(x,16))})).filter(f=>f.time>=first-120&&f.time<=last+120);
   const candidates=fieldCandidates(points,responses);
   status.textContent='Точек GTSE: '+points.length+' · ответов батареи в окне: '+responses.length+' · гипотез: '+candidates.length+'. Сопоставление в пределах 120 мс; разрешение даты GTSE может быть 1 с.';
   out.innerHTML=interval+(overlapping.some(l=>l.filteredResponses>(l.responses||[]).length)?'<p>Достигнут предел 3000 ответов на журнал. Для полной сверки выберите более короткую запись.</p>':'')+
    (candidates.length?'<p>Гипотезы по минимуму трём различным значениям без противоречий. Для подтверждения нужна независимая повторная запись.</p>'+table(['DID','Смещение в полезной нагрузке, байт','Порядок байт','Различных совпадений'],candidates.map(f=>textrow([f.did,f.offset,f.endian,f.matched.size]))):'<p>Подтверждающих совпадений в доступных ответах нет. Сохраните отдельный короткий сеанс батареи с обоими файлами.</p>');
  });
 }).catch(e=>panel.querySelector('[aria-live]').textContent=e.message);
}
