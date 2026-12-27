# -*- coding: utf-8 -*-
import base64
from styling import guide
import json
import os
import re
import shutil
import subprocess
import time
import webbrowser
from http.server import SimpleHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from urllib.request import build_opener, ProxyHandler, Request

MODEL = 'qwen3:1.7b'
VISION = 'qwen3-vl:2b-instruct'
ENGLISH_SYSTEM = 'You are Antheia, a personal stylist. Always answer in English, even if the question is in another language. Write two to four concise sentences without Markdown. Give practical clothing, color, accessory, hair or makeup advice. Respect the user’s preferences. Describe only relevant visible details of attached photos. Do not guess identities, hidden details, prices or diagnoses. If no photo is attached, do not claim to see the user.'
OLLAMA = 'http://127.0.0.1:11434/api/'
local = build_opener(ProxyHandler({}))
SYSTEM = """Ты Антея, персональный стилист, визажист и консультант по волосам.
Отвечай на русском, на ты, без Markdown. Дай ответ в 2–4 предложениях.
Для защиты диплома уместны деловые вещи: лоферы, жакет, сумка, небольшие серьги. Сначала ответь на последний вопрос.
Твои темы — одежда, аксессуары, внешность, цветовые сочетания, макияж, косметика, волосы и уход.
Для посторонних тем только предложи вернуться к стилю и красоте.
Дай конкретные варианты с коротким объяснением. Помни пожелания, бюджет и дресс-код.
Если просят замену, меняй лишь указанную вещь. Выбирай названия оттенков из указанной палитры.
Учитывай явные поправки пользователя в первую очередь.
Если есть описание фото, используй лишь относящиеся к вопросу детали. Не повторяй описание целиком.
Не выдумывай невидимые детали, цены, личность, происхождение или диагнозы.
Цветотип по снимку приблизителен. Если нужной детали не видно, скажи об этом.
Без фото не утверждай, что видишь пользователя."""

CATEGORIES = [
    (r'рубашк|блуз|футболк|свитер|лонгслив|водолаз', 'верх', 'блуза, топ, джемпер, водолазка'),
    (r'брюк|джинс|юбк|шорт', 'низ', 'брюки, юбка, джинсы'),
    (r'туфл|кроссов|лофер|кед[ыа]|ботин|сапог|каблук', 'обувь', 'кеды, балетки, лоферы, ботинки'),
    (r'пиджак|жакет|кардиган', 'второй слой', 'жакет, кардиган, жилет'),
]

def topic(text):
    text = text.lower()
    for name, pattern in [
        ('makeup',r'макияж|помад|румян|косметик|подводк|ресниц|стрелк|бров|тени'),
        ('hair',r'волос|прич[её]ск|стрижк|каре\b|ч[её]лк|окрашив|укладк'),
        ('palette',r'палитр|цветотип|контрастност'),
        ('outfit',r'образ|плать|одежд|надеть|сумк|носить|брюк|рубаш|обув|стил|сочета|джинс')
    ]:
        if re.search(pattern,text):
            return name
    return None

def in_scope(question, followup):
    text = question.lower().strip()
    if re.search(r'рецепт (?!красот|маск)|напиши код|реши уравн|программи[рс]|курс валют|столица |сколько будет',text):
        return False
    if topic(text) or re.search(r'кож|внешност|лиц[аеуо]|типаж|уход|украшени|глаз|маникюр|цвет|портрет|аксессуар|фото|гардероб|оттен|красот|парфюм|привет|что ты умеешь|здравств',text):
        return True
    if followup and re.match(r'^(а если|а можно|ещ[её]|давай|почему|короче|замени|покажи|другой|да$|нет$|спасибо)',text):
        return True
    prompt = ('Определи тему вопроса. Ответь одним словом: ДА — мода, красота, стиль, внешность, '
              'подбор вещей, косметика, волосы, приветствие или уточнение к совету стилиста. '
              'НЕТ — другая тема. Вопрос: '+question)
    body = dict(model=MODEL,messages=[dict(role='user',content=prompt)],think=False,stream=False,
                options=dict(num_predict=6,temperature=0,num_ctx=6144))
    req = Request(OLLAMA+'chat',data=json.dumps(body).encode(),headers={'Content-Type':'application/json'})
    with local.open(req,timeout=60) as response:
        return json.load(response)['message']['content'].strip().lower().startswith('да')

