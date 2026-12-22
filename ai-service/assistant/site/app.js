import {FaceLandmarker, FilesetResolver} from './vendor/vision_bundle.mjs'
const $ = id => document.getElementById(id)
const variants=[
  ['Светлая весна','Тёплая весна','Яркая весна'],
  ['Светлое лето','Холодное лето','Мягкое лето'],
  ['Мягкая осень','Тёплая осень','Глубокая осень'],
  ['Глубокая зима','Холодная зима','Яркая зима']
]
function resetSub(){
  $('sub').replaceChildren(...['Базовая',...variants[index('season')]].map(t=>new Option(t,t)))
}
const options = {
  animal:['Без мотива','Кошка','Лиса','Оленёнок','Щенок','Кролик'],
  faceStyle:['Не выбрано','Cute','Active Cute','Fresh','Cool Casual','Feminine','Soft Elegant','Elegant','Cool'],
  silhouette:['Не выбрано','Драматик','Натурал','Классик','Гамин','Романтик'],
  season:['Весна','Лето','Осень','Зима'],
  contrast:['Низкая','Средняя','Высокая'],
  shape:['Мягкие','Смешанные','Угловатые'],
  tone:['Тёплый','Холодный'],
  job:['Офис и финансы','IT и учёба','Дизайн и медиа','Образование','Сервис и продажи','Медицина'],
  code:['По сфере работы','Деловой','Свободный','Униформа'],
  wish:['Собранно','Романтично','Ярко','Расслабленно'],
  cut:['Брюки','Юбки','Платья'],
  makeup:['Лёгкий','Выразительный','Без макияжа'],
  hair:['Подобрать оттенок','Ближе к светлому','Ближе к тёмному','Без окрашивания']
}
const index = key => $(key).selectedIndex
const value = key => $(key).value
for(const [key,items] of Object.entries(options)){
  for(const item of items) $(key).add(new Option(item,item))
  $(key).onchange=()=>{
    if(key==='season') $('tone').selectedIndex=index('season')%2
    if(key==='tone') $('season').selectedIndex=2*Math.floor(index('season')/2)+index('tone')
    if(['season','tone'].includes(key)) resetSub()
    if(['season','tone','contrast','shape'].includes(key)) $('mode').textContent='Параметры внешности изменены вручную'
    render()
  }
}
// Палитра от светлой базы до тёмной, затем два акцента.
const palettes=[
  ['Ваниль,песок,карамель,кофе,коралл,бирюза','fff0cb eac59b c48448 5e402c ef735b 2d9992','персиковый','коралловый','золотистый блонд','медовый каштан'],
  ['Жемчуг,дымчатая роза,лаванда,сланец,малина,серо-голубой','f2eff1 ddbcca a599ba 495567 b14b70 86a5bc','пыльно-розовый','ягодный','бежево-пепельный блонд','холодный русый'],
  ['Кремовый,верблюжий,олива,шоколад,терракота,хвоя','fae6c7 c59465 88844c 493026 b35437 245449','абрикосовый','кирпичный','медно-русый','тёплый каштан'],
  ['Белый,ледяной голубой,кобальт,чернильный,вишня,изумруд','fffefd c6e0f3 2845ad 191c34 9c163c 006956','холодный розовый','вишнёвый','жемчужный блонд','холодный эспрессо']
]
const jobs=[
 ['жакет с лацканами','рубашка из поплина','лоферы','сумка с жёсткими стенками'],
 ['трикотажный жакет','однотонный лонгслив','кеды','рюкзак'],
 ['укороченный жакет','футболка из плотного хлопка','ботинки','сумка необычной формы'],
 ['мягкий кардиган','блуза из хлопка','лоферы','вместительная сумка'],
 ['жилет','трикотажное поло','закрытые туфли без каблука','сумка через плечо'],
 ['кардиган','хлопковый топ','закрытая обувь','сумка для сменных вещей']
]
function render(){
  const [names,hex,blush,lip,light,dark]=palettes[index('season')]
  const variant=value('sub')
  const filter=variant.startsWith('Свет')?'brightness(1.14) saturate(.82)':variant.startsWith('Мяг')?'saturate(.52)':variant.startsWith('Глуб')?'brightness(.74)':variant.startsWith('Яр')?'saturate(1.55)':'none'
  $('colors').style.filter=filter
  $('try').style.filter=filter
  const colors=names.split(',')
  const c=index('contrast'), w=index('wish'), j=index('job'), k=index('cut')
  const dress=index('code')||[1,2,2,2,2,3][j]
  const formal=dress===1
  const [layer,top,shoes,bag]=jobs[j]
  const accent=colors[w===2?4:5]
  const base=[0,1,0][c], second=[1,2,3][c]
  const lines=['Мягкая драпировка и округлый вырез','Прямой крой и слегка скруглённый вырез','Чёткая линия плеч и V-образный вырез'][index('shape')]
  const detail=['ремень с лаконичной пряжкой','небольшой шёлковый платок','контрастная сумка','мягкий шарф'][w]
  const bottom=[['прямые брюки','юбка миди','платье-футляр'],['свободные брюки','юбка А-силуэта','платье-рубашка']][formal?0:1][k]
  const office=[formal?'классический жакет':layer,k===2?'':formal?'однотонная рубашка':top,bottom,formal?'лоферы':shoes,formal?bag:detail].filter(Boolean)
  const off=[['джинсы прямого кроя','сатиновая юбка','платье с запахом'][k],k===2?'короткий жакет':['рубашка','блуза с бантом','топ с принтом','мягкий джемпер'][w],['лоферы','балетки','ботильоны','кеды'][w],detail]
  const makeup=['Тонкий слой румян ('+blush+'), тушь и тонированный бальзам.','Помада — '+lip+' оттенок. Добавь '+(c===2?'чёткую стрелку':'растушёванную линию вдоль ресниц')+'.','Оставь лицо без макияжа. Попробуй оттенок «'+accent+'» у лица.'][index('makeup')]
  const hair=[c===2?dark:light,light,dark,'Оставь свой оттенок'][index('hair')]
  $('title').textContent=(index('sub')?variant:value('season'))+' · '+value('contrast').toLowerCase()+' контрастность'
  $('colors').replaceChildren(...hex.split(' ').map((h,i)=>{
    const chip=document.createElement('span')
    chip.style.background='#'+h
    chip.title=colors[i]
    return chip
  }))
  $('names').textContent=colors.join(' · ')
  $('try').replaceChildren(...hex.split(' ').map((h,i)=>{
    const b=document.createElement('button')
    b.style.flex=1; b.style.background='#'+h
    b.title=colors[i]
    b.setAttribute('aria-label',colors[i])
    b.onclick=()=>{for(const el of $('try').children) el.style.flex=el===b?6:1}
    return b
  }))
  const work=dress===3?'На смене оставь утверждённую форму. По дороге на работу подойдут '+layer+', '+bottom+' и '+bag+'.':office.join(', ')+'.'
  const sections=[
    ['На работу · '+value('job').toLowerCase(),work+' Для свободной части комплекта попробуй сочетание «'+colors[base]+'» и «'+colors[second]+'».'],
    ['Вне работы',off.join(', ')+'. Цвет акцента — '+accent+'.'],
    ['Стиль одежды',['Чёткая классика','Мягкая романтика','Выразительный городской стиль','Повседневный стиль'][w]+'. '+lines+'.'],
    ['Макияж',makeup],['Волосы',hair+'. '+['Попробуй плавные волны.','Попробуй лёгкую текстуру у лица.','Попробуй ровный срез.'][index('shape')]]
  ]
  const motif=['','Нарисуй тонкую приподнятую стрелку.','Вытяни тени к виску.','Сделай акцент тушью на центре ресниц.','Мягко продолжи линию ресниц вниз у внешнего уголка.','Попробуй лёгкий румянец на яблочках щёк.'][index('animal')]
  if(motif && index('makeup')!==2) sections[3][1]+=' '+motif
  const faceTip=['','округлый воротник','крупный принт с плавными линиями','тонкая полоска','лаконичная куртка','блуза с драпировкой','небольшие серьги','выразительный воротник','чёткие лацканы'][index('faceStyle')]
  const silhouetteTip=['','длинные вертикальные линии','свободная посадка','симметричный крой','короткие контрастные слои','мягкие складки на талии'][index('silhouette')]
  if(faceTip || silhouetteTip) sections.push(['Что ещё примерить',[faceTip,silhouetteTip].filter(Boolean).join(', ')+'.'])
  $('looks').replaceChildren(...sections.map(([title,body])=>{
    const article=document.createElement('article')
    const h=document.createElement('h3'),p=document.createElement('p')
    h.textContent=title;p.textContent=body[0].toUpperCase()+body.slice(1)
    article.append(h,p)
    return article
  }))
}
$('sub').onchange=render
resetSub()
render()
const canvas=$('photo'), ctx=canvas.getContext('2d',{willReadFrequently:true})
const median=arr=>arr.sort((a,b)=>a-b)[Math.floor(arr.length/2)]
function analyse(face){
  const points=face.map(({x,y})=>[x*canvas.width,y*canvas.height])
  function distance(a,b){
    return Math.hypot(points[a][0]-points[b][0],points[a][1]-points[b][1])
  }
  const width=distance(234,454)
  if(width<110 || Math.abs(distance(1,234)-distance(1,454))/width>.22)
    throw Error('Нужен портрет крупнее и без поворота головы.')
  function sample(ids,scale){
    const radius=Math.max(1,Math.round(width*scale))
    const channels=[[],[],[]]
    for(const id of ids){
      const [x,y]=points[id]
      if(x<radius||y<radius||x+radius>=canvas.width||y+radius>=canvas.height)
        throw Error('Лицо обрезано. Выбери другой снимок.')
      const pixels=ctx.getImageData(x-radius,y-radius,2*radius+1,2*radius+1).data
      for(let i=0;i<pixels.length;i+=4) channels.forEach((arr,k)=>arr.push(pixels[i+k]))
    }
    return channels.map(median)
  }
  const skin=sample([50,280,101,330],.023)
  const eyes=sample([468,473],.015)
  const brows=sample([70,63,105,300,293,334],.015)
  const brightness=([r,g,b])=>.213*r+.715*g+.072*b
  const y=brightness(skin)
  if(y<36||y>245) throw Error('Плохо видны оттенки кожи. Попробуй рассеянный дневной свет.')
  const delta=Math.round(Math.abs(y-(brightness(eyes)+brightness(brows))/2))
  const ratio=distance(172,397)/width
  const [r,g,b]=skin
  // Пробные пороги, не статистически обученный классификатор.
  const cool=Number((g-b)-(r-g)*.55<0)
  $('tone').selectedIndex=cool
  $('contrast').selectedIndex=delta<45?0:delta<90?1:2
  $('season').selectedIndex=(delta>=80?2:0)+cool
  resetSub()
  $('swatches').hidden=false
  $('shape').selectedIndex=ratio<.74?0:ratio<.84?1:2
  $('mode').textContent='Предварительная оценка по фото. Можно изменить любой параметр.'
  $('readings').textContent='Разница яркости — '+delta+' из 255. Ширина челюсти относительно скул — '+Math.round(100*ratio)+'%.'
  render()
}
let detector
for(const id of ['pick','outfit']) $(id).onclick=()=>{
  $('file').dataset.kind=id==='pick'?'portrait':'outfit'
  $('file').click()
}

