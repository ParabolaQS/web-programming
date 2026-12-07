#!/usr/bin/env python3
"""Export the JSON collection into a standalone SQL database creation script."""
import json, sqlite3
from pathlib import Path
db_dir=Path(__file__).resolve().parents[1]
seed=json.loads((db_dir/'seed.json').read_text())
db=sqlite3.connect(':memory:')
db.executescript((db_dir/'schema.sql').read_text())
for category in ['Native','Landrace','Selectively developed']:
    db.execute('INSERT INTO classifications(name) VALUES(?)',(category,))
for c in seed['countries']:
    db.execute('INSERT INTO countries VALUES(?,?,?,?,?,?)',tuple(c[k] for k in ['code','name','region','lat','lng','description']))
keys=['id','name','countryCode','classification','size','coat','lifespanMin','lifespanMax','weightMin','weightMax','energy','affection','grooming','summary','history','care','health']
for b in seed['breeds']:
    db.execute('INSERT INTO breeds VALUES('+','.join('?' for _ in keys)+')',tuple(b[k] for k in keys))
    for key,kind in [('colors','color'),('temperament','temperament'),('recognition','recognition'),('sources','source')]:
        for value in b[key]: db.execute('INSERT OR IGNORE INTO breed_tags VALUES(?,?,?)',(b['id'],kind,value))
    for i,p in enumerate(b['images']):
        db.execute('INSERT INTO images(breed_id,src,alt,credit,url,position) VALUES(?,?,?,?,?,?)',(b['id'],p['src'],p['alt'],p['credit'],p['url'],i))
db.execute("INSERT INTO metadata VALUES('seeded','1')")
db.commit()
# SQLite dump orders tables alphabetically; defer foreign-key checking during import.
text='-- FELIS clean seed: schema and public content only; no users or sessions.\nPRAGMA foreign_keys=OFF;\n'+'\n'.join(db.iterdump())+'\nPRAGMA foreign_keys=ON;\n'
(db_dir/'seed.sql').write_text(text)
probe=sqlite3.connect(':memory:');probe.executescript(text)
assert probe.execute('PRAGMA foreign_key_check').fetchall()==[]
assert probe.execute('SELECT count(*) FROM breeds').fetchone()[0]==len(seed['breeds'])
print('Exported and verified DataBase/seed.sql')