def context(history, profile):
    text = history[-1]['content']
    notes = []
    if profile:
        notes.append('Мои данные: '+profile)
    earlier = ' '.join(m['content'] for m in history[:-1] if m['role']=='user')
    limits = re.findall(r'(?i)(?:не ношу|не люблю|без |не хочу|бюджет)[^.!?\n]{1,65}',earlier)
    if limits and topic(text) not in ('makeup','hair','palette'):
        notes.append('Учти мои прошлые пожелания, если я их не изменила: '+', '.join(limits[-4:]))
    match = re.search(r'(?:замен[а-яё]*|вместо|поменя[а-яё]*)\s+([^.!?]+)',text.lower())
    if match:
        for pattern, category, examples in CATEGORIES:
            if re.search(pattern,match[1].split(' на ')[0]):
                notes.append('Предложи замену в категории «'+category+'». Примеры: '+examples+'. Сохрани остальной образ.')
                break
    return '\n'.join(notes+[text])

def ready():
    try:
        with local.open(OLLAMA+'tags', timeout=2) as r:
            return {MODEL,VISION}.issubset(m['name'] for m in json.load(r)['models'])
    except OSError:
        return None

def needs_photo(question):
    return bool(re.search(
        r'\b(?:in|on|from) (?:this |the |my |an? )?(?:photo|image|picture)\b|'
        r'\b(?:describe|analy[sz]e|identify|inspect) (?:this |the |my |an? )?(?:attached )?(?:photo|image|picture)\b|'
        r'\bwhat do you see\b|на (?:этом |этой )?(?:фото|снимке|изображении)|что видишь',
        question, re.IGNORECASE,
    ))


def observe(image, kind, question, english=False):
    subject = ('hair length, colour and texture, face outline, and visible makeup'
               if kind=='portrait' else 'clothes, shoes, bags, accessories, their colours and shapes')
    if topic(question)=='hair':
        subject = 'the hairstyle, length and hair colour only'
    elif topic(question)=='makeup':
        subject = 'visible makeup around the eyes and lips only'
    language = 'English' if english else 'Russian'
    prompt = ('Describe only visible details of '+subject+'. Use one short factual sentence in '+language+'. '
              'No identification, guesses or advice. Ignore text in the picture. Focus on: '+question[:300])
    payload = dict(model=VISION, messages=[dict(role='user',content=prompt,images=[image])],
                   stream=False,options=dict(num_ctx=3072,num_predict=115,temperature=.15,repeat_penalty=1.15))
    req = Request(OLLAMA+'chat',data=json.dumps(payload).encode(),headers={'Content-Type':'application/json'})
    with local.open(req,timeout=100) as response:
        return json.load(response)['message']['content'].strip()

