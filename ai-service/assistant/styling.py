"""Local styling plans. External links are constructed solely from the catalog."""
import json
import re
from pathlib import Path
from urllib.parse import quote

ROOT = Path(__file__).parent
CAT = json.loads((ROOT/'catalog.json').read_text())
MODEL = json.loads((ROOT/'colors.json').read_text())['model']
SWATCH = {
    'black':('чёрный','242126','черн'), 'white':('белый','fcfaf6','белы|белая|белое|белым|белу|белой'),
    'cream':('экрю','f2e5cb','экрю|кремов|молоч|ванил'), 'beige':('бежевый','ceb18c','беж|песо'),
    'brown':('шоколад','633d31','шоколад|коричнев|карамел|кофе'), 'grey':('серый','99999e','сер[аыо]|сланец'),
    'navy':('чернильный','202841','черниль|темно-син'), 'blue':('синий','315895','сини|син[яю]|голуб|кобальт|бирюз'),
    'green':('изумруд','116456','зелен|изумруд|хво'), 'red':('красный','c23b39','красн'),
    'pink':('розовый','dca5b1','розов|дымчат|малин'), 'purple':('лаванда','a998c2','лаванд|сирен|фиолет'),
    'orange':('терракота','c26548','терракот|коралл|оранж'), 'yellow':('лимонный','f4d975','желт|лимон'),
    'burgundy':('вишня','83283d','борд|вишн|бургунд'), 'olive':('олива','808354','олив|хаки')
}
# Neutrals, related shades and accents by seasonal direction.
SEASONS = {
 'Весна':'cream beige brown orange green yellow', 'Лето':'white grey navy pink purple blue',
 'Осень':'cream brown beige olive orange green', 'Зима':'white black navy blue burgundy green',
 '':'cream navy grey blue burgundy beige'
}
ITEMS = {
 'shirt':'рубаш', 'blouse':'блуз', 'tee':'футбол', 'top':r'\bтоп\b', 'jacket':'жакет|пиджак|блейзер',
 'jeans':'джинс', 'pants':'брюк|штан', 'skirt':'юбк', 'dress':'плать', 'coat':'пальто',
 'boots':'ботин|челси', 'loafers':'лофер','trainers':'кед[аы]|кроссов','flats':'балетк',
 'bag':'сумк','cardigan':'кардиган','knit':'свитер|джемпер','puffer':'пуховик'
}
GROUPS = [('shirt','blouse','tee','top','knit'),('coat','puffer'),('jacket','cardigan'),
          ('pants','jeans','skirt','midi','dress','satin'),('boots','loafers','trainers','flats'),('bag',)]
