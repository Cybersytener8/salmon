import test from 'node:test'
import assert from 'node:assert/strict'
import {spawn} from 'node:child_process'
import {once} from 'node:events'
import {createInterface} from 'node:readline'
import {readdir, readFile} from 'node:fs/promises'
import {join, resolve} from 'node:path'
import {chromium, webkit} from 'playwright'

for(const engine of [chromium,webkit]){
 test(engine.name()+' • pair, upload, reopen, disconnect', {timeout:60000}, async t=>{
  const server=spawn(resolve('node_modules/salmon-preview.exe'),[],{
   env:{...process.env,SALMON_BROWSER_TEST:'1'},stdio:['pipe','pipe','inherit']
  })
  const exited=once(server,'exit')
  t.after(async()=>{server.stdin.end();await exited})
  const lines=createInterface({input:server.stdout})[Symbol.asyncIterator]()
  const url=new URL((await lines.next()).value)
  const dir=(await lines.next()).value
  const browser=await engine.launch()
  t.after(()=>browser.close())
  const page=await browser.newPage({viewport:{width:375,height:812},hasTouch:true})
  page.setDefaultTimeout(12000)
  const errors=[]
  page.on('pageerror',e=>errors.push(e.message))
  await page.goto(url.origin)
  await page.locator('#link').fill('x'.repeat(43))
  await page.locator('#pair button').click()
  const file={name:'sample.pdf',mimeType:'application/pdf',buffer:Buffer.from('synthetic PDF')}
  await page.locator('#files').setInputFiles(file)
  await page.locator('#send').click()
  await page.locator('#pair').waitFor()
  assert.deepEqual(await readdir(dir),[])
  await page.goto(url.href)
  if(new URL(page.url()).hash)await page.reload()
  await page.locator('#upload').waitFor()
  assert.equal(new URL(page.url()).hash,'')
  await page.waitForFunction(()=>!!navigator.serviceWorker.controller)
  await page.reload()
  await page.locator('#files').setInputFiles([file,{...file,name:'тест.txt',buffer:Buffer.from('second')}])
  await page.locator('#send').click()
  await page.getByText('Сохранено на ПК — 2').waitFor()
  const names=await readdir(dir)
  assert.equal(names.length,2)
  for(const name of names){
   assert.equal(await readFile(join(dir,name),'utf8'),name.endsWith('.pdf')?'synthetic PDF':'second')
  }
  assert.ok(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth))
  const cached=await page.evaluate(async()=> (await (await caches.open('salmon-1')).keys()).map(r=>new URL(r.url).pathname))
  assert.deepEqual(cached.sort(),['/','/app.js','/icon.png','/manifest.webmanifest'])
  await page.context().setOffline(true)
  await page.reload()
  await page.locator('#upload').waitFor()
  await page.locator('#forget').click()
  await page.locator('#pair').waitFor()
  assert.deepEqual(errors,[])
 })
}