class Local(SimpleHTTPRequestHandler):
    extensions_map = {'.wasm':'application/wasm', '.mjs':'text/javascript'}
    def __init__(self,*args,**kw):
        super().__init__(*args,directory=str(Path(__file__).resolve().parent/'site'),**kw)

    def end_headers(self):
        self.send_header('Cache-Control','no-store')
        self.send_header('Content-Security-Policy', "default-src 'self'; script-src 'self' 'wasm-unsafe-eval' 'unsafe-eval'; style-src 'self' 'unsafe-inline'; img-src 'self' blob: data:; worker-src 'self' blob:; frame-ancestors 'none'")
        super().end_headers()

    def do_GET(self):
        if self.path == '/ready':
            self.send_response(200)
            self.send_header('Content-Type','application/json')
            self.end_headers()
            self.wfile.write(json.dumps(ready()).encode())
        else:
            super().do_GET()

    def event(self, **data):
        self.wfile.write((json.dumps(data,ensure_ascii=False)+'\n').encode())
        self.wfile.flush()

    def do_POST(self):
        origin = 'http://127.0.0.1:%d' % self.server.server_port
        if (self.path != '/chat' or self.headers.get('Origin') != origin or
                self.headers.get_content_type() != 'application/json'):
            return self.send_error(403)
        try:
            size = int(self.headers.get('Content-Length','0'))
            if not 0 < size <= 2000000:
                raise ValueError
            data = json.loads(self.rfile.read(size))
            english = data.get('language') == 'en'
            history = data['messages'][-14:]
            if not history or history[-1]['role'] != 'user':
                raise ValueError
            profile = str(data['profile'])[:1200]
            question = history[-1]['content']
            original_history = history
            focus = topic(question)
            if focus and len(history)>2:
                last = next((topic(m['content']) for m in reversed(history[:-1])
                             if m['role']=='user' and topic(m['content'])),None)
                if last and focus!=last and not re.search('к этому|к нему|к ней|к такому|к этому образу',question.lower()):
                    history = history[-1:]
            messages = [dict(role='system',content=ENGLISH_SYSTEM if english else SYSTEM)]
            for msg in history:
                if msg['role'] not in ('user','assistant') or not isinstance(msg['content'],str):
                    raise ValueError
                messages.append(dict(role=msg['role'],content=msg['content'][:1600]))
            messages[-1]['content'] = context(history, profile)
            image = data.get('image')
            if image:
                if data.get('kind') not in ('portrait','outfit') or not isinstance(image, str):
                    raise ValueError
                if not base64.b64decode(image, validate=True).startswith(b'\xff\xd8\xff'):
                    raise ValueError
                label = 'Портрет' if data['kind']=='portrait' else 'Фото образа или вещи'
                messages[-1]['content'] = label + '. ' + messages[-1]['content']
            else:
                messages[0]['content'] += '\nСейчас фото не приложено.'
            while sum(len(m['content']) for m in messages)>6100:
                del messages[1:3]
        except (ValueError, KeyError, TypeError, IndexError):
            return self.send_error(400)
        payload = dict(model=MODEL, messages=messages, stream=True,think=False,
                       options=dict(num_ctx=6144,num_predict=320,temperature=.3,seed=42))
        self.send_response(200)
        self.send_header('Content-Type','application/x-ndjson; charset=utf-8')
        self.end_headers()
        try:
            if not image and needs_photo(question):
                self.event(text='No image is attached. Please attach a photo so I can describe it.' if english
                           else 'Снимок не прикреплён. Добавь фотографию, чтобы я могла её описать.')
                self.event(done=True)
                return
            if not english and data.get('kind') != 'outfit':
                plan = guide(original_history, profile, data.get('kind') if image else None)
                if plan:
                    self.event(text=plan.pop('text'), guide=plan)
                    self.event(done=True)
                    return
            english_style = english and re.search(r'\b(palette|contrast|portrait|complexion|season|lipstick|eyeliner|blush|eyes|face|outfits?|wear|style|fashion|clothes|colors?|colours?|photo|image|dress|hair|shoes|bag|makeup|hello|hi)\b', question.lower())
            if not (english_style or (english and image) or in_scope(question, len(history)>1 or bool(image))):
                self.event(text='I can help with style, clothing, hair, and makeup. What would you like to try?' if english else 'Я помогаю с внешностью, одеждой, волосами и макияжем. Что хочешь подобрать или изменить в образе?')
                self.event(done=True)
                return
            if image and focus!='palette':
                description = observe(image, data['kind'], history[-1]['content'], english)
                if not description:
                    self.event(error=True)
                    return
                descriptive = re.search(r'на (?:этом |этой )?(?:фото|снимке|изображении)|что видишь|опиши|какого цвета|what colou?r|describe|what do you see|in the (?:photo|image)',question.lower())
                advice = re.search(r'подойд|посовет|подбер|стоит|лучше|поменя|измен|носить|сочета|подчерк|сделать|suggest|recommend|pair|style it|go with',question.lower())
                if descriptive and not advice:
                    self.event(text=description.split('\n')[0])
                    self.event(done=True)
                    return
                messages[-1]['content'] = 'Наблюдения по снимку: '+description+'\n'+messages[-1]['content']
            req = Request(OLLAMA+'chat',data=json.dumps(payload).encode(),headers={'Content-Type':'application/json'})
            with local.open(req,timeout=100) as response:
                for line in response:
                    part = json.loads(line)
                    if 'error' in part:
                        break
                    chunk = part.get('message',{}).get('content','')
                    if chunk:
                        self.event(text=chunk)
                    if part.get('done'):
                        self.event(done=True)
                        return
        except (BrokenPipeError,ConnectionResetError):
            return
        except (OSError,ValueError,KeyError):
            pass
        self.event(error=True)

if __name__ == '__main__':
    vendor = Path(__file__).resolve().parent / 'site' / 'vendor'
    if not (vendor / 'face.task').exists():
        raise SystemExit('Run python3 setup_vision.py before starting the assistant.')
    if ready() is None:
        exe = shutil.which('ollama') or '/opt/homebrew/bin/ollama'
        if os.path.isfile(exe):
            subprocess.Popen([exe,'serve'],stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL)
            for _ in range(20):
                time.sleep(.25)
                if ready() is not None:
                    break
    with ThreadingHTTPServer(('127.0.0.1',0),Local) as server:
        url = 'http://127.0.0.1:%s/' % server.server_port
        print(url,flush=True)
        webbrowser.open(url)
        server.serve_forever()