LOOKS = [
 ('Деловой образ','pants shirt jacket loafers','офис|делов|диплом|защит|работ|собесед|финанс|экзамен'),
 ('На каждый день','jeans tee cardigan trainers','учеб|универ|город|кэжуал|повседнев|прогул|школ|it '),
 ('Мягкие линии','skirt cardigan flats bag','свидан|романт|женствен'),
 ('Вечерний выход','satin bag flats','вечер|праздник|ресторан|свадьб|корпоратив|выпускн'),
 ('Для прохлады','coat jeans knit boots','осен|прохлад|весной'),
 ('Тёплые слои','puffer knit jeans boots','зимой|зимн|мороз|холодно|снег'),
 ('Спокойный контраст','blouse midi loafers','классик|элегант|учител'),
 ('Минимализм','dress bag flats','минимал|лаконич'),
 ('Лёгкий комплект','top skirt flats','летом|летн|жарк'),
 ('Свободный крой','jacket tee jeans trainers','оверсайз|спорт|стрит')
]
TONES = {
 'Весна':('шампань','карамель','персик','коралл'),
 'Лето':('жемчуг','серо-коричневый','пыльная роза','розовое дерево'),
 'Осень':('бронза','шоколад','абрикос','терракота'),
 'Зима':('серебристый беж','графит','холодная роза','вишня'),
 '':('сатиновый беж','мягкий коричневый','розово-бежевый','оттенок губ')
}
FACE = {
 'Круглая':'Для эффекта вытяжения начни румяна над центром скулы и растушуй по диагонали к виску.',
 'Вытянутая':'Для более широкого цветового пятна веди румяна от центра щеки к уху почти горизонтально.',
 'Квадратная':'Нанеси румяна на округлую часть щеки и смягчи края круговыми движениями.',
 'Сердцевидная':'Сосредоточь румяна на яблочках щёк и мягко сведи цвет к скуле.',
 'Овальная':'Начни на верхней части щеки, растушуй по скуле и проверь границу при дневном свете.',
}
EYES = {
 'Нависшее веко':'Смотри прямо с открытыми глазами. Отметь кончик стрелки и проведи тонкую линию к внешней трети ресниц. Растушуй тени немного выше видимой складки.',
 'Круглые':'Вытяни тени к виску и смести акцент туши к внешним ресницам.',
 'Миндалевидные':'Повтори изгиб верхнего века тонкой линией. Чуть расширь её у внешнего уголка.',
 'Опущенные уголки':'Начни хвостик немного раньше внешнего уголка и направь его к концу брови.',
 'Монолид':'Нанеси самый тёмный тон вдоль ресниц и растушуй вверх в полупрозрачную дымку.'
}
BROWS = {
 'Cute':'Короткая плавная дуга и мягкое начало брови.',
 'Active Cute':'Чуть более широкая округлая бровь и заметный цвет на губах.',
 'Fresh':'Расчеши брови вверх и оставь естественный прямой контур.',
 'Cool Casual':'Сохрани прямую линию и подчеркни хвостик штрихами.',
 'Feminine':'Плавный изгиб бровей поддержит округлую растушёвку теней.',
 'Soft Elegant':'Заполни пробелы тонкими штрихами, смягчи изгиб щёточкой.',
 'Elegant':'Подчеркни плавный излом и сузь кончик брови.',
 'Cool':'Выдели прямую нижнюю линию брови и чёткий хвостик.'
}


def match(table, text):
    return next((key for key in table if key and key.lower().replace('ё','е') in text),'')


def color_key(text):
    return next((k for k,(_,_,pattern) in SWATCH.items() if re.search(pattern,text)),None)


def strips(keys):
    return [[SWATCH[k][0], '#'+SWATCH[k][1]] for k in dict.fromkeys(keys)]


def pin(words):
    return 'https://www.pinterest.com/search/pins/?q='+quote(words)


def combinations(q, season, contrast):
    options = SEASONS[season].split()
    anchor = color_key(q) or options[1]
    choices = [k for k in options if k!=anchor]
    def light(k):
        h = SWATCH[k][1]
        return sum(v*int(h[i:i+2],16) for i,v in zip((0,2,4),(.21,.72,.07)))/255
    target = {'Низкая':.15,'Высокая':.68}.get(contrast,.38)
    def score(k):
        return MODEL[anchor][k] - abs(abs(light(k)-light(anchor))-target)
    second = max(choices,key=score)
    accent = next(k for k in options[3:] if k not in (anchor,second))
    base = [anchor,second,accent]
    alternative = [anchor]+[k for k in choices if k not in base][:2]
    a,b,c = [SWATCH[k][0] for k in base]
    explicit=next((v for v in ['кобальт','бирюза','серо-голубой','дымчатая роза','карамель','коралл','бордовый','хвоя','чернильный'] if v in q),None)
    if explicit:a=explicit
    text = f'Возьми за основу оттенок «{a}». Добавь «{b}» вторым крупным пятном, например в жакете или брюках. «{c}» оставь для небольшой детали — сумки, платка или ремня.'
    if contrast=='Низкая':
        text+=' У лица оставь близкие по светлоте тона, яркий акцент перенеси ниже.'
    if contrast=='Высокая':
        text+=' Чёткий перепад светлоты удобнее создать на границе воротника и жакета.'
    first,other=strips(base),strips(alternative)
    if explicit:
        hue=['#2845ad','#2d9992','#86a5bc','#ddbcca','#c48448','#ef735b','#83283d','#245449','#191c34']
        code=hue[['кобальт','бирюза','серо-голубой','дымчатая роза','карамель','коралл','бордовый','хвоя','чернильный'].index(explicit)]
        first[0]=other[0]=[explicit,code]
    return dict(text=text, palettes=[['База · второй цвет · акцент',first],['Другой вариант',other]],pin=pin(f'{anchor} {second} {accent} outfit women'))


