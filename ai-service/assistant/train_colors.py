"""Fit a smoothed conditional color distribution from Polyvore item names."""
import json
import re
import sys
import tarfile
from collections import Counter
from itertools import permutations
from pathlib import Path

COLORS = 'black white cream beige brown grey navy blue green red pink purple orange yellow burgundy olive'.split()
ALIASES = dict(gray='grey', ivory='cream', camel='beige', khaki='olive', lilac='purple', cobalt='blue')
CATEGORIES = {4,5,6,7,8,9,10,11,15,17,18,19,21,24,25,27,28,29,36,37,38,42,43,46,47,49,104,237,259,261,318,4495}


def pairs(archive, split):
    rows = json.load(archive.extractfile(split+'_no_dup.json'))
    for row in rows:
        colors = set()
        for item in row['items']:
            if int(item['categoryid']) not in CATEGORIES:
                continue
            words = re.findall('[a-z]+', (item['name'] or '').lower())
            labels = {ALIASES.get(word,word) for word in words}.intersection(COLORS)
            if len(labels)==1:
                colors.update(labels)
        if len(colors)>1:
            yield sorted(colors)


def train(path):
    with tarfile.open(path) as archive:
        train_rows = list(pairs(archive,'train'))
        valid = list(pairs(archive,'valid'))
        test = list(pairs(archive,'test'))
    count = Counter(pair for row in train_rows for pair in permutations(row,2))
    prior = Counter(b for (_,b),n in count.items() for _ in range(n))

    def fit(alpha):
        model = {}
        for a in COLORS:
            options = [b for b in COLORS if b!=a]
            mass = sum(prior[b] for b in options)
            scores = {b:count[a,b]+alpha*prior[b]/mass for b in options}
            model[a] = {b:round(v/sum(scores.values()),7) for b,v in scores.items()}
        return model

    def hit(model, rows):
        hits = [b in sorted(model[a],key=model[a].get,reverse=True)[:3]
                for row in rows for a,b in permutations(row,2)]
        return round(sum(hits)/len(hits),5)

    alpha = max([1,10,30,100,300], key=lambda n:hit(fit(n),valid))
    model = fit(alpha)
    stats = dict(train=len(train_rows),valid=len(valid),test=len(test),alpha=alpha,
                 top3=hit(model,test), popularity_top3=hit(fit(1e10),test))
    print(stats)
    Path(__file__).with_name('colors.json').write_text(json.dumps(dict(stats=stats,model=model),indent=2)+'\n')


if __name__=='__main__':
    train(sys.argv[1])