$('file').onchange=async()=>{
  const file=$('file').files[0]
  if(!file)return
  document.dispatchEvent(new Event('loadingphoto'))
  $('pick').disabled=true
  $('status').textContent=$('file').dataset.kind==='outfit'?'Подготавливаю снимок…':'Ищу точки лица на снимке…'
  $('readings').textContent=''
  $('clear').hidden=false
  $('swatches').hidden=true
  canvas.hidden=true
  $('intro').removeAttribute('hidden')
  try{
    const bitmap=await createImageBitmap(file)
    const scale=Math.min(1,1200/Math.max(bitmap.width,bitmap.height))
    canvas.width=Math.round(bitmap.width*scale)
    canvas.height=Math.round(bitmap.height*scale)
    ctx.drawImage(bitmap,0,0,canvas.width,canvas.height)
    bitmap.close()
    canvas.hidden=false
    $('intro').setAttribute('hidden','')
    if($('file').dataset.kind==='outfit'){
      $('status').textContent='Фото образа добавлено на этом Mac'
      document.dispatchEvent(new Event('outfit'))
      return
    }
    if(!detector){
      const files=await FilesetResolver.forVisionTasks('./vendor/wasm')
      detector=await FaceLandmarker.createFromOptions(files,{
        baseOptions:{modelAssetPath:'./vendor/face.task'},numFaces:2,runningMode:'IMAGE'
      })
    }
    const faces=detector.detect(canvas).faceLandmarks
    if(faces.length!==1) throw Error('Выбери снимок, на котором хорошо видно одно лицо.')
    analyse(faces[0])
    document.dispatchEvent(new Event('portrait'))
    $('status').textContent='Портрет обработан на этом устройстве'
  }catch(error){
    $('status').textContent=error.message
    document.dispatchEvent(new Event('badphoto'))
    $('mode').textContent='Новый снимок не удалось оценить. Ниже остаются прежние настройки.'
  }finally{
    $('file').value=''
    $('pick').disabled=false
    document.dispatchEvent(new Event('loadedphoto'))
  }
}
