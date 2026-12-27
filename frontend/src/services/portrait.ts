export const fields = {
  Цветотип: ['Весна', 'Лето', 'Осень', 'Зима'],
  Контрастность: ['Низкая', 'Средняя', 'Высокая'],
  'Форма лица': ['Овальная', 'Круглая', 'Квадратная', 'Вытянутая', 'Сердцевидная'],
  Линии: ['Мягкие', 'Смешанные', 'Угловатые'],
  Глаза: ['Нависшее веко', 'Круглые', 'Миндалевидные', 'Опущенные уголки', 'Монолид'],
  Стиль: ['Cute', 'Active Cute', 'Fresh', 'Cool Casual', 'Feminine', 'Soft Elegant', 'Elegant', 'Cool'],
  Работа: ['Офис и финансы', 'IT и учёба', 'Дизайн и медиа', 'Образование', 'Сервис и продажи', 'Медицина'],
  Пожелание: ['Деловой', 'Романтично', 'Ярко', 'Расслабленно', 'Без макияжа'],
};
export type Profile = Partial<Record<keyof typeof fields, string>>;
type Point = { x: number; y: number };
type Detector = { detect(canvas: HTMLCanvasElement): { faceLandmarks: Point[][] }; close(): void };

export async function analysePortrait(canvas: HTMLCanvasElement): Promise<Profile> {
  const bundle = new URL('/vision/vision_bundle.mjs', window.location.origin).href;
  let detector: Detector;
  try {
    const { FaceLandmarker, FilesetResolver } = await import(/* @vite-ignore */ bundle);
    detector = await FaceLandmarker.createFromOptions(await FilesetResolver.forVisionTasks('/vision/wasm'), {
      baseOptions: { modelAssetPath: '/vision/face.task' }, numFaces: 2,
    });
  } catch {
    throw new Error('Portrait analysis unavailable. Set your profile manually or run setup_vision.py.');
  }
  let faces: Point[][];
  try {
    faces = detector.detect(canvas).faceLandmarks;
  } finally {
    detector.close();
  }
  const face = faces[0];
  if (faces.length !== 1 || !face || face.length < 478) throw new Error('Выбери портрет одного человека анфас.');
  const ctx = canvas.getContext('2d')!;
  const median=(arr:number[])=>arr.sort((a,b)=>a-b)[Math.floor(arr.length/2)]!
  const points=face.map(({x,y})=>[x*canvas.width,y*canvas.height] as const)
  function distance(a:number,b:number){
    return Math.hypot(points[a]![0]-points[b]![0],points[a]![1]-points[b]![1])
  }
  const width=distance(234,454)
  if(width<110 || Math.abs(distance(1,234)-distance(1,454))/width>.22)
    throw Error('Нужен портрет крупнее и без поворота головы.')
  function sample(ids:number[],scale:number){
    const radius=Math.max(1,Math.round(width*scale))
    const channels:number[][]=[[],[],[]]
    for(const id of ids){
      const [x,y]=points[id]!
      if(x<radius||y<radius||x+radius>=canvas.width||y+radius>=canvas.height)
        throw Error('Лицо обрезано. Выбери другой снимок.')
      const pixels=ctx.getImageData(x-radius,y-radius,2*radius+1,2*radius+1).data
      for(let i=0;i<pixels.length;i+=4) channels.forEach((arr,k)=>arr.push(pixels[i+k]!))
    }
    return channels.map(median) as [number,number,number]
  }
  const skin=sample([50,280,101,330],.023)
  const eyes=sample([468,473],.015)
  const brows=sample([70,63,105,300,293,334],.015)
  const brightness=([r,g,b]:[number,number,number])=>.213*r+.715*g+.072*b
  const y=brightness(skin)
  if(y<36||y>245) throw Error('Плохо видны оттенки кожи. Попробуй рассеянный дневной свет.')
  const delta=Math.round(Math.abs(y-(brightness(eyes)+brightness(brows))/2))
  const ratio=distance(172,397)/width
  const length=distance(10,152)/width
  const forehead=distance(54,284)/width
  const outline=length>1.49?4:ratio<.76 && forehead>ratio+.1?5:
    length<1.29?(ratio>.84?3:2):1
  const [r,g,b]=skin
  // Пробные пороги, не статистически обученный классификатор.
  const cool=Number((g-b)-(r-g)*.55<0)
  return {
    Цветотип: fields.Цветотип[(delta >= 80 ? 2 : 0) + cool],
    Контрастность: fields.Контрастность[delta < 45 ? 0 : delta < 90 ? 1 : 2],
    'Форма лица': fields['Форма лица'][outline - 1],
    Линии: fields.Линии[ratio < .74 ? 0 : ratio < .84 ? 1 : 2],
  };
}
