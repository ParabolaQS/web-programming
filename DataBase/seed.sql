-- FELIS clean seed: schema and public content only; no users or sessions.
PRAGMA foreign_keys=OFF;
BEGIN TRANSACTION;
CREATE TABLE breed_tags (
 breed_id TEXT NOT NULL REFERENCES breeds(id) ON DELETE CASCADE,
 kind TEXT NOT NULL CHECK(kind IN ('color','temperament','recognition','source')), label TEXT NOT NULL,
 PRIMARY KEY(breed_id,kind,label)
);
INSERT INTO "breed_tags" VALUES('maine-coon','color','Brown');
INSERT INTO "breed_tags" VALUES('maine-coon','color','Silver');
INSERT INTO "breed_tags" VALUES('maine-coon','color','Red');
INSERT INTO "breed_tags" VALUES('maine-coon','color','Black');
INSERT INTO "breed_tags" VALUES('maine-coon','color','White');
INSERT INTO "breed_tags" VALUES('maine-coon','temperament','Gentle');
INSERT INTO "breed_tags" VALUES('maine-coon','temperament','Sociable');
INSERT INTO "breed_tags" VALUES('maine-coon','temperament','Playful');
INSERT INTO "breed_tags" VALUES('maine-coon','recognition','TICA');
INSERT INTO "breed_tags" VALUES('maine-coon','source','https://tica.org/breed/maine-coon/');
INSERT INTO "breed_tags" VALUES('persian','color','White');
INSERT INTO "breed_tags" VALUES('persian','color','Cream');
INSERT INTO "breed_tags" VALUES('persian','color','Blue');
INSERT INTO "breed_tags" VALUES('persian','color','Black');
INSERT INTO "breed_tags" VALUES('persian','color','Silver');
INSERT INTO "breed_tags" VALUES('persian','temperament','Calm');
INSERT INTO "breed_tags" VALUES('persian','temperament','Gentle');
INSERT INTO "breed_tags" VALUES('persian','temperament','Affectionate');
INSERT INTO "breed_tags" VALUES('persian','recognition','TICA');
INSERT INTO "breed_tags" VALUES('persian','source','https://tica.org/breed/persian/');
INSERT INTO "breed_tags" VALUES('siamese','color','Seal point');
INSERT INTO "breed_tags" VALUES('siamese','color','Chocolate point');
INSERT INTO "breed_tags" VALUES('siamese','color','Blue point');
INSERT INTO "breed_tags" VALUES('siamese','color','Lilac point');
INSERT INTO "breed_tags" VALUES('siamese','temperament','Vocal');
INSERT INTO "breed_tags" VALUES('siamese','temperament','Sociable');
INSERT INTO "breed_tags" VALUES('siamese','temperament','Playful');
INSERT INTO "breed_tags" VALUES('siamese','recognition','TICA');
INSERT INTO "breed_tags" VALUES('siamese','source','https://tica.org/breed/siamese/');
INSERT INTO "breed_tags" VALUES('british-shorthair','color','Blue');
INSERT INTO "breed_tags" VALUES('british-shorthair','color','Black');
INSERT INTO "breed_tags" VALUES('british-shorthair','color','White');
INSERT INTO "breed_tags" VALUES('british-shorthair','color','Cream');
INSERT INTO "breed_tags" VALUES('british-shorthair','color','Silver');
INSERT INTO "breed_tags" VALUES('british-shorthair','temperament','Calm');
INSERT INTO "breed_tags" VALUES('british-shorthair','temperament','Independent');
INSERT INTO "breed_tags" VALUES('british-shorthair','temperament','Gentle');
INSERT INTO "breed_tags" VALUES('british-shorthair','recognition','TICA');
INSERT INTO "breed_tags" VALUES('british-shorthair','source','https://tica.org/breed/british-shorthair/');
INSERT INTO "breed_tags" VALUES('ragdoll','color','Seal point');
INSERT INTO "breed_tags" VALUES('ragdoll','color','Blue point');
INSERT INTO "breed_tags" VALUES('ragdoll','color','Chocolate point');
INSERT INTO "breed_tags" VALUES('ragdoll','color','Lilac point');
INSERT INTO "breed_tags" VALUES('ragdoll','temperament','Gentle');
INSERT INTO "breed_tags" VALUES('ragdoll','temperament','Affectionate');
INSERT INTO "breed_tags" VALUES('ragdoll','temperament','Sociable');
INSERT INTO "breed_tags" VALUES('ragdoll','recognition','TICA');
INSERT INTO "breed_tags" VALUES('ragdoll','source','https://tica.org/breed/ragdoll/');
INSERT INTO "breed_tags" VALUES('bengal','color','Brown');
INSERT INTO "breed_tags" VALUES('bengal','color','Silver');
INSERT INTO "breed_tags" VALUES('bengal','color','Snow');
INSERT INTO "breed_tags" VALUES('bengal','temperament','Energetic');
INSERT INTO "breed_tags" VALUES('bengal','temperament','Curious');
INSERT INTO "breed_tags" VALUES('bengal','temperament','Playful');
INSERT INTO "breed_tags" VALUES('bengal','recognition','TICA');
INSERT INTO "breed_tags" VALUES('bengal','source','https://tica.org/breed/bengal/');
INSERT INTO "breed_tags" VALUES('turkish-angora','color','White');
INSERT INTO "breed_tags" VALUES('turkish-angora','color','Black');
INSERT INTO "breed_tags" VALUES('turkish-angora','color','Blue');
INSERT INTO "breed_tags" VALUES('turkish-angora','color','Red');
INSERT INTO "breed_tags" VALUES('turkish-angora','temperament','Playful');
INSERT INTO "breed_tags" VALUES('turkish-angora','temperament','Curious');
INSERT INTO "breed_tags" VALUES('turkish-angora','temperament','Sociable');
INSERT INTO "breed_tags" VALUES('turkish-angora','recognition','TICA');
INSERT INTO "breed_tags" VALUES('turkish-angora','source','https://tica.org/breed/turkish-angora/');
INSERT INTO "breed_tags" VALUES('turkish-van','color','White');
INSERT INTO "breed_tags" VALUES('turkish-van','color','Red and white');
INSERT INTO "breed_tags" VALUES('turkish-van','color','Cream and white');
INSERT INTO "breed_tags" VALUES('turkish-van','color','Black and white');
INSERT INTO "breed_tags" VALUES('turkish-van','temperament','Energetic');
INSERT INTO "breed_tags" VALUES('turkish-van','temperament','Curious');
INSERT INTO "breed_tags" VALUES('turkish-van','temperament','Playful');
INSERT INTO "breed_tags" VALUES('turkish-van','recognition','TICA');
INSERT INTO "breed_tags" VALUES('turkish-van','source','https://tica.org/breed/turkish-van/');
INSERT INTO "breed_tags" VALUES('korat','color','Blue');
INSERT INTO "breed_tags" VALUES('korat','temperament','Loyal');
INSERT INTO "breed_tags" VALUES('korat','temperament','Playful');
INSERT INTO "breed_tags" VALUES('korat','temperament','Affectionate');
INSERT INTO "breed_tags" VALUES('korat','recognition','TICA');
INSERT INTO "breed_tags" VALUES('korat','source','https://tica.org/breed/korat/');
INSERT INTO "breed_tags" VALUES('siberian','color','Brown');
INSERT INTO "breed_tags" VALUES('siberian','color','Silver');
INSERT INTO "breed_tags" VALUES('siberian','color','White');
INSERT INTO "breed_tags" VALUES('siberian','color','Black');
INSERT INTO "breed_tags" VALUES('siberian','color','Colorpoint');
INSERT INTO "breed_tags" VALUES('siberian','temperament','Playful');
INSERT INTO "breed_tags" VALUES('siberian','temperament','Affectionate');
INSERT INTO "breed_tags" VALUES('siberian','temperament','Curious');
INSERT INTO "breed_tags" VALUES('siberian','recognition','TICA');
INSERT INTO "breed_tags" VALUES('siberian','source','https://tica.org/breed/siberian/');
INSERT INTO "breed_tags" VALUES('russian-blue','color','Blue');
INSERT INTO "breed_tags" VALUES('russian-blue','temperament','Gentle');
INSERT INTO "breed_tags" VALUES('russian-blue','temperament','Reserved');
INSERT INTO "breed_tags" VALUES('russian-blue','temperament','Loyal');
INSERT INTO "breed_tags" VALUES('russian-blue','recognition','TICA');
INSERT INTO "breed_tags" VALUES('russian-blue','source','https://tica.org/breed/russian-blue/');
INSERT INTO "breed_tags" VALUES('norwegian-forest','color','Brown');
INSERT INTO "breed_tags" VALUES('norwegian-forest','color','White');
INSERT INTO "breed_tags" VALUES('norwegian-forest','color','Black');
INSERT INTO "breed_tags" VALUES('norwegian-forest','color','Red');
INSERT INTO "breed_tags" VALUES('norwegian-forest','color','Silver');
INSERT INTO "breed_tags" VALUES('norwegian-forest','temperament','Gentle');
INSERT INTO "breed_tags" VALUES('norwegian-forest','temperament','Independent');
INSERT INTO "breed_tags" VALUES('norwegian-forest','temperament','Playful');
INSERT INTO "breed_tags" VALUES('norwegian-forest','recognition','TICA');
INSERT INTO "breed_tags" VALUES('norwegian-forest','source','https://tica.org/breed/norwegian-forest/');
INSERT INTO "breed_tags" VALUES('chartreux','color','Blue');
INSERT INTO "breed_tags" VALUES('chartreux','temperament','Gentle');
INSERT INTO "breed_tags" VALUES('chartreux','temperament','Quiet');
INSERT INTO "breed_tags" VALUES('chartreux','temperament','Loyal');
INSERT INTO "breed_tags" VALUES('chartreux','recognition','TICA');
INSERT INTO "breed_tags" VALUES('chartreux','source','https://tica.org/breed/chartreux/');
INSERT INTO "breed_tags" VALUES('birman','color','Seal point');
INSERT INTO "breed_tags" VALUES('birman','color','Blue point');
INSERT INTO "breed_tags" VALUES('birman','color','Chocolate point');
INSERT INTO "breed_tags" VALUES('birman','color','Lilac point');
INSERT INTO "breed_tags" VALUES('birman','temperament','Gentle');
INSERT INTO "breed_tags" VALUES('birman','temperament','Affectionate');
INSERT INTO "breed_tags" VALUES('birman','temperament','Sociable');
INSERT INTO "breed_tags" VALUES('birman','recognition','TICA');
INSERT INTO "breed_tags" VALUES('birman','source','https://tica.org/breed/birman/');
INSERT INTO "breed_tags" VALUES('burmese','color','Sable');
INSERT INTO "breed_tags" VALUES('burmese','color','Blue');
INSERT INTO "breed_tags" VALUES('burmese','color','Chocolate');
INSERT INTO "breed_tags" VALUES('burmese','color','Lilac');
INSERT INTO "breed_tags" VALUES('burmese','temperament','Affectionate');
INSERT INTO "breed_tags" VALUES('burmese','temperament','Sociable');
INSERT INTO "breed_tags" VALUES('burmese','temperament','Playful');
INSERT INTO "breed_tags" VALUES('burmese','recognition','TICA');
INSERT INTO "breed_tags" VALUES('burmese','source','https://tica.org/breed/burmese/');
INSERT INTO "breed_tags" VALUES('egyptian-mau','color','Silver');
INSERT INTO "breed_tags" VALUES('egyptian-mau','color','Bronze');
INSERT INTO "breed_tags" VALUES('egyptian-mau','color','Smoke');
INSERT INTO "breed_tags" VALUES('egyptian-mau','temperament','Loyal');
INSERT INTO "breed_tags" VALUES('egyptian-mau','temperament','Reserved');
INSERT INTO "breed_tags" VALUES('egyptian-mau','temperament','Playful');
INSERT INTO "breed_tags" VALUES('egyptian-mau','recognition','TICA');
INSERT INTO "breed_tags" VALUES('egyptian-mau','source','https://tica.org/breed/egyptian-mau/');
INSERT INTO "breed_tags" VALUES('japanese-bobtail','color','White');
INSERT INTO "breed_tags" VALUES('japanese-bobtail','color','Black and white');
INSERT INTO "breed_tags" VALUES('japanese-bobtail','color','Red and white');
INSERT INTO "breed_tags" VALUES('japanese-bobtail','color','Calico');
INSERT INTO "breed_tags" VALUES('japanese-bobtail','temperament','Playful');
INSERT INTO "breed_tags" VALUES('japanese-bobtail','temperament','Vocal');
INSERT INTO "breed_tags" VALUES('japanese-bobtail','temperament','Sociable');
INSERT INTO "breed_tags" VALUES('japanese-bobtail','recognition','TICA');
INSERT INTO "breed_tags" VALUES('japanese-bobtail','source','https://tica.org/breed/japanese-bobtail/');
INSERT INTO "breed_tags" VALUES('singapura','color','Sepia');
INSERT INTO "breed_tags" VALUES('singapura','temperament','Curious');
INSERT INTO "breed_tags" VALUES('singapura','temperament','Playful');
INSERT INTO "breed_tags" VALUES('singapura','temperament','Affectionate');
INSERT INTO "breed_tags" VALUES('singapura','recognition','TICA');
INSERT INTO "breed_tags" VALUES('singapura','source','https://tica.org/breed/singapura/');
INSERT INTO "breed_tags" VALUES('singapura','source','https://en.wikipedia.org/wiki/Singapura_cat');
INSERT INTO "breed_tags" VALUES('sphynx','color','White');
INSERT INTO "breed_tags" VALUES('sphynx','color','Black');
INSERT INTO "breed_tags" VALUES('sphynx','color','Blue');
INSERT INTO "breed_tags" VALUES('sphynx','color','Pink');
INSERT INTO "breed_tags" VALUES('sphynx','temperament','Affectionate');
INSERT INTO "breed_tags" VALUES('sphynx','temperament','Sociable');
INSERT INTO "breed_tags" VALUES('sphynx','temperament','Playful');
INSERT INTO "breed_tags" VALUES('sphynx','recognition','TICA');
INSERT INTO "breed_tags" VALUES('sphynx','source','https://tica.org/breed/sphynx/');
INSERT INTO "breed_tags" VALUES('australian-mist','color','Brown');
INSERT INTO "breed_tags" VALUES('australian-mist','color','Blue');
INSERT INTO "breed_tags" VALUES('australian-mist','color','Chocolate');
INSERT INTO "breed_tags" VALUES('australian-mist','color','Lilac');
INSERT INTO "breed_tags" VALUES('australian-mist','color','Gold');
INSERT INTO "breed_tags" VALUES('australian-mist','color','Peach');
INSERT INTO "breed_tags" VALUES('australian-mist','temperament','Affectionate');
INSERT INTO "breed_tags" VALUES('australian-mist','temperament','Gentle');
INSERT INTO "breed_tags" VALUES('australian-mist','temperament','Sociable');
INSERT INTO "breed_tags" VALUES('australian-mist','recognition','TICA');
INSERT INTO "breed_tags" VALUES('australian-mist','source','https://tica.org/breed/australian-mist/');
INSERT INTO "breed_tags" VALUES('aegean','color','White');
INSERT INTO "breed_tags" VALUES('aegean','color','Black and white');
INSERT INTO "breed_tags" VALUES('aegean','color','Red and white');
INSERT INTO "breed_tags" VALUES('aegean','color','Calico');
INSERT INTO "breed_tags" VALUES('aegean','temperament','Curious');
INSERT INTO "breed_tags" VALUES('aegean','temperament','Active');
INSERT INTO "breed_tags" VALUES('aegean','temperament','Sociable');
INSERT INTO "breed_tags" VALUES('aegean','source','https://en.wikipedia.org/wiki/Aegean_cat');
INSERT INTO "breed_tags" VALUES('cyprus','color','Brown');
INSERT INTO "breed_tags" VALUES('cyprus','color','White');
INSERT INTO "breed_tags" VALUES('cyprus','color','Black');
INSERT INTO "breed_tags" VALUES('cyprus','color','Calico');
INSERT INTO "breed_tags" VALUES('cyprus','temperament','Curious');
INSERT INTO "breed_tags" VALUES('cyprus','temperament','Active');
INSERT INTO "breed_tags" VALUES('cyprus','temperament','Independent');
INSERT INTO "breed_tags" VALUES('cyprus','source','https://www.worldcatcongress.org/wp/cat_breed_comp_aphlh.php');
INSERT INTO "breed_tags" VALUES('cyprus','source','https://en.wikipedia.org/wiki/Cyprus_cat');
INSERT INTO "breed_tags" VALUES('arabian-mau','color','White');
INSERT INTO "breed_tags" VALUES('arabian-mau','color','Black');
INSERT INTO "breed_tags" VALUES('arabian-mau','color','Black and white');
INSERT INTO "breed_tags" VALUES('arabian-mau','color','Brown tabby');
INSERT INTO "breed_tags" VALUES('arabian-mau','color','Gray and white');
INSERT INTO "breed_tags" VALUES('arabian-mau','temperament','Active');
INSERT INTO "breed_tags" VALUES('arabian-mau','temperament','Curious');
INSERT INTO "breed_tags" VALUES('arabian-mau','temperament','Independent');
INSERT INTO "breed_tags" VALUES('arabian-mau','recognition','WCF');
INSERT INTO "breed_tags" VALUES('arabian-mau','source','https://wcf.de/pdf-en/breed/ARM_en_2010-01-01.pdf');
INSERT INTO "breed_tags" VALUES('arabian-mau','source','https://wcf.de/pdf-de/WCF-EMS_DE.pdf');
INSERT INTO "breed_tags" VALUES('devon-rex','color','White');
INSERT INTO "breed_tags" VALUES('devon-rex','color','Black');
INSERT INTO "breed_tags" VALUES('devon-rex','color','Blue');
INSERT INTO "breed_tags" VALUES('devon-rex','color','Cream');
INSERT INTO "breed_tags" VALUES('devon-rex','color','Tabby');
INSERT INTO "breed_tags" VALUES('devon-rex','temperament','Playful');
INSERT INTO "breed_tags" VALUES('devon-rex','temperament','Sociable');
INSERT INTO "breed_tags" VALUES('devon-rex','temperament','Curious');
INSERT INTO "breed_tags" VALUES('devon-rex','recognition','TICA');
INSERT INTO "breed_tags" VALUES('devon-rex','source','https://tica.org/breed/devon-rex/');
CREATE TABLE breeds (
 id TEXT PRIMARY KEY, name TEXT NOT NULL, country_code TEXT NOT NULL REFERENCES countries(code),
 classification TEXT NOT NULL REFERENCES classifications(name), size TEXT NOT NULL, coat TEXT NOT NULL,
 lifespan_min INTEGER NOT NULL CHECK(lifespan_min>0), lifespan_max INTEGER NOT NULL CHECK(lifespan_max>=lifespan_min),
 weight_min REAL NOT NULL CHECK(weight_min>0), weight_max REAL NOT NULL CHECK(weight_max>=weight_min),
 energy INTEGER NOT NULL CHECK(energy BETWEEN 1 AND 5), affection INTEGER NOT NULL CHECK(affection BETWEEN 1 AND 5),
 grooming INTEGER NOT NULL CHECK(grooming BETWEEN 1 AND 5), summary TEXT NOT NULL, history TEXT NOT NULL,
 care TEXT NOT NULL, health TEXT NOT NULL
);
INSERT INTO "breeds" VALUES('maine-coon','Maine Coon','US','Native','Large','Long',12,15,5.4,10.0,3,5,4,'A big-hearted companion with tufted ears, a flowing tail, and a rugged, weather-ready coat.','Established in New England, the Maine Coon developed from working cats adapted to a demanding climate. Its exact ancestral mixture is uncertain; popular seafaring origin tales are legends rather than established history. Modern breeders preserve its substantial build and easygoing character.','Comb thoroughly several times a week, especially behind the ears and around the legs. Provide sturdy climbing furniture and daily interactive play.','Discuss individual care and screening with your veterinarian.');
INSERT INTO "breeds" VALUES('persian','Persian','IR','Selectively developed','Medium','Long',8,11,3.2,5.5,2,4,5,'A quiet, expressive longhair with a rounded face and an unmistakably luxurious coat.','The Persian name recalls historical Persia, but the modern pedigree breed took shape in European cat fancy. Longhaired cats featured in early British shows, and generations of selection changed the face, body, and coat. A single map pin cannot capture that full history.','Comb the dense coat every day and keep the eye area clean using veterinary advice. Offer gentle play and comfortable indoor spaces.','Discuss individual care and screening with your veterinarian.');
INSERT INTO "breeds" VALUES('siamese','Siamese','TH','Native','Medium','Short',10,20,2.3,5.4,5,5,1,'Blue eyes, contrasting color points, and a famously conversational personality.','The Siamese is associated with Siam, now Thailand, and was exhibited in Britain in the nineteenth century. Modern breeding emphasized a slender body and long lines. The traditional Thai type is separately recognized by some registries.','Keep the short coat tidy with gentle weekly brushing. Offer climbing opportunities, food puzzles, and plenty of daily companionship.','Discuss individual care and screening with your veterinarian.');
INSERT INTO "breeds" VALUES('british-shorthair','British Shorthair','GB','Selectively developed','Large','Short',12,20,3.6,7.3,2,4,2,'Plush-coated and round-faced, this composed companion is often happiest close beside you.','The British Shorthair developed from Britain''s domestic cats and became a recognized show type during the growth of nineteenth-century cat fancy. Later breeding programs helped preserve and refine its sturdy build. Blue is familiar, but the breed has many colors.','Comb weekly and more often during seasonal shedding. Encourage short play sessions and ask your veterinarian to assess body condition.','Discuss individual care and screening with your veterinarian.');
INSERT INTO "breeds" VALUES('ragdoll','Ragdoll','US','Selectively developed','Large','Long',12,17,4.5,9.1,2,5,3,'A blue-eyed, silky-coated companion known for a relaxed and people-oriented nature.','Ann Baker began developing the Ragdoll in California during the 1960s. The breed is known for its substantial body, pointed colors, and several white-marking patterns. Individual cats differ: the name is not a promise that every cat enjoys being picked up.','Comb several times a week, including under the legs. Provide interactive play, stable climbing surfaces, and considerate handling.','Discuss individual care and screening with your veterinarian.');
INSERT INTO "breeds" VALUES('bengal','Bengal','US','Selectively developed','Medium','Short',12,20,2.7,6.8,5,4,1,'An athletic explorer whose patterned coat can show striking rosettes or flowing marbling.','The modern Bengal was developed through breeding programs involving domestic cats and Asian leopard cat ancestry. Established pet lines are bred Bengal to Bengal. Its map marker refers to modern breed development, not the geographic range of its wild ancestor.','Offer daily active play, vertical space, and puzzle feeders. Brush the short coat gently and provide outlets for climbing and exploration.','Discuss individual care and screening with your veterinarian.');
INSERT INTO "breeds" VALUES('turkish-angora','Turkish Angora','TR','Native','Medium','Medium',12,20,2.3,4.5,5,4,2,'A graceful, silky-coated athlete with a lively interest in everything around it.','This breed is connected with Ankara, historically Angora, in Türkiye. Conservation and breeding programs helped preserve it. White cats are especially well known, but modern registries also accept many other colors.','Comb the silky coat regularly and provide tall perches and interactive games. Allow daily social contact and reward-based learning.','Discuss individual care and screening with your veterinarian.');
INSERT INTO "breeds" VALUES('turkish-van','Turkish Van','TR','Native','Large','Medium',13,17,3.6,9.0,5,4,3,'A powerful, semi-longhaired cat often recognized by color concentrated on the head and tail.','The Turkish Van is associated with the Lake Van region. Modern pedigree lines were also developed in Britain from imported cats. The distinctive van pattern is not itself proof that an individual cat belongs to this breed.','Comb regularly, adjusting for seasonal coat changes. Provide strong climbing furniture and plenty of play; supervise any access to water.','Discuss individual care and screening with your veterinarian.');
INSERT INTO "breeds" VALUES('korat','Korat','TH','Native','Medium','Short',15,20,2.7,4.5,4,5,1,'A silver-blue Thai companion with a heart-shaped face and luminous green eyes.','The Korat has a long cultural association with Thailand and traditions of good fortune. Its breed standard preserves a silver-blue coat and characteristic head shape. It is distinct from other blue-coated breeds such as the Russian Blue and Chartreux.','Use gentle weekly grooming and offer daily companionship. Food puzzles and interactive games suit an attentive, curious cat.','Discuss individual care and screening with your veterinarian.');
INSERT INTO "breeds" VALUES('siberian','Siberian','RU','Native','Large','Long',11,18,3.5,8.0,4,4,4,'A strong forest cat with a seasonally changing triple coat and a soft expression.','The Siberian comes from Russian domestic forest-cat populations. Formal records and breed standards developed as organized cat fancy expanded in Russia during the late twentieth century. The breed matures slowly and retains a substantial, rounded build.','Comb the dense coat regularly, increasing grooming during shedding. Provide climbing space and active play. No cat breed is guaranteed to be allergy-free.','Discuss individual care and screening with your veterinarian.');
INSERT INTO "breeds" VALUES('russian-blue','Russian Blue','RU','Native','Medium','Short',10,20,3.0,5.5,3,4,2,'A quiet observer with a dense silver-tipped blue coat and vivid green eyes.','Tradition associates the Russian Blue with northern Russia and the port of Arkhangelsk. The breed was refined through European cat fancy, and postwar breeding helped rebuild its numbers. It is a distinct breed rather than a label for every gray cat.','Brush or comb once or twice weekly. Provide predictable routines, quiet resting places, and games that reward curiosity.','Discuss individual care and screening with your veterinarian.');
INSERT INTO "breeds" VALUES('norwegian-forest','Norwegian Forest Cat','NO','Native','Large','Long',13,16,3.6,8.2,4,4,4,'A sure-footed climber with a full ruff, bushy tail, and coat shaped by northern winters.','The Norwegian Forest Cat descends from cats long associated with Norway. Its protective coat and strong build reflect that background, while modern standards preserve a recognizable pedigree type. Stories connecting it to myth and Viking voyages should be read as cultural associations.','Comb regularly and more during seasonal shedding. Offer sturdy high places and daily play, with quiet companionship on the cat''s terms.','Discuss individual care and screening with your veterinarian.');
INSERT INTO "breeds" VALUES('chartreux','Chartreux','FR','Native','Medium','Short',8,13,3.0,7.0,3,4,2,'A sturdy French cat with a woolly blue coat and copper-to-gold eyes.','Blue cats appear in historical French accounts, and the modern Chartreux was developed and preserved through French breeding programs. Monastery stories are part of its folklore, not a fully documented origin. Its dense coat and muscular body distinguish it from other blue breeds.','Comb the thick coat regularly without overworking it. Add daily play and puzzle toys, and monitor food portions with your veterinarian.','Discuss individual care and screening with your veterinarian.');
INSERT INTO "breeds" VALUES('birman','Birman','FR','Selectively developed','Large','Medium',9,15,3.5,6.0,3,5,3,'Blue-eyed and color-pointed, with the distinctive white feet known as gloves.','Often called the Sacred Cat of Burma, the Birman is surrounded by temple legends. Its documented modern development took place in France, which is used for this map entry. The long coat, blue eyes, and carefully defined white gloves form its familiar appearance.','Comb the silky coat several times a week and check for tangles. Provide companionship and gentle interactive play.','Discuss individual care and screening with your veterinarian.');
INSERT INTO "breeds" VALUES('burmese','Burmese','MM','Selectively developed','Medium','Short',12,18,3.0,6.0,4,5,1,'A compact, muscular companion with a glossy coat and an enthusiastic interest in people.','Modern Burmese breeding is linked to Wong Mau, a cat brought from Burma to the United States in 1930. American and European breeding paths later produced differences in type and accepted colors. The map marks ancestral association rather than every development location.','Gently groom the short coat weekly. Include daily play and social time, with a predictable routine and safe places to rest.','Discuss individual care and screening with your veterinarian.');
INSERT INTO "breeds" VALUES('egyptian-mau','Egyptian Mau','EG','Native','Medium','Short',10,15,2.7,6.0,5,4,1,'A naturally spotted athlete with green eyes and a graceful, alert stance.','The Egyptian Mau carries a historical Egyptian association, while the modern pedigree population was established through breeding in Europe and North America. Claims of an unbroken pedigree from ancient Egyptian cats cannot be assumed from appearance alone.','Brush gently each week and offer running, climbing, and hunting-style games. Use gradual introductions and provide quiet retreats.','Discuss individual care and screening with your veterinarian.');
INSERT INTO "breeds" VALUES('japanese-bobtail','Japanese Bobtail','JP','Native','Medium','Short',9,13,2.5,4.5,5,5,2,'An expressive, energetic companion with a naturally short tail unique to each cat.','Bobtailed cats have a long presence in Japanese art and culture. The modern Japanese Bobtail is recognized in shorthaired and longhaired varieties; this entry shows the shorthaired type. The three-color mi-ke pattern is well known, but many colors occur.','Groom regularly and handle the short tail gently. Provide active games, climbing opportunities, and daily social interaction.','Discuss individual care and screening with your veterinarian.');
INSERT INTO "breeds" VALUES('singapura','Singapura','SG','Selectively developed','Small','Short',11,18,1.8,3.6,5,5,1,'A small, bright-eyed cat with a finely ticked sepia coat and an outsized curiosity.','The Singapura is named for Singapore, while its modern pedigree population was established in the United States. Accounts of the foundation cats'' movements and origins have been disputed. The Singapore marker represents the breed''s named association, not a resolved genetic origin.','Gently brush the short coat and provide safe high perches. These active cats benefit from regular play and attention.','Discuss individual care and screening with your veterinarian.');
INSERT INTO "breeds" VALUES('sphynx','Sphynx','CA','Selectively developed','Medium','Hairless',7,15,2.7,5.4,4,5,4,'Warm, curious, and expressive, with fine down rather than a conventional fur coat.','Hairless cats have appeared in several places. A hairless kitten born in Ontario in 1966 is an early landmark, while later Canadian and American cats contributed to modern breeding lines. The Sphynx is a deliberately developed breed, not an ancient Egyptian cat.','Ask your veterinarian about an individual skin and ear-cleaning routine. Provide warmth, prevent sunburn, and offer daily activity and companionship.','Discuss individual care and screening with your veterinarian.');
INSERT INTO "breeds" VALUES('australian-mist','Australian Mist','AU','Selectively developed','Medium','Short',15,18,3.0,6.0,3,5,1,'A sociable Australian companion with soft spots or marbling beneath a misted-looking coat.','Developed in Australia by Truda Straede, this breed drew on Burmese, Abyssinian, and domestic-cat ancestry. Initially called the Spotted Mist, its name changed as marbled patterns were accepted. Companion temperament was an important breeding aim.','Brush the short coat occasionally, offer daily play, and provide plenty of company. A stimulating indoor environment helps meet activity needs.','Discuss individual care and screening with your veterinarian.');
INSERT INTO "breeds" VALUES('aegean','Aegean Cat','GR','Landrace','Medium','Medium',12,16,3.0,5.0,4,4,2,'A regional island-cat population associated with the villages and harbors of the Aegean.','Aegean cats are a naturally occurring landrace associated with the Cyclades and nearby coastal areas. This entry represents a regional population rather than a universally recognized pedigree breed. Appearance and behavior vary widely; not every cat photographed in Greece is an Aegean pedigree.','Adapt grooming to the individual coat. Provide a safe home, play, clean water, and routine veterinary care. Individual history matters more than a breed label.','Discuss individual care and screening with your veterinarian.');
INSERT INTO "breeds" VALUES('cyprus','Cyprus Cat','CY','Landrace','Medium','Medium',12,16,3.0,6.0,4,3,2,'An island population with varied coats and a long connection to life around the eastern Mediterranean.','Cyprus cats are a local domestic-cat population. The pedigreed Aphrodite was developed from selected island cats, but the two labels should not be treated as interchangeable. This entry describes the landrace and makes no pedigree-recognition claim.','Choose grooming and enrichment to suit the individual cat. Local rescue history, health, age, and socialization are more informative than a broad population label.','Discuss individual care and screening with your veterinarian.');
INSERT INTO "breeds" VALUES('arabian-mau','Arabian Mau','AE','Native','Medium','Short',12,16,3.0,6.0,5,3,1,'A long-legged, short-coated cat developed from local Arabian Peninsula populations.','The Arabian Mau grew from regional shorthaired cat populations and has a World Cat Federation standard. The United Arab Emirates serves as a map anchor for a much wider Arabian Peninsula association. Regional origin does not make every local street cat a registered Arabian Mau.','Provide daily play and climbing opportunities, a comfortable indoor environment, and gentle grooming. Heat adaptation is not protection from dangerous temperatures.','Discuss individual care and screening with your veterinarian.');
INSERT INTO "breeds" VALUES('devon-rex','Devon Rex','GB','Selectively developed','Medium','Short',14,17,2.3,4.1,5,5,2,'An elfin-looking companion with oversized ears and a short, softly waving coat.','The Devon Rex developed from a curly-coated cat found in Devon, England, around 1960. Its coat mutation differs from the Cornish Rex''s. Selective breeding preserved the characteristic waves, large ears, and lively expression.','Handle the fine coat gently rather than brushing vigorously. Provide warmth, social time, and varied play; ask your veterinarian about skin and ear care.','Discuss individual care and screening with your veterinarian.');
CREATE TABLE classifications (name TEXT PRIMARY KEY, description TEXT NOT NULL DEFAULT '');
INSERT INTO "classifications" VALUES('Native','');
INSERT INTO "classifications" VALUES('Landrace','');
INSERT INTO "classifications" VALUES('Selectively developed','');
CREATE TABLE collection_breeds (
 collection_id INTEGER NOT NULL REFERENCES collections(id) ON DELETE CASCADE, breed_id TEXT NOT NULL REFERENCES breeds(id) ON DELETE CASCADE,
 PRIMARY KEY(collection_id,breed_id)
);
CREATE TABLE collections (
 id INTEGER PRIMARY KEY, user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE, name TEXT NOT NULL,
 UNIQUE(user_id,name)
);
CREATE TABLE countries (
 code TEXT PRIMARY KEY CHECK(length(code)=2), name TEXT NOT NULL, region TEXT NOT NULL,
 lat REAL NOT NULL DEFAULT 0, lng REAL NOT NULL DEFAULT 0, description TEXT NOT NULL DEFAULT ''
);
INSERT INTO "countries" VALUES('US','United States','North America',39.0,-98.0,'From the working cats of New England to breeds developed in California, explore a varied American collection.');
INSERT INTO "countries" VALUES('GB','United Kingdom','Europe',54.0,-2.0,'Discover sturdy British Shorthairs and the distinctive Devon Rex, shaped by different chapters of British cat fancy.');
INSERT INTO "countries" VALUES('IR','Iran','Asia',32.0,53.0,'Historical Persia is associated with the longhaired cats behind the Persian name; the modern breed was extensively developed abroad.');
INSERT INTO "countries" VALUES('TR','Türkiye','Asia',39.0,35.0,'Meet the silky Turkish Angora and the powerful Turkish Van, two distinct breeds connected with Anatolia.');
INSERT INTO "countries" VALUES('TH','Thailand','Asia',15.0,101.0,'Formerly Siam, Thailand is the traditional homeland of the Siamese and the silver-blue Korat.');
INSERT INTO "countries" VALUES('RU','Russia','Europe',59.0,70.0,'This collection connects Russia with the forest-adapted Siberian and the plush-coated Russian Blue.');
INSERT INTO "countries" VALUES('NO','Norway','Europe',63.0,10.0,'The Norwegian Forest Cat reflects a long association with northern forests and cold-weather coats.');
INSERT INTO "countries" VALUES('FR','France','Europe',46.0,2.0,'Explore the blue-coated Chartreux and the documented French development of the Birman.');
INSERT INTO "countries" VALUES('MM','Myanmar','Asia',21.0,96.0,'Myanmar, historically Burma, is part of the Burmese cat origin story; modern lines were also developed in the United States and Britain.');
INSERT INTO "countries" VALUES('EG','Egypt','Africa',27.0,30.0,'The spotted Egyptian Mau carries a strong Egyptian association, with modern breed development extending beyond its historical homeland.');
INSERT INTO "countries" VALUES('JP','Japan','Asia',36.0,138.0,'Discover the expressive Japanese Bobtail, recognizable for its short, individual pom-pom tail.');
INSERT INTO "countries" VALUES('SG','Singapore','Asia',1.35,103.82,'The Singapura is linked by name and breed tradition to Singapore; the modern breed was established in the United States and its early origin story is disputed.');
INSERT INTO "countries" VALUES('CA','Canada','North America',57.0,-106.0,'Canada is associated with the early hairless cats that contributed to the modern Sphynx.');
INSERT INTO "countries" VALUES('AU','Australia','Oceania',-25.0,134.0,'The Australian Mist was deliberately developed in Australia as a sociable companion with a softly patterned coat.');
INSERT INTO "countries" VALUES('GR','Greece','Europe',39.0,22.0,'The Aegean entry explores a regional island-cat population associated with the Cyclades rather than a universally recognized pedigree breed.');
INSERT INTO "countries" VALUES('CY','Cyprus','Europe',35.0,33.0,'Cyprus has a long history of human-cat coexistence. Its local cat population should be distinguished from the pedigreed Aphrodite breed.');
INSERT INTO "countries" VALUES('AE','United Arab Emirates','Asia',24.0,54.0,'The UAE is used as a map anchor for the Arabian Mau, whose regional roots extend across the Arabian Peninsula.');
CREATE TABLE favorites (
 user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE, breed_id TEXT NOT NULL REFERENCES breeds(id) ON DELETE CASCADE,
 PRIMARY KEY(user_id,breed_id)
);
CREATE TABLE history (
 user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE, breed_id TEXT NOT NULL REFERENCES breeds(id) ON DELETE CASCADE,
 viewed_at INTEGER NOT NULL, PRIMARY KEY(user_id,breed_id)
);
CREATE TABLE images (
 id INTEGER PRIMARY KEY, breed_id TEXT NOT NULL REFERENCES breeds(id) ON DELETE CASCADE,
 src TEXT NOT NULL, alt TEXT NOT NULL, credit TEXT NOT NULL DEFAULT '', url TEXT NOT NULL DEFAULT '', position INTEGER NOT NULL
);
INSERT INTO "images" VALUES(1,'maine-coon','/assets/cats/maine-coon.jpg','Maine Coon photograph','CupcakePerson13 · CC BY-SA 4.0','https://commons.wikimedia.org/wiki/File:Maine_coon_cat.jpg',0);
INSERT INTO "images" VALUES(2,'maine-coon','/assets/cats/maine-coon-1.jpg','Maine Coon photograph','Nickolas Titkov from Moscow, Russian Federation · CC BY-SA 2.0','https://commons.wikimedia.org/wiki/File:MCO_Murmurcat_Lukas_Hofer_(13997450237).jpg',1);
INSERT INTO "images" VALUES(3,'persian','/assets/cats/persian.jpg','Persian cat photograph','Ramair350 · Public domain','https://commons.wikimedia.org/wiki/File:Tortishell_Persian_Cat.jpg',0);
INSERT INTO "images" VALUES(4,'siamese','/assets/cats/siamese.jpg','Siamese cat photograph','Meekahoo · CC BY-SA 3.0','https://commons.wikimedia.org/wiki/File:Siamese_cat_Vaillante.JPG',0);
INSERT INTO "images" VALUES(5,'british-shorthair','/assets/cats/british-shorthair.jpg','British Shorthair photograph','Alexas_Fotos · CC0','https://commons.wikimedia.org/wiki/File:British_shorthair_cat-3113513.jpg',0);
INSERT INTO "images" VALUES(6,'british-shorthair','/assets/cats/british-shorthair-1.jpg','British Shorthair photograph','Nicole-Koehler · Public domain','https://commons.wikimedia.org/wiki/File:British-shorthair.png',1);
INSERT INTO "images" VALUES(7,'ragdoll','/assets/cats/ragdoll.jpg','Ragdoll photograph','Simone Johnsson · CC BY-SA 2.0','https://commons.wikimedia.org/wiki/File:Ragdoll_from_Gatil_Ragbelas.jpg',0);
INSERT INTO "images" VALUES(8,'bengal','/assets/cats/bengal.jpg','Bengal cat photograph','Cybje · CC BY-SA 3.0','https://commons.wikimedia.org/wiki/File:A_Bengal_cat.jpg',0);
INSERT INTO "images" VALUES(9,'turkish-angora','/assets/cats/turkish-angora.jpg','Turkish Angora photograph','Pablo1964 at Dutch Wikipedia · CC BY-SA 3.0','https://commons.wikimedia.org/wiki/File:Turkse_angora.jpg',0);
INSERT INTO "images" VALUES(10,'turkish-van','/assets/cats/turkish-van.jpg','Turkish Van photograph','Photo (c)2007 Helen Filatova · CC BY-SA 3.0','https://commons.wikimedia.org/wiki/File:Turkish_Van.jpg',0);
INSERT INTO "images" VALUES(11,'korat','/assets/cats/korat.jpg','Korat photograph','Goele · CC BY-SA 3.0','https://commons.wikimedia.org/wiki/File:Korat.jpg',0);
INSERT INTO "images" VALUES(12,'siberian','/assets/cats/siberian.jpg','Siberian cat photograph','Green Yoshi · CC BY-SA 3.0','https://commons.wikimedia.org/wiki/File:Siberian_Forest_Cat_in_Sweden.jpg',0);
INSERT INTO "images" VALUES(13,'russian-blue','/assets/cats/russian-blue.jpg','Russian Blue photograph','Chepry 💬 (Andrzej Barabasz) 📷 🇵🇱 · CC BY-SA 4.0','https://commons.wikimedia.org/wiki/File:Russian_Blue_AB.jpg',0);
INSERT INTO "images" VALUES(14,'norwegian-forest','/assets/cats/norwegian-forest.jpg','Norwegian Forest Cat photograph','Durator · Public domain','https://commons.wikimedia.org/wiki/File:Norsk_Skogkatt.jpg',0);
INSERT INTO "images" VALUES(15,'chartreux','/assets/cats/chartreux.jpg','Chartreux photograph','Jean-Pol GRANDMONT · CC BY 2.5','https://commons.wikimedia.org/wiki/File:Chartreux_JPG01.jpg',0);
INSERT INTO "images" VALUES(16,'birman','/assets/cats/birman.jpg','Seal-point Birman cat Strofe','Kristin Kokkersvold · Copyrighted free use','https://commons.wikimedia.org/wiki/File:Birmanstrofe.jpg',0);
INSERT INTO "images" VALUES(17,'burmese','/assets/cats/burmese.jpg','Burmese cat photograph','Heikkisiltala · CC BY 3.0','https://commons.wikimedia.org/wiki/File:British_burmese_-_Andel_Alois_at_Cat_show.JPG',0);
INSERT INTO "images" VALUES(18,'egyptian-mau','/assets/cats/egyptian-mau.jpg','Egyptian Mau photograph','Achet Aton · CC BY-SA 4.0','https://commons.wikimedia.org/wiki/File:RoyalNefertt_Serket_of_AchetAton.jpg',0);
INSERT INTO "images" VALUES(19,'japanese-bobtail','/assets/cats/japanese-bobtail.jpg','Japanese Bobtail photograph','ようてい · CC BY-SA 3.0','https://commons.wikimedia.org/wiki/File:JapaneseBobtailBlueEyedMi-ke.JPG',0);
INSERT INTO "images" VALUES(20,'singapura','/assets/cats/singapura.jpg','Singapura cat photograph','Straits Singapuras · CC BY-SA 4.0','https://commons.wikimedia.org/wiki/File:Singapura_Cats.jpg',0);
INSERT INTO "images" VALUES(21,'sphynx','/assets/cats/sphynx.jpg','Sphynx cat photograph','Dmitry Makeev · CC BY-SA 4.0','https://commons.wikimedia.org/wiki/File:Sphynx_-_cat._img_031.jpg',0);
INSERT INTO "images" VALUES(22,'australian-mist','/assets/cats/australian-mist.jpg','Australian Mist photograph','Regis2007 · CC BY-SA 3.0','https://commons.wikimedia.org/wiki/File:Australian_Mist.jpg',0);
INSERT INTO "images" VALUES(23,'aegean','/assets/cats/aegean.jpg','Aegean cat photograph','Barc0de · CC BY 3.0','https://commons.wikimedia.org/wiki/File:Aegean_cat.jpg',0);
INSERT INTO "images" VALUES(24,'cyprus','/assets/cats/cyprus.jpg','Cyprus cat photograph','Riannacone · CC BY-SA 3.0','https://commons.wikimedia.org/wiki/File:CyprusShorthair.jpg',0);
INSERT INTO "images" VALUES(25,'arabian-mau','/assets/cats/arabian-mau.jpg','Arabian Mau photograph','SolnishkoA · CC BY-SA 3.0','https://commons.wikimedia.org/wiki/File:Arabian_Mau_Kitten_(cropped).jpg',0);
INSERT INTO "images" VALUES(26,'devon-rex','/assets/cats/devon-rex.jpg','Devon Rex photograph','Anna Belial · CC BY 4.0','https://commons.wikimedia.org/wiki/File:Devon_Rex_Cassini.jpeg',0);
CREATE TABLE metadata (key TEXT PRIMARY KEY, value TEXT NOT NULL);
INSERT INTO "metadata" VALUES('seeded','1');
CREATE TABLE quiz_scores (
 id INTEGER PRIMARY KEY, user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 score INTEGER NOT NULL, total INTEGER NOT NULL, created_at INTEGER NOT NULL
);
CREATE TABLE sessions (
 token_hash TEXT PRIMARY KEY, user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE, expires_at INTEGER NOT NULL
);
CREATE TABLE users (
 id INTEGER PRIMARY KEY, name TEXT NOT NULL, email TEXT NOT NULL COLLATE NOCASE UNIQUE,
 password_hash TEXT NOT NULL, role TEXT NOT NULL DEFAULT 'user' CHECK(role IN ('user','admin')), created_at INTEGER NOT NULL
);
CREATE INDEX breeds_country ON breeds(country_code);
CREATE INDEX sessions_expiry ON sessions(expires_at);
CREATE INDEX history_recent ON history(user_id,viewed_at DESC);
COMMIT;
PRAGMA foreign_keys=ON;