def beauty(q, profile, season, contrast):
    info = q+' '+profile
    face = match(FACE,info)
    eye = match(EYES,info)
    style = match(BROWS,info)
    lines = match(['Мягкие','Угловатые','Смешанные'],info)
    if 'без макияжа' in info and not re.search('все же|передумал',q):
        return dict(text='Оставим кожу без декоративной косметики. Можно расчесать брови по росту волос и подобрать у лица платок из твоей палитры.')
    if re.search('навис',q): eye='Нависшее веко'
    if not eye:
        eye = 'Нависшее веко' if 'навис' in q else 'Круглые' if 'круглые глаз' in q else ''
    if not face:
        face = next((f for f in FACE if f.lower()[:-2] in q and 'лиц' in q),'')
    if not season:
        if 'тепл' in info: season='Весна'
        elif 'холодн' in info: season='Лето'
    glow,shade,cheek,lip = TONES[season]
    sharp = lines=='Угловатые'
    brow = BROWS.get(style,'Подчеркни излом брови и растушуй начало.' if sharp else 'Прорисуй пробелы по росту волосков, оставь начало брови полупрозрачным.')
    blush = FACE.get(face,'Начни с одной точки на верхней части щеки и растушуй к виску. Для более мягкого эффекта перенеси цвет ближе к центру.')
    liner = EYES.get(eye,'Прокрась межресничное пространство карандашом и растушуй внешний край маленькой кистью.')
    bold = bool(re.search('ярк|вечер|выразительн|праздник',info)) and 'легк' not in q
    if contrast=='Низкая' or 'нежн' in q or 'нюд' in q:
        bold=False
    finish = 'Обведи контур карандашом в тон и нанеси помаду плотным слоем.' if bold else 'Вбей помаду пальцем в центр и растушуй к краям.'
    if re.search('кошк|лис[аьы]',info): liner+=' Для вытянутого эффекта направь хвостик к виску.'
    if 'олененок' in info: liner+=' Подчеркни тушью центр верхних ресниц.'
    parts=[
        ['Глаза',f'Свет на веке — {glow}, вдоль ресниц — {shade}. {liner}'],
        ['Брови',brow],
        ['Румяна',f'Оттенок — {cheek}. {blush}'],
        ['Губы',f'Ориентир — {lip}. {finish}']
    ]
    focus = next((i for i,p in enumerate(['стрел|глаз|тен[ьи]|век','бров','румян','помад|губ']) if re.search(p,q)),0)
    parts.insert(0,parts.pop(focus))
    if 'типаж' in q or 'форм' in q:

        intro = f'Ориентир по пропорциям — {face.lower()} форма лица. ' if face else 'Для очертания лица нужен портрет анфас или выбор формы в профиле. '
        intro += ('Линии лица — '+lines.lower()+'. ' if lines else '')+'Цветотип описывает оттенки, а типаж зависит ещё от формы и пропорций черт. Проверь подсказку в профиле.'
    else:
        intro = ('Начни с акцента на губах, глаза оставь спокойнее.' if bold else 'Для мягкого макияжа оставь один акцент и размытые границы.')
    if style: intro+=' Твой ориентир в профиле — '+style+'.'
    elif lines:
        intro+=' '+{'Мягкие':'Мягкие линии можно повторить округлой растушёвкой без жёстких границ.',
                     'Угловатые':'Чёткие линии можно повторить тонкой графичной стрелкой.',
                     'Смешанные':'Попробуй сочетать точный контур ресниц с мягкой растушёвкой щёк.'}[lines]
    if not season: intro+=' Пока даю нейтральную палитру. Для персонального разбора добавь портрет.'
    if not face or not eye: intro+=' В профиле можно уточнить форму лица и глаз.'
    shades={
        'Весна':['efd6a1','ad7140','ec9775','eb6654'],
        'Лето':['e8dede','796467','c38489','a75e6e'],
        'Осень':['bf7842','5c392f','eda16f','b45136'],
        'Зима':['d4c6c0','494954','cc7693','891835'],
        '':['dfc6b2','795746','c7897d','b27073']
    }
    makeup_colors=[[name,'#'+code] for name,code in zip(TONES[season],shades[season])]
    return dict(text=intro,steps=parts,palettes=[['Веко · контур · румяна · губы',makeup_colors]],
                cosmetics=['румяна '+cheek,'помада '+lip] if season else ['румяна розово-бежевые','помада нюдовая'],pin=pin(('вечерний' if bold else 'дневной')+' макияж '+eye+' '+lip))


