"""Rebuild FELIS's small educational seed collection; preserves downloaded photo metadata."""
import json
from pathlib import Path
DB_DIR=Path(__file__).resolve().parents[1]
C=[
('US','United States','North America',39.0,-98.0,'From the working cats of New England to breeds developed in California, explore a varied American collection.'),
('GB','United Kingdom','Europe',54.0,-2.0,'Discover sturdy British Shorthairs and the distinctive Devon Rex, shaped by different chapters of British cat fancy.'),
('IR','Iran','Asia',32.0,53.0,'Historical Persia is associated with the longhaired cats behind the Persian name; the modern breed was extensively developed abroad.'),
('TR','Türkiye','Asia',39.0,35.0,'Meet the silky Turkish Angora and the powerful Turkish Van, two distinct breeds connected with Anatolia.'),
('TH','Thailand','Asia',15.0,101.0,'Formerly Siam, Thailand is the traditional homeland of the Siamese and the silver-blue Korat.'),
('RU','Russia','Europe',59.0,70.0,'This collection connects Russia with the forest-adapted Siberian and the plush-coated Russian Blue.'),
('NO','Norway','Europe',63.0,10.0,'The Norwegian Forest Cat reflects a long association with northern forests and cold-weather coats.'),
('FR','France','Europe',46.0,2.0,'Explore the blue-coated Chartreux and the documented French development of the Birman.'),
('MM','Myanmar','Asia',21.0,96.0,'Myanmar, historically Burma, is part of the Burmese cat origin story; modern lines were also developed in the United States and Britain.'),
('EG','Egypt','Africa',27.0,30.0,'The spotted Egyptian Mau carries a strong Egyptian association, with modern breed development extending beyond its historical homeland.'),
('JP','Japan','Asia',36.0,138.0,'Discover the expressive Japanese Bobtail, recognizable for its short, individual pom-pom tail.'),
('SG','Singapore','Asia',1.35,103.82,'The Singapura is linked by name and breed tradition to Singapore; the modern breed was established in the United States and its early origin story is disputed.'),
('CA','Canada','North America',57.0,-106.0,'Canada is associated with the early hairless cats that contributed to the modern Sphynx.'),
('AU','Australia','Oceania',-25.0,134.0,'The Australian Mist was deliberately developed in Australia as a sociable companion with a softly patterned coat.'),
('GR','Greece','Europe',39.0,22.0,'The Aegean entry explores a regional island-cat population associated with the Cyclades rather than a universally recognized pedigree breed.'),
('CY','Cyprus','Europe',35.0,33.0,'Cyprus has a long history of human-cat coexistence. Its local cat population should be distinguished from the pedigreed Aphrodite breed.'),
('AE','United Arab Emirates','Asia',24.0,54.0,'The UAE is used as a map anchor for the Arabian Mau, whose regional roots extend across the Arabian Peninsula.')]
countries=[dict(zip(['code','name','region','lat','lng','description'],r)) for r in C]
rows=[
('maine-coon','Maine Coon','US','Native','Large','Long',['Brown','Silver','Red','Black','White'],['Gentle','Sociable','Playful'],12,15,5.4,10,3,5,4,
 'A big-hearted companion with tufted ears, a flowing tail, and a rugged, weather-ready coat.',
 'Established in New England, the Maine Coon developed from working cats adapted to a demanding climate. Its exact ancestral mixture is uncertain; popular seafaring origin tales are legends rather than established history. Modern breeders preserve its substantial build and easygoing character.',
 'Comb thoroughly several times a week, especially behind the ears and around the legs. Provide sturdy climbing furniture and daily interactive play.'),
('persian','Persian','IR','Selectively developed','Medium','Long',['White','Cream','Blue','Black','Silver'],['Calm','Gentle','Affectionate'],8,11,3.2,5.5,2,4,5,
 'A quiet, expressive longhair with a rounded face and an unmistakably luxurious coat.',
 'The Persian name recalls historical Persia, but the modern pedigree breed took shape in European cat fancy. Longhaired cats featured in early British shows, and generations of selection changed the face, body, and coat. A single map pin cannot capture that full history.',
 'Comb the dense coat every day and keep the eye area clean using veterinary advice. Offer gentle play and comfortable indoor spaces.'),
('siamese','Siamese','TH','Native','Medium','Short',['Seal point','Chocolate point','Blue point','Lilac point'],['Vocal','Sociable','Playful'],10,20,2.3,5.4,5,5,1,
 'Blue eyes, contrasting color points, and a famously conversational personality.',
 'The Siamese is associated with Siam, now Thailand, and was exhibited in Britain in the nineteenth century. Modern breeding emphasized a slender body and long lines. The traditional Thai type is separately recognized by some registries.',
 'Keep the short coat tidy with gentle weekly brushing. Offer climbing opportunities, food puzzles, and plenty of daily companionship.'),
('british-shorthair','British Shorthair','GB','Selectively developed','Large','Short',['Blue','Black','White','Cream','Silver'],['Calm','Independent','Gentle'],12,20,3.6,7.3,2,4,2,
 'Plush-coated and round-faced, this composed companion is often happiest close beside you.',
 'The British Shorthair developed from Britain\'s domestic cats and became a recognized show type during the growth of nineteenth-century cat fancy. Later breeding programs helped preserve and refine its sturdy build. Blue is familiar, but the breed has many colors.',
 'Comb weekly and more often during seasonal shedding. Encourage short play sessions and ask your veterinarian to assess body condition.'),
('ragdoll','Ragdoll','US','Selectively developed','Large','Long',['Seal point','Blue point','Chocolate point','Lilac point'],['Gentle','Affectionate','Sociable'],12,17,4.5,9.1,2,5,3,
 'A blue-eyed, silky-coated companion known for a relaxed and people-oriented nature.',
 'Ann Baker began developing the Ragdoll in California during the 1960s. The breed is known for its substantial body, pointed colors, and several white-marking patterns. Individual cats differ: the name is not a promise that every cat enjoys being picked up.',
 'Comb several times a week, including under the legs. Provide interactive play, stable climbing surfaces, and considerate handling.'),
('bengal','Bengal','US','Selectively developed','Medium','Short',['Brown','Silver','Snow'],['Energetic','Curious','Playful'],12,20,2.7,6.8,5,4,1,
 'An athletic explorer whose patterned coat can show striking rosettes or flowing marbling.',
 'The modern Bengal was developed through breeding programs involving domestic cats and Asian leopard cat ancestry. Established pet lines are bred Bengal to Bengal. Its map marker refers to modern breed development, not the geographic range of its wild ancestor.',
 'Offer daily active play, vertical space, and puzzle feeders. Brush the short coat gently and provide outlets for climbing and exploration.'),
('turkish-angora','Turkish Angora','TR','Native','Medium','Medium',['White','Black','Blue','Red'],['Playful','Curious','Sociable'],12,20,2.3,4.5,5,4,2,
 'A graceful, silky-coated athlete with a lively interest in everything around it.',
 'This breed is connected with Ankara, historically Angora, in Türkiye. Conservation and breeding programs helped preserve it. White cats are especially well known, but modern registries also accept many other colors.',
 'Comb the silky coat regularly and provide tall perches and interactive games. Allow daily social contact and reward-based learning.'),
('turkish-van','Turkish Van','TR','Native','Large','Medium',['White','Red and white','Cream and white','Black and white'],['Energetic','Curious','Playful'],13,17,3.6,9.0,5,4,3,
 'A powerful, semi-longhaired cat often recognized by color concentrated on the head and tail.',
 'The Turkish Van is associated with the Lake Van region. Modern pedigree lines were also developed in Britain from imported cats. The distinctive van pattern is not itself proof that an individual cat belongs to this breed.',
 'Comb regularly, adjusting for seasonal coat changes. Provide strong climbing furniture and plenty of play; supervise any access to water.'),
('korat','Korat','TH','Native','Medium','Short',['Blue'],['Loyal','Playful','Affectionate'],15,20,2.7,4.5,4,5,1,
 'A silver-blue Thai companion with a heart-shaped face and luminous green eyes.',
 'The Korat has a long cultural association with Thailand and traditions of good fortune. Its breed standard preserves a silver-blue coat and characteristic head shape. It is distinct from other blue-coated breeds such as the Russian Blue and Chartreux.',
 'Use gentle weekly grooming and offer daily companionship. Food puzzles and interactive games suit an attentive, curious cat.'),
('siberian','Siberian','RU','Native','Large','Long',['Brown','Silver','White','Black','Colorpoint'],['Playful','Affectionate','Curious'],11,18,3.5,8.0,4,4,4,
 'A strong forest cat with a seasonally changing triple coat and a soft expression.',
 'The Siberian comes from Russian domestic forest-cat populations. Formal records and breed standards developed as organized cat fancy expanded in Russia during the late twentieth century. The breed matures slowly and retains a substantial, rounded build.',
 'Comb the dense coat regularly, increasing grooming during shedding. Provide climbing space and active play. No cat breed is guaranteed to be allergy-free.'),
('russian-blue','Russian Blue','RU','Native','Medium','Short',['Blue'],['Gentle','Reserved','Loyal'],10,20,3.0,5.5,3,4,2,
 'A quiet observer with a dense silver-tipped blue coat and vivid green eyes.',
 'Tradition associates the Russian Blue with northern Russia and the port of Arkhangelsk. The breed was refined through European cat fancy, and postwar breeding helped rebuild its numbers. It is a distinct breed rather than a label for every gray cat.',
 'Brush or comb once or twice weekly. Provide predictable routines, quiet resting places, and games that reward curiosity.'),
('norwegian-forest','Norwegian Forest Cat','NO','Native','Large','Long',['Brown','White','Black','Red','Silver'],['Gentle','Independent','Playful'],13,16,3.6,8.2,4,4,4,
 'A sure-footed climber with a full ruff, bushy tail, and coat shaped by northern winters.',
 'The Norwegian Forest Cat descends from cats long associated with Norway. Its protective coat and strong build reflect that background, while modern standards preserve a recognizable pedigree type. Stories connecting it to myth and Viking voyages should be read as cultural associations.',
 'Comb regularly and more during seasonal shedding. Offer sturdy high places and daily play, with quiet companionship on the cat\'s terms.'),
('chartreux','Chartreux','FR','Native','Medium','Short',['Blue'],['Gentle','Quiet','Loyal'],8,13,3.0,7.0,3,4,2,
 'A sturdy French cat with a woolly blue coat and copper-to-gold eyes.',
 'Blue cats appear in historical French accounts, and the modern Chartreux was developed and preserved through French breeding programs. Monastery stories are part of its folklore, not a fully documented origin. Its dense coat and muscular body distinguish it from other blue breeds.',
 'Comb the thick coat regularly without overworking it. Add daily play and puzzle toys, and monitor food portions with your veterinarian.'),
('birman','Birman','FR','Selectively developed','Large','Medium',['Seal point','Blue point','Chocolate point','Lilac point'],['Gentle','Affectionate','Sociable'],9,15,3.5,6.0,3,5,3,
 'Blue-eyed and color-pointed, with the distinctive white feet known as gloves.',
 'Often called the Sacred Cat of Burma, the Birman is surrounded by temple legends. Its documented modern development took place in France, which is used for this map entry. The long coat, blue eyes, and carefully defined white gloves form its familiar appearance.',
 'Comb the silky coat several times a week and check for tangles. Provide companionship and gentle interactive play.'),
('burmese','Burmese','MM','Selectively developed','Medium','Short',['Sable','Blue','Chocolate','Lilac'],['Affectionate','Sociable','Playful'],12,18,3.0,6.0,4,5,1,
 'A compact, muscular companion with a glossy coat and an enthusiastic interest in people.',
 'Modern Burmese breeding is linked to Wong Mau, a cat brought from Burma to the United States in 1930. American and European breeding paths later produced differences in type and accepted colors. The map marks ancestral association rather than every development location.',
 'Gently groom the short coat weekly. Include daily play and social time, with a predictable routine and safe places to rest.'),
('egyptian-mau','Egyptian Mau','EG','Native','Medium','Short',['Silver','Bronze','Smoke'],['Loyal','Reserved','Playful'],10,15,2.7,6.0,5,4,1,
 'A naturally spotted athlete with green eyes and a graceful, alert stance.',
 'The Egyptian Mau carries a historical Egyptian association, while the modern pedigree population was established through breeding in Europe and North America. Claims of an unbroken pedigree from ancient Egyptian cats cannot be assumed from appearance alone.',
 'Brush gently each week and offer running, climbing, and hunting-style games. Use gradual introductions and provide quiet retreats.'),
('japanese-bobtail','Japanese Bobtail','JP','Native','Medium','Short',['White','Black and white','Red and white','Calico'],['Playful','Vocal','Sociable'],9,13,2.5,4.5,5,5,2,
 'An expressive, energetic companion with a naturally short tail unique to each cat.',
 'Bobtailed cats have a long presence in Japanese art and culture. The modern Japanese Bobtail is recognized in shorthaired and longhaired varieties; this entry shows the shorthaired type. The three-color mi-ke pattern is well known, but many colors occur.',
 'Groom regularly and handle the short tail gently. Provide active games, climbing opportunities, and daily social interaction.'),
('singapura','Singapura','SG','Selectively developed','Small','Short',['Sepia'],['Curious','Playful','Affectionate'],11,18,1.8,3.6,5,5,1,
 'A small, bright-eyed cat with a finely ticked sepia coat and an outsized curiosity.',
 'The Singapura is named for Singapore, while its modern pedigree population was established in the United States. Accounts of the foundation cats\' movements and origins have been disputed. The Singapore marker represents the breed\'s named association, not a resolved genetic origin.',
 'Gently brush the short coat and provide safe high perches. These active cats benefit from regular play and attention.'),
('sphynx','Sphynx','CA','Selectively developed','Medium','Hairless',['White','Black','Blue','Pink'],['Affectionate','Sociable','Playful'],7,15,2.7,5.4,4,5,4,
 'Warm, curious, and expressive, with fine down rather than a conventional fur coat.',
 'Hairless cats have appeared in several places. A hairless kitten born in Ontario in 1966 is an early landmark, while later Canadian and American cats contributed to modern breeding lines. The Sphynx is a deliberately developed breed, not an ancient Egyptian cat.',
 'Ask your veterinarian about an individual skin and ear-cleaning routine. Provide warmth, prevent sunburn, and offer daily activity and companionship.'),
('australian-mist','Australian Mist','AU','Selectively developed','Medium','Short',['Brown','Blue','Chocolate','Lilac','Gold','Peach'],['Affectionate','Gentle','Sociable'],15,18,3.0,6.0,3,5,1,
 'A sociable Australian companion with soft spots or marbling beneath a misted-looking coat.',
 'Developed in Australia by Truda Straede, this breed drew on Burmese, Abyssinian, and domestic-cat ancestry. Initially called the Spotted Mist, its name changed as marbled patterns were accepted. Companion temperament was an important breeding aim.',
 'Brush the short coat occasionally, offer daily play, and provide plenty of company. A stimulating indoor environment helps meet activity needs.'),
('aegean','Aegean Cat','GR','Landrace','Medium','Medium',['White','Black and white','Red and white','Calico'],['Curious','Active','Sociable'],12,16,3.0,5.0,4,4,2,
 'A regional island-cat population associated with the villages and harbors of the Aegean.',
 'Aegean cats are a naturally occurring landrace associated with the Cyclades and nearby coastal areas. This entry represents a regional population rather than a universally recognized pedigree breed. Appearance and behavior vary widely; not every cat photographed in Greece is an Aegean pedigree.',
 'Adapt grooming to the individual coat. Provide a safe home, play, clean water, and routine veterinary care. Individual history matters more than a breed label.'),
('cyprus','Cyprus Cat','CY','Landrace','Medium','Medium',['Brown','White','Black','Calico'],['Curious','Active','Independent'],12,16,3.0,6.0,4,3,2,
 'An island population with varied coats and a long connection to life around the eastern Mediterranean.',
 'Cyprus cats are a local domestic-cat population. The pedigreed Aphrodite was developed from selected island cats, but the two labels should not be treated as interchangeable. This entry describes the landrace and makes no pedigree-recognition claim.',
 'Choose grooming and enrichment to suit the individual cat. Local rescue history, health, age, and socialization are more informative than a broad population label.'),
('arabian-mau','Arabian Mau','AE','Native','Medium','Short',['White','Black','Black and white','Brown tabby','Gray and white'],['Active','Curious','Independent'],12,16,3.0,6.0,5,3,1,
 'A long-legged, short-coated cat developed from local Arabian Peninsula populations.',
 'The Arabian Mau grew from regional shorthaired cat populations and has a World Cat Federation standard. The United Arab Emirates serves as a map anchor for a much wider Arabian Peninsula association. Regional origin does not make every local street cat a registered Arabian Mau.',
 'Provide daily play and climbing opportunities, a comfortable indoor environment, and gentle grooming. Heat adaptation is not protection from dangerous temperatures.'),
('devon-rex','Devon Rex','GB','Selectively developed','Medium','Short',['White','Black','Blue','Cream','Tabby'],['Playful','Sociable','Curious'],14,17,2.3,4.1,5,5,2,
 'An elfin-looking companion with oversized ears and a short, softly waving coat.',
 'The Devon Rex developed from a curly-coated cat found in Devon, England, around 1960. Its coat mutation differs from the Cornish Rex\'s. Selective breeding preserved the characteristic waves, large ears, and lively expression.',
 'Handle the fine coat gently rather than brushing vigorously. Provide warmth, social time, and varied play; ask your veterinarian about skin and ear care.')
]
fields=['id','name','countryCode','classification','size','coat','colors','temperament','lifespanMin','lifespanMax','weightMin','weightMax','energy','affection','grooming','summary','history','care']
breeds=[]
licenses_path=DB_DIR/'photo-licenses.json'
licenses=json.loads(licenses_path.read_text()) if licenses_path.exists() else {}
for row in rows:
    b=dict(zip(fields,row))
    b['health']='Discuss individual care and screening with your veterinarian.'
    if b['id'] in ['aegean','cyprus']:
        b['recognition']=[]
        b['sources']=['https://en.wikipedia.org/wiki/Aegean_cat'] if b['id']=='aegean' else ['https://www.worldcatcongress.org/wp/cat_breed_comp_aphlh.php','https://en.wikipedia.org/wiki/Cyprus_cat']
    elif b['id']=='arabian-mau':
        b['recognition']=['WCF']
        b['sources']=['https://wcf.de/pdf-en/breed/ARM_en_2010-01-01.pdf','https://wcf.de/pdf-de/WCF-EMS_DE.pdf']
    else:
        b['recognition']=['TICA']
        b['sources']=['https://tica.org/breed/'+b['id']+'/']
    if b['id']=='singapura': b['sources'].append('https://en.wikipedia.org/wiki/Singapura_cat')
    b['images']=licenses.get(b['id'],[])
    b['dataNote']='Approximate adult ranges; individual cats vary. Trait scores are editorial guides on a 1–5 scale, not measured clinical data.'
    if b['id'] in ['aegean','cyprus','arabian-mau']:
        b['dataNote']+=' Lifespan and weight values are broad domestic-cat illustrations, not validated population-specific statistics.'
    breeds.append(b)
seed={'countries':countries,'breeds':breeds,'metadata':{'title':'FELIS educational starter collection','version':1,'reviewedOn':'2026-11-24','scope':'24 selected breeds and regional populations; not an exhaustive global registry.','classificationNote':'Native, Landrace, and Selectively developed are editorial discovery categories; all pedigreed breeds involve human selection.','originNote':'One map anchor per entry summarizes a historical association or development location. Origins can span countries or be debated.','rangeNote':'Lifespan and adult weight ranges are approximate educational guides, not guarantees; see SOURCES.md for interpretation.'}}
(DB_DIR/'seed.json').write_text(json.dumps(seed,indent=2,ensure_ascii=False)+'\n')
print(len(breeds),'entries;',len(countries),'origins;',sum(bool(b['images']) for b in breeds),'illustrated')
