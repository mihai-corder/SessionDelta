// node tools/demo/capture.cjs && node tools/demo/render.cjs
const {chromium}=require('../../desktop/node_modules/playwright-core')
const fs=require('node:fs')
const {join,resolve}=require('node:path')
const {spawn,execFileSync}=require('node:child_process')
const {once}=require('node:events')
const root=resolve(__dirname,'../..')
const temp=join(root,'.local','demo')
const media=join(root,'docs','media')
const meta=JSON.parse(fs.readFileSync(join(temp,'meta.json'),'utf8'))
const src={}
for(const name of ['size','growth','detail','report']){
  src[name]='data:image/png;base64,'+fs.readFileSync(join(temp,name+'.png')).toString('base64')
}
src.logo='data:image/svg+xml;base64,'+Buffer.from(meta.logo.replace('<svg ','<svg xmlns="http://www.w3.org/2000/svg" ')).toString('base64')
const preview=process.argv.includes('--preview')
async function main(){
  fs.mkdirSync(media,{recursive:true})
  const browser=await chromium.launch({headless:true})
  try{
    const page=await browser.newPage()
    await page.setContent(fs.readFileSync(join(__dirname,'stage.html'),'utf8'))
    await page.evaluate(data=>init(data),{src,meta})
    const getFrame=async(t,locale)=>Buffer.from(await page.evaluate(args=>frame(args),[t,locale,preview]),'base64')
    for(const locale of ['en','zh']){
      if(preview){
        for(const t of [1,5,8,13])fs.writeFileSync(join(temp,locale+t+'.png'),await getFrame(t,locale))
        continue
      }
      const video=join(media,'demo-'+locale+'.mp4')
      const animated=join(media,'demo-'+locale+'.gif')
      const proc=spawn('ffmpeg',['-hide_banner','-loglevel','error','-y','-f','image2pipe','-framerate','30','-vcodec','mjpeg','-i','pipe:0','-an','-vf','scale=in_range=full:out_range=tv:out_color_matrix=bt709,format=yuv420p','-colorspace','bt709','-color_primaries','bt709','-color_trc','bt709','-c:v','libx264','-threads','4','-crf','15','-preset','medium','-movflags','+faststart',video],{stdio:['pipe','ignore','inherit'],windowsHide:true})
      const exited=once(proc,'exit')
      for(let i=0;i<450;i++){
        const buffer=await getFrame(i/30,locale)
        if(!proc.stdin.write(buffer))await once(proc.stdin,'drain')
      }
      proc.stdin.end()
      const [code]=await exited
      if(code!==0)throw Error('FFmpeg video error')
      execFileSync('ffmpeg',['-loglevel','error','-y','-i',video,'-vf','fps=10,scale=896:504:flags=lanczos,split[s][pal];[pal]palettegen=max_colors=192:reserve_transparent=1[p];[s][p]paletteuse=dither=none:diff_mode=rectangle','-loop','0',animated],{windowsHide:true})
      console.log(locale,fs.statSync(video).size,fs.statSync(animated).size)
    }
    fs.writeFileSync(join(media,'social-preview.png'),await getFrame(0,'cover'))
  }finally{await browser.close()}
}
main().catch(e=>{console.error(e);process.exitCode=1})
