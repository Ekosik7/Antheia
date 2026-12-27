import unittest
from styling import CAT, EYES, FACE, SEASONS, SWATCH, combinations, guide


def ask(*messages, profile=''):
    return guide([dict(role='user',content=m) for m in messages],profile,None)


class GuideTest(unittest.TestCase):
    def test_swatches(self):
        for season in SEASONS:
            for color,_,pattern in SWATCH.values():
                for contrast in ('Низкая','Средняя','Высокая'):
                    for _,colors in combinations(color.replace('ё','е'),season,contrast)['palettes']:
                        self.assertEqual(len(set(h for _,h in colors)),3)

    def test_face_and_eyes(self):
        for face,cheeks in FACE.items():
            for eye,liner in EYES.items():
                steps=dict(ask('Макияж на день',profile=face+' '+eye)['steps'])
                self.assertIn(cheeks,steps['Румяна'])
                self.assertIn(liner,steps['Глаза'])

    def test_outfit(self):
        first='На защиту диплома с брюками и белой рубашкой'
        self.assertIn(CAT['shirt'],ask(first)['items'])
        second=ask(first,'Замени рубашку')['items']
        self.assertIn(CAT['blouse'],second)
        self.assertNotIn(CAT['shirt'],second)
        self.assertIn(CAT['pants'],second)
        self.assertIn(CAT['pants'],ask(first,'Покажи ещё')['items'])

    def test_hair_from_portrait(self):
        plan = ask('Какую причёску мне выбрать?', profile='Овальная, Лето')
        self.assertIn('до ключиц', plan['text'])
        self.assertIn('прохладный русый', plan['text'])

    def test_routes(self):
        self.assertIsNone(ask('А причёска?'))
        self.assertNotIn('items',ask('Как наносить румяна?'))
        self.assertNotIn('steps',ask('Макияж',profile='Без макияжа'))
        self.assertNotIn('items',ask('Какой у меня типаж?'))
