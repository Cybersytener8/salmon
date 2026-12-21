const cacheName='salmon-1'
const assets=['/','/icon.png','/manifest.webmanifest','/app.js']
self.addEventListener('install',e=>e.waitUntil(caches.open(cacheName).then(c=>c.addAll(assets)).then(()=>self.skipWaiting())))
self.addEventListener('activate',e=>e.waitUntil(self.clients.claim()))
self.addEventListener('fetch',e=>{
 const u=new URL(e.request.url)
 if(e.request.method!=='GET'||u.origin!==self.location.origin||!assets.includes(u.pathname)||u.search)return
 e.respondWith(fetch(e.request).then(async res=>{
   if(res.ok)await (await caches.open(cacheName)).put(e.request,res.clone()).catch(()=>{})
   return res
 }).catch(()=>caches.match(e.request)))
})
