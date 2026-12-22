import './app.js'
const $=id=>document.getElementById(id)
const input=document.querySelector('textarea')
const panel=document.querySelector('dialog')
const aside=document.querySelector('aside')
const narrow=matchMedia('(max-width:800px)')
const history=[]
const fields=new Set()
const appearance=['season','tone','shape','contrast','sub']
let controller, hasPhoto=false, attachment=null
function attach(kind){
  const canvas=$('photo')
  attachment={kind,image:canvas.toDataURL('image/jpeg',.86).split(',')[1]}
  $('activePhoto').hidden=false
  $('activePhoto').querySelector('span').textContent=kind==='portrait'?'Портрет в чате':'Фото образа в чате'
  panel.close()
}
function lockPhoto(locked){
  for(const id of ['pick','outfit','attach','clear','remove'])$(id).disabled=locked
}
document.addEventListener('loadingphoto',()=>{
  forgetPhoto($('file').dataset.kind==='outfit')
  lockPhoto(true)
  $('send').disabled=true
})
document.addEventListener('loadedphoto',()=>{
  lockPhoto(false)
  $('send').disabled=false
})
document.addEventListener('outfit',()=>{
  attach('outfit')
  if(hasPhoto)$('mode').textContent='Сохранена предварительная палитра предыдущего портрета. В чате сейчас только фото образа.'
  bubble('user','Фото образа или вещи')
  bubble('assistant',(hasPhoto?'Сохранила палитру из портрета. ':'')+'Фото добавлено. Что разобрать — сочетание цветов, посадку или варианты комплекта?')
})
function layout(){
  const mobile=narrow.matches && $('welcome').hidden
  const target=mobile?$('mobilePhoto'):document.querySelector('main')
  if(aside.parentElement!==target)target.prepend(aside)
}
layout()
narrow.onchange=layout
$('profile').onclick=()=>{
  if(!panel.open) panel.showModal()
  else $('mode').scrollIntoView({block:'center'})
}
$('close').onclick=()=>panel.close()
$('reset').onclick=()=>{
  if(!$('log').children.length || confirm('Очистить переписку, портрет и настройки?')) location.reload()
}
function profile(){
  return [...fields].map(key=>$(key).parentElement.firstChild.textContent+' — '+$(key).value).join('. ')
}
function updateBrief(){
  $('brief').textContent=profile()
}
document.querySelectorAll('select').forEach(select=>select.addEventListener('change',()=>{
  fields.add(select.id)
  if(['season','sub','tone'].includes(select.id)){
    fields.add('season')
    fields.add('tone')
    if(!$('sub').selectedIndex) fields.delete('sub')
  }
  updateBrief()
}))
function bottom(){ $('scroll').scrollTop=$('scroll').scrollHeight }
const covers=['Киноварь','Индиго','Малахит','Дикая роза']
for(const [id,direction] of [['back',-1],['next',1]]){
  $(id).onclick=()=>{
    const n=(Number(document.body.dataset.cover)+direction+covers.length)%covers.length
    document.body.dataset.cover=n
    $('number').textContent='0'+(n+1)+' / 04'
    $('coverName').textContent=covers[n]
  }
}
const art=$('intro').querySelector('.muse')
aside.onpointermove=event=>{
  if(narrow.matches || event.pointerType!=='mouse')return
  const box=aside.getBoundingClientRect()
  art.style.transform='translate('+((event.clientX-box.left)/box.width-.5)*12+'px,'+((event.clientY-box.top)/box.height-.5)*8+'px)'
}
aside.onpointerleave=()=>art.style.transform=''
document.addEventListener('loadedphoto',()=>{$('status').textContent=''})
function bubble(role,text){
  $('welcome').hidden=true
  layout()
  const el=document.createElement('div')
  el.className='message '+role
  el.textContent=text
  $('log').append(el)
  bottom()
  return el
}
function forgetPhoto(keepPalette=false){
  attachment=null
  $('activePhoto').hidden=true
  if(hasPhoto && !keepPalette){
    for(const key of appearance)fields.delete(key)
    hasPhoto=false
    updateBrief()
  }
}
$('clear').onclick=()=>{
  forgetPhoto()
  $('photo').width=0
  $('photo').hidden=$('clear').hidden=$('swatches').hidden=true
  $('intro').removeAttribute('hidden')
  $('readings').textContent=''
  $('mode').textContent='Снимок убран. Проверь параметры перед использованием.'
  $('status').textContent=''
}
$('remove').onclick=()=>$('clear').click()
$('attach').onclick=()=>$('choosePhoto').showModal()
$('cancelPhoto').onclick=()=>$('choosePhoto').close()
for(const [button,id] of [['choosePortrait','pick'],['chooseOutfit','outfit']]){
  $(button).onclick=()=>{
    $('choosePhoto').close()
    $(id).click()
  }
}
document.addEventListener('portrait',()=>{
  attach('portrait')
  hasPhoto=true
  fields.delete('sub')
  appearance.slice(0,4).forEach(key=>fields.add(key))
  updateBrief()
  panel.close()
  bubble('user','Портрет для анализа')
  const result=bubble('assistant','По фото я бы начала с палитры «'+$('season').value+'». Контрастность — '+$('contrast').value.toLowerCase()+', линии лица — '+$('shape').value.toLowerCase()+'. Это предварительная оценка, освещение может её изменить.\n\nПопробуй у лица такие оттенки — '+$('names').textContent+'. Какой образ тебе нужен?')
  const chips=document.createElement('div')
  chips.className='chips'
  for(const source of $('try').children){
    const chip=source.cloneNode()
    chip.onclick=()=>{input.value='С чем сочетать оттенок «'+chip.title+'»?';resize();input.focus()}
    chips.append(chip)
  }
  result.append(chips)
  bottom()
})
document.addEventListener('badphoto',()=>{
  forgetPhoto()
  panel.close()
  bubble('assistant','Не получилось оценить фото. '+$('status').textContent)
})
function resize(){
  input.style.height='auto'
  input.style.height=input.scrollHeight+'px'
}
input.oninput=resize
input.onkeydown=e=>{
  if(e.key==='Enter'&&!e.shiftKey&&!e.isComposing){
    e.preventDefault()
    if(!controller) $('composer').requestSubmit()
  }
}
for(const item of $('ideas').children)item.onclick=()=>{
  input.value=item.lastChild.textContent
  $('composer').requestSubmit()
}
async function check(){
  try{
    const state=await (await fetch('/ready')).json()
    $('connection').textContent=state?'На этом Mac · Чат до перезагрузки страницы':
      state===null?'Запусти Ollama и попробуй снова':'Проверь наличие qwen3:1.7b и qwen3-vl:2b-instruct в Ollama'
  }catch{$('connection').textContent='Запусти Antheia.command заново'}
}
check()
$('composer').onsubmit=async e=>{
  e.preventDefault()
  if($('send').disabled)return
  if(controller){controller.abort();return}
  const content=input.value.trim()
  if(!content)return
  input.value=''
  resize()
  const user={role:'user',content}
  bubble('user',content)
  const out=bubble('assistant','Готовлю ответ…')
  out.classList.add('pending')
  controller=new AbortController()
  $('send').textContent='■'
  $('send').title='Остановить'
  $('send').setAttribute('aria-label','Остановить')
  lockPhoto(true)
  let answer='', finished=false
  try{
    const response=await fetch('/chat',{method:'POST',signal:controller.signal,
      headers:{'Content-Type':'application/json'},
      body:JSON.stringify({...attachment,profile:profile()+(fields.has('season')?'. Палитра: '+$('names').textContent:''),messages:[...history,user].slice(-13)})})
    if(!response.ok)throw Error()
    const stream=response.body.pipeThrough(new TextDecoderStream()).getReader()
    let buffer=''
    while(true){
      const {value,done}=await stream.read()
      if(done)break
      buffer+=value
      const lines=buffer.split('\n')
      buffer=lines.pop()
      for(const line of lines){
        const event=JSON.parse(line)
        if(event.error)throw Error()
        if(event.done)finished=true
        if(event.text){
          const follow=$('scroll').scrollHeight-$('scroll').scrollTop-$('scroll').clientHeight<80
          answer+=event.text
          out.textContent=answer.replaceAll('**','')
          out.classList.remove('pending')
          if(follow)bottom()
        }
      }
    }
    if(!finished||!answer.trim())throw Error()
    history.push(user,{role:'assistant',content:answer})
  }catch(err){
    out.textContent=err.name==='AbortError'?(answer+'\nОтвет остановлен').trim():'Нет ответа от локальной модели. Проверь Ollama и отправь запрос ещё раз.'
    if(!input.value)input.value=content
    resize()
    check()
    bottom()
  }finally{
    controller=null
    $('send').textContent='↑'
    $('send').title='Отправить'
    $('send').setAttribute('aria-label','Отправить')
    lockPhoto(false)
    input.focus()
  }
}
narrow.addEventListener('change',()=>requestAnimationFrame(bottom))