def outfit(q, prior, profile, season, contrast):
    situation = next((row for row in LOOKS if re.search(row[2],q)),None)
    context = prior+' '+profile
    if not situation:
        situation = next((row for row in LOOKS if re.search(row[2],context)),LOOKS[1])
    label,template,_ = situation
    wanted = template.split()
    # The current request takes priority over stored and earlier preferences.
    for part in (profile,prior,q):
        for key,pattern in ITEMS.items():
            hit=re.search(pattern,part)
            if not hit: continue
            group=next(g for g in GROUPS if key in g)
            pos=next((i for i,x in enumerate(wanted) if x in group),len(wanted))
            if re.search(r'(?:без|не ношу|не люблю|не хочу|вместо|убери)\s+\w*\s*$',part[:hit.start()]):
                if pos<len(wanted) and wanted[pos]==key:
                    wanted.pop(pos)
                continue
            wanted[pos:pos+1]=[key]
    replacements={'shirt':'blouse','blouse':'shirt','tee':'top','top':'tee','pants':'midi','jeans':'pants','skirt':'pants','loafers':'flats','flats':'loafers','trainers':'loafers','jacket':'cardigan','cardigan':'jacket','knit':'cardigan','boots':'loafers'}
    for key,alt in replacements.items():
        if key in wanted and re.search(r'замен\w* (?:\w+ )?('+ITEMS[key]+')',q) and ' на ' not in q:
            wanted[wanted.index(key)]=alt
            break
    if re.search('без юб|не ношу юб',q):
        wanted=['pants' if k in ('skirt','midi') else k for k in wanted]
    if re.search('без плать|не ношу плать',q) and ('dress' in wanted or 'satin' in wanted):
        wanted=['blouse','pants','flats','bag']
    if re.search('другой вариант|еще вариант|покажи еще|другой образ',q):
        for key,alt in replacements.items():
            if key in wanted and not re.search(ITEMS[key],prior) and not re.search(ITEMS.get(alt,'^$'),prior):
                wanted[wanted.index(key)]=alt
                break
        if 'bag' not in wanted and 'без сум' not in prior:
            wanted.append('bag')
    if 'dress' in wanted or 'satin' in wanted:
        wanted=[k for k in wanted if k not in GROUPS[0]]
    if not wanted: return None
    if not set(wanted).intersection(GROUPS[3]):wanted.insert(0,'jeans' if 'брюк' in q else 'pants')
    if not set(wanted).intersection(GROUPS[0]+('satin','dress')):wanted.append('top')
    if not set(wanted).intersection(GROUPS[4]):wanted.append('flats' if 'балет' not in q else 'loafers')
    wanted=list(dict.fromkeys(wanted))
    items=[CAT[k] for k in wanted]
    colors=[color_key(x['query']) for x in items]
    names=[x['query'] for x in items]
    text=label+' — '+', '.join(names)+'.'
    if 'бюджет' in q or re.search(r'\d+.*(?:тыс|тг|₸|тенге)',q):
        text+=' У меня нет текущих цен. Проверь общую сумму по ссылкам перед покупкой.'
    if season:
        text+=f' Для палитры «{season}» примерь у лица оттенок «{SWATCH[SEASONS[season].split()[0]][0]}».'
    if contrast=='Низкая':text+=' Смягчи перепад между светлым и тёмным слоем с помощью промежуточного тона.'
    if contrast=='Высокая':text+=' Оставь светлый воротник видимым под тёмным слоем.'
    return dict(text=text,items=items,palettes=[['Оттенки комплекта',strips([c for c in colors if c])]],pin=pin('женский образ '+' '.join(names[:3])))


