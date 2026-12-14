// Capture actual React views with the same strictly synthetic Go replay as the offline UI tests.
const { chromium } = require('../../desktop/node_modules/playwright-core')
const { execFileSync } = require('node:child_process')
const { mkdirSync, writeFileSync } = require('node:fs')
const { resolve, join } = require('node:path')
const assert = require('node:assert/strict')
const root = resolve(__dirname, '../..')
const temp = join(root, '.local', 'demo')
const desktop = join(root, 'desktop')
const sample = JSON.parse(execFileSync('go',['run','./preview'],{cwd:desktop,encoding:'utf8'})).demo
assert.equal(sample.mode,'demo')
assert.ok(!sample.home)
assert.equal(sample.history.length,21)
async function main(){
  mkdirSync(temp,{recursive:true})
  const browser = await chromium.launch({headless:true})
  try {
    const page = await browser.newPage({viewport:{width:1180,height:780},deviceScaleFactor:2, locale:'zh-CN'})
    const blocked=[]
    page.on('pageerror',err=>blocked.push(err.message))
    await page.route('**/*',route=>{
      const url=new URL(route.request().url())
      const name=url.pathname.slice(1)||'index.html'
      if(url.origin!=='http://sessiondelta.test'||!['index.html','app.css','app.js'].includes(name)){
        blocked.push('nonlocal request')
        return route.abort()
      }
      return route.fulfill({path:join(desktop,'dist',name)})
    })
    await page.addInitScript(d=>{
      window.runtime={EventsOn:()=>()=>{},WindowIsMaximised:async()=>false}
      window.go={main:{App:{Get:async()=>structuredClone(d)}}}
    },sample)
    await page.goto('http://sessiondelta.test/')
    await page.locator('.ranks').waitFor()
    const meta={logo:await page.locator('.brand svg').evaluate(e=>e.outerHTML)}
    const button=text=>page.getByRole('button',{name:text,exact:true}).first()
    async function snap(name,targets){
      await page.mouse.move(3,3)
      await page.waitForTimeout(370)
      await page.evaluate(()=>document.fonts.ready)
      meta[name]={}
      for(const [id,locator] of Object.entries(targets)){
        const box=await locator.boundingBox()
        assert.ok(box)
        meta[name][id]=Object.values(box).map(Math.round)
      }
      await page.screenshot({path:join(temp,name+'.png'),animations:'disabled'})
      console.log(name,meta[name])
    }
    const home={table:page.locator('.ranks'),top:page.locator('.item').first(),sort:button('按增长'),report:button('诊断报告')}
    await button('按占用').click()
    assert.match(await home.top.innerText(),/18\.00 GiB/)
    assert.match(await home.top.innerText(),/\b0 B/)
    await snap('size',home)
    await button('按增长').click()
    assert.match(await home.top.innerText(),/\+4\.00 GiB/)
    await snap('growth',home)
    await home.top.click()
    await page.locator('.members').waitFor()
    const child=page.locator('.node').filter({hasText:'+1.50 GiB'})
    assert.match(await child.innerText(),/\+1\.50 GiB/)
    assert.equal(await page.locator('.node').count(),4)
    await snap('detail',{modal:page.locator('.modal'),members:page.locator('.members'),child})
    await page.keyboard.press('Escape')
    await button('诊断报告').click()
    const preview=page.locator('.report pre')
    await preview.waitFor()
    const text=await preview.innerText()
    assert.match(text,/S1.*4096/)
    for(const row of sample.report.groups) assert.ok(!text.includes(row.id)&&!text.includes(row.title))
    await snap('report',{modal:page.locator('.modal'),hint:page.locator('.report .hint'),pre:preview,copy:button('复制预览内容')})
    assert.deepEqual(blocked,[])
    writeFileSync(join(temp,'meta.json'),JSON.stringify(meta,null,2))
  }finally{await browser.close()}
}
main().catch(err=>{console.error(err);process.exitCode=1})
