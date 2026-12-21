const $=id=>document.getElementById(id)
const files=$('files'),send=$('send'),out=$('status')
let key=localStorage.getItem('salmon')||'',busy=false
function pair(value){
 const candidate=value.trim().split('#').pop()
 if(!/^[A-Za-z0-9_-]{32,128}$/.test(candidate))return false
 localStorage.setItem('salmon',key=candidate)
 return true
}
if(location.hash){pair(location.hash);history.replaceState(null,'','/')}
$('install').hidden=window.navigator.standalone||matchMedia('(display-mode: standalone)').matches
function refresh(){
 $('pair').hidden=!!key
 $('upload').hidden=!key
 $('forget').hidden=!key
 send.disabled=busy||!files.files.length
}
function forget(){
 key=''
 localStorage.removeItem('salmon')
 files.value=''
 $('list').replaceChildren()
 refresh()
}
$('forget').onclick=()=>{forget();out.textContent='Подключение удалено с устройства'}
$('pair').onsubmit=e=>{
 e.preventDefault()
 if(!pair($('link').value)){out.textContent='Проверьте ссылку из QR-кода';return}
 $('link').value=''
 out.textContent=''
 refresh()
}
files.onchange=()=>{
 out.textContent=''
 $('list').replaceChildren(...Array.from(files.files,file=>{
  const row=document.createElement('li')
  row.textContent=file.name+' · '+Math.ceil(file.size/1024)+' КБ'
  return row
 }))
 refresh()
}
async function ping(){
 try{
 const res=await fetch('/v1/health',{cache:'no-store',signal:AbortSignal.timeout(5000)})
 if(!res.ok||(await res.json()).status!=='ok')throw Error()
 $('pc').textContent='ПК в сети'
 }catch{$('pc').textContent='Нет связи · Повторить'}
}
$('pc').onclick=ping
window.addEventListener('online',ping)
window.addEventListener('pageshow',ping)
function upload(file){
 return new Promise((resolve,reject)=>{
 const x=new XMLHttpRequest()
 x.open('POST','/v1/files?name='+encodeURIComponent(file.name))
 x.setRequestHeader('Authorization','Bearer '+key)
 x.timeout=310000
 x.upload.onprogress=e=>{$('progress').value=e.loaded/file.size}
 x.onerror=x.ontimeout=()=>reject(Error('Проверьте Wi-Fi и папку на ПК перед повтором'))
 x.onload=()=>{
 if(x.status===201)return resolve()
 if(x.status===401){forget();reject(Error('Обновите подключение по QR-коду'));return}
 reject(Error(x.status===413?'Файл больше 100 МиБ':'Ошибка передачи '+x.status))
 }
 x.send(file)
 })
}
let index=0
files.addEventListener('change',()=>index=0)
send.onclick=async()=>{
 const list=Array.from(files.files)
 busy=files.disabled=$('forget').disabled=true
 $('progress').hidden=false
 refresh()
 try{
 for(;index<list.length;index++){
 const file=list[index]
 $('progress').value=0
 out.textContent='Отправка '+(index+1)+' из '+list.length
 if(!file.size||file.size>104857600)throw Error('Выберите непустые файлы до 100 МиБ')
 await upload(file)
 $('list').children[index].prepend('✓ ')
 }
 out.textContent='Сохранено на ПК — '+index
 files.value=''
 index=0
 }catch(e){out.textContent=e.message}
 finally{busy=files.disabled=$('forget').disabled=false;$('progress').hidden=true;refresh()}
}
refresh()
if('serviceWorker' in navigator)navigator.serviceWorker.register('/sw.js').catch(()=>{})
