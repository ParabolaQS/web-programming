#!/usr/bin/env python3
"""Download breed photographs with verifiable Commons CC/PD metadata.
Uses Wikimedia metadata APIs; writes licenses.json and any available seed image records.
Run from any directory: python3 DataBase/scripts/download_assets.py
Accepts CC BY / CC BY-SA / CC0 / public domain, plus the reviewed Birmanstrofe.jpg unrestricted-use permission.
"""
import concurrent.futures, html, io, json, re, time, urllib.parse, urllib.request
from pathlib import Path
DB_DIR = Path(__file__).resolve().parents[1]
ROOT = DB_DIR.parent
DEST = ROOT / 'FrontEnd/public/assets/cats'
DEST.mkdir(parents=True, exist_ok=True)
REVIEWED=json.loads((DB_DIR/'reviewed-assets.json').read_text()) if (DB_DIR/'reviewed-assets.json').exists() else {}
UA = 'FelisEducationalEncyclopedia/1.0 (local academic demonstration; Wikimedia attribution included)'
ARTICLES = {
 'maine-coon': 'Maine Coon', 'persian': 'Persian cat', 'siamese': 'Siamese cat',
 'british-shorthair': 'British Shorthair', 'ragdoll': 'Ragdoll', 'bengal': 'Bengal cat',
 'turkish-angora': 'Turkish Angora', 'turkish-van': 'Turkish Van', 'korat': 'Korat',
 'siberian': 'Siberian cat', 'russian-blue': 'Russian Blue',
 'norwegian-forest': 'Norwegian Forest Cat', 'chartreux': 'Chartreux',
 'birman': 'Birman', 'burmese': 'Burmese cat', 'egyptian-mau': 'Egyptian Mau',
 'japanese-bobtail': 'Japanese Bobtail', 'singapura': 'Singapura cat',
 'sphynx': 'Sphynx cat', 'australian-mist': 'Australian Mist',
 'aegean': 'Aegean cat', 'cyprus': 'Cyprus cat', 'arabian-mau': 'Arabian Mau',
 'devon-rex': 'Devon Rex'
}
FIXED = {
 'maine-coon': ['Maine coon cat.jpg', 'MCO Murmurcat Lukas Hofer (13997450237).jpg'],
 'persian': ['Persian Cat 01.jpg', 'Tortishell Persian Cat.jpg'],
 'british-shorthair': ['British shorthair cat-3113513.jpg', 'British-shorthair.png'],
 'bengal': ['A Bengal cat.jpg'],
 'turkish-angora': ['Turkse angora.jpg'],
 'turkish-van': ['Turkish Van.jpg'],
 'korat': ['Korat.jpg'],
 'siberian': ['Siberian cat.JPG'],
 'russian-blue': ['Russian Blue.jpg'],
 'norwegian-forest': ['Norsk Skogkatt.jpg'],
 'chartreux': ['Chartreux JPG01.jpg'],
 'birman': ['Birmanstrofe.jpg'],
 'australian-mist': ['Australian Mist.jpg'],
 'aegean': ['Aegean cat.jpg'],
 'cyprus': ['CyprusShorthair.jpg'],
 'arabian-mau': ['Arabian mau.jpg'],
 'devon-rex': ['Devon rex.jpg']
}
def fetch(url):
    req = urllib.request.Request(url, headers={'User-Agent':UA})
    with urllib.request.urlopen(req, timeout=25) as response:
        return response.read()
def api(domain, params):
    params.update({'format':'json','formatversion':2})
    return json.loads(fetch('https://' + domain + '/w/api.php?' + urllib.parse.urlencode(params)))
def clean(s):
    return html.unescape(re.sub('<[^>]*>','',s or '')).strip()
def article_file(article):
    data=api('en.wikipedia.org',{'action':'query','titles':article,'prop':'pageimages','piprop':'name','redirects':1})
    return data['query']['pages'][0].get('pageimage')
def photo(breed, filename, index):
    if filename in REVIEWED:
        verified=REVIEWED[filename]
        original=verified['originalUrl']
        thumb=original.replace('/commons/','/commons/thumb/')+'/960px-'+original.rsplit('/',1)[1]
        info={'url':original, 'thumburl':thumb, 'extmetadata':{
            'LicenseShortName':{'value':verified['license']}, 'LicenseUrl':{'value':verified['licenseUrl']},
            'Artist':{'value':verified['author']}}}
    else:
        data=api('commons.wikimedia.org',{'action':'query','titles':'File:'+filename,'prop':'imageinfo','iiprop':'url|extmetadata','iiurlwidth':960})
        info=data['query']['pages'][0].get('imageinfo',[{}])[0]
    meta=info.get('extmetadata',{})
    val=lambda key: clean(meta.get(key,{}).get('value',''))
    license_name=val('LicenseShortName')
    if not (any(s in license_name.lower() for s in ['cc by','cc-by','cc0','public domain','pd']) or (filename == 'Birmanstrofe.jpg' and license_name == 'Copyrighted free use')):
        raise ValueError('Unverified / unsupported license: '+license_name+' for '+filename)
    image_url=info.get('thumburl',info.get('url'))
    try:
        raw=fetch(image_url)
    except Exception:
        raw=fetch(info['url'])
    from PIL import Image
    im=Image.open(io.BytesIO(raw)).convert('RGB')
    im.thumbnail((1400,1400))
    target=DEST/(breed+('-'+str(index) if index else '')+'.jpg')
    im.save(target,quality=88,optimize=True)
    artist=val('Artist') or val('Attribution') or 'Wikimedia Commons contributor'
    source=info.get('descriptionurl','https://commons.wikimedia.org/wiki/File:'+urllib.parse.quote(filename.replace(' ','_')))
    return {'src':'/assets/cats/'+target.name, 'alt':ARTICLES[breed]+' photograph',
      'credit':artist+' · '+license_name, 'url':source,
      'license':license_name,'licenseUrl':val('LicenseUrl'), 'author':artist,
      'originalUrl':info['url'], 'changes':'Resized and converted to JPEG. Displayed with responsive cropping.',
      'originalFilename':filename}
def process(breed):
    files=FIXED.get(breed,[]).copy()
    if not files:
        name=article_file(ARTICLES[breed])
        if name: files=[name]
    result=[]
    for name in files:
        try:
            item=photo(breed,name,len(result)); result.append(item)
            print('Downloaded',breed,item['src'],flush=True)
        except Exception as e: print('SKIP',breed,name,str(e),flush=True)
        time.sleep(1.5)
    return breed,result
if __name__=='__main__':
    manifest=DB_DIR/'photo-licenses.json'
    licenses=json.loads(manifest.read_text()) if manifest.exists() else {}
    import sys
    selected=sys.argv[1:] or list(ARTICLES)
    for breed in selected:
        if breed in licenses and all((ROOT/'FrontEnd/public'/p['src'].lstrip('/')).exists() for p in licenses[breed]):
            continue
        try:
            key,images=process(breed)
            if images: licenses[key]=images
        except Exception as e: print('FAILED',breed,str(e),flush=True)
        (DB_DIR/'photo-licenses.json').write_text(json.dumps(licenses,indent=2,ensure_ascii=False)+'\n')
    seed_path=DB_DIR/'seed.json'
    if seed_path.exists():
        seed=json.loads(seed_path.read_text())
        for b in seed['breeds']:
            if b['id'] in licenses: b['images']=licenses[b['id']]
        seed_path.write_text(json.dumps(seed,indent=2,ensure_ascii=False)+'\n')
    print('Complete:',len(licenses),'breeds with local photographs. See DataBase/photo-licenses.json')