def hair(profile, season, contrast):
    face = match(FACE, profile)
    cut = {
        'Круглая': 'Попробуй удлинённое каре с передними прядями ниже подбородка и небольшим объёмом у корней.',
        'Вытянутая': 'Попробуй чёлку-шторку и мягкие волны на уровне скул, чтобы добавить объём по бокам.',
        'Квадратная': 'Попробуй слои чуть ниже линии челюсти и уложи кончики от лица.',
        'Сердцевидная': 'Попробуй боб до подбородка с объёмом у кончиков и боковым пробором.',
        'Овальная': 'Попробуй длину до ключиц и пряди от уровня скул. Уложи их от лица на круглую щётку.',
    }.get(face, 'Начни с пробора чуть сбоку и мягкого изгиба прядей у лица.')
    shade = {'Весна': 'медовый русый', 'Лето': 'прохладный русый',
             'Осень': 'тёплый каштан', 'Зима': 'холодный тёмный шоколад'}.get(season)
    if shade and 'без окрашивания' not in profile:
        cut += f' Если хочется сменить цвет, примерь оттенок «{shade}» при дневном свете.'
        if contrast == 'Низкая':
            cut += ' Для мягкого перехода оставь пряди у лица близкими к основному тону.'
    return dict(text=cut, pin=pin('стрижка '+face+' форма лица '+(shade or '')))


def guide(history, profile, kind):
    questions=[m['content'].lower().replace('ё','е') for m in history if m['role']=='user']
    q=questions[-1]
    profile=profile.lower().replace('ё','е')
    season=match(SEASONS,profile)
    if re.search('цветотип|палитр|я (зима|осень|весна|лето)',q):
        season=match(SEASONS,q) or season
    contrast=match(['Низкая','Средняя','Высокая'],q+' '+profile)
    if (season or match(FACE, profile)) and re.search('прическ|стрижк|цвет волос|оттенок волос', q) and not re.search('опиши|что на|как сделать|как уложить|макияж|одежд|какого цвета', q):
        return hair(profile, season, contrast)
    if re.search('купить|магазин',q) and re.search('помад|косметик|румян|тушь|тени|подводк',q):
        return beauty(q,profile,season,contrast)
    if kind and re.search('какого цвета|что (?:на|видишь)|опиши|какая прическа',q): return None
    if re.search('замен|вместо|без |не ношу|другой вариант|похоже|где купить|а с |покажи еще|еще вариант|другой образ',q):
        last=next((v for v in reversed(questions[:-1]) if 'образ' in v or 'надеть' in v or any(re.search(p,v) for p in ITEMS.values())), '')
        if last and not re.search('макияж|волос|румян|прическ|помад|стрижк|бров|стрелк|типаж|пицц|борщ',q):
            return outfit(q,last,profile,season,contrast)
    if re.search('макияж|мейк|типаж|румян|помад|губ|подводк|стрелк|бров|тени|форм.{0,6}лиц|навис',q) and not re.search('где купить|как смыть',q):
        result=beauty(q,profile,season,contrast)
        if re.search('образ|одежд|что надеть',q):
            look=outfit(q,'',profile,season,contrast)
            if look:
                result.update(items=look['items'],palettes=look['palettes'],pin=look['pin'])
                result['text']=look['text']+' '+result['text']
        return result
    if re.search('сочета|комбинац|подойдут|палитр|оттенк|подходит|подходят|подобрать|подбери',q) and re.search('цвет|оттен|палитр|сочета',q) and not re.search('волос|красить|сумк|брюк|одежд|юбк|блуз|плать|джинс|образ',q):
        return combinations(q,season,contrast)
    if re.search('волос|стриж|прическ|челк',q):return None
    if re.search('образ|лук\\b|надеть|одеться|купить|магазин|аутфит|одежд|пинтерест|pinterest|покажи примеры|фотками|фотографии вещей|носить|комплект',q) or (kind!='outfit' and any(re.search(p,q) for p in ITEMS.values())):
        prior=next((s for s in reversed(questions[:-1]) if any(re.search(p,s) for p in ITEMS.values()) or 'надеть' in s or 'образ' in s),'')
        return outfit(q,prior,profile,season,contrast)
    return None
