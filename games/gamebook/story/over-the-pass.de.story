# Über den Pass. Das ganze Buch, deutsch, aus der Probe von 33 Abschnitten (G28).
# Format: siehe ../format.md. Jede Notiz (#) über einem Abschnitt sagt auf Englisch, was geschieht und was die
# Leserin oder der Leser dort lernen muss; die englische Fassung wird aus diesen Notizen neu geschrieben.
book: over-the-pass
lang: de
title: Über den Pass
start: 1
pack: 3
name pack: Rucksack
thing rope: Seil
thing lantern: Laterne
thing bread: Brot
thing blanket: Decke
count time 1..15 start 1 clamp shown Zeit: Tag 1, früh | Tag 1, vormittags | Tag 1, mittags | Tag 1, nachmittags | Tag 1, abends | Tag 1, spätabends | Tag 1, nachts | Tag 2, früh | Tag 2, vormittags | Tag 2, mittags | Tag 2, nachmittags | Tag 2, abends | Tag 2, nachts | Tag 3, früh | Wieder zu Hause
count moss 0..3 start 3 clamp shown Moos: trocken | fast trocken | feucht | nass
count pip 0..3 start 1 clamp hidden
flag advice
flag jorin
flag ama
flag kind
flag stick
flag echo
flag crystal
flag seen
flag early
flag cairn
flag view
flag bell
flag root
flag green
flag kids
flag goats
flag channel
flag note
chapter 1: Das Tal
chapter 2: Der Pass
chapter 3: Hochwiese

# ---------------------------------------------------------------------------------------------------------------
# Chapter 1: the valley, from Gran's kitchen to the saddle hut.

== 1 chapter 1
# A spring morning: a messenger brings the news of last week's frost; Gran shows the cuttings in wet moss (two days if the moss stays wet), says why a seed will not do, and explains grafting in one plain picture; Pip will come.
Am Morgen steht ein Bote aus Hochwiese in Omas Küche. „Der Frost hat unsere Apfelbäume erwischt“, sagt er. „Die alten Sorten sind hin.“

Oma holt eine Blechdose vom Regal. Darin liegen dünne Zweige in nassem Moos. „Reiser von unseren alten Bäumen“, sagt sie. „Aus einem Apfelkern wächst nie dieselbe Sorte. Man bindet die Reiser auf junge Bäumchen, und dann wachsen sie dort an. So leben die alten Sorten weiter. Die Reiser halten zwei Tage, wenn das Moos nass bleibt.“

Der Bote muss weiter. Und Omas Knie ist zu schlecht für den Pass. Sie sieht dich an. „Du kennst den Weg zur Hütte. Und Pip kennt dich.“

Unter dem Tisch hebt Pip den Kopf. Er ist Omas alter Hund, und er wedelt schon.
> 2 | Frag Oma nach den Wegen über den Berg, bevor du losgehst.
> 3 | Sag, dass du den Weg kennst, und geh gleich packen.

== 2
# Gran names the three ways to the hut and their risks (the wet bridge with a rotten board, the dark tunnel that is now a walkers' way with a rail, the long friendly road) and the tunnel rule: fresh air comes from the way out.
Oma breitet ihre alte Karte auf dem Tisch aus. „Bis zur Sattelhütte gibt es drei Wege“, sagt sie.

„Die Flussstraße ist lang, aber freundlich. Du triffst Leute, und Ama bringt dich mit ihrer Fähre über den Fluss.

„Der Schluchtweg ist kurz. Aber heute Nacht hat es geregnet. Die Bretter der Brücke sind sicher nass, und eins ist morsch, also alt und weich. Das kann brechen.

„Der alte Stollen ist der kürzeste Weg. Heute ist er ein Weg für Wanderer, mit einem Geländer. Aber drinnen ist es stockdunkel. Ohne Licht gehst du da nicht hinein. Und merk dir: Frische Luft kommt immer vom Ausgang.“

Sie faltet die Karte zusammen. „Abends musst du an der Hütte sein. Tamo, die Wirtin, wartet auf dich.“
> 3 | Geh packen, Pip wartet schon.
> 3 ! flag advice | Frag Oma, welchen Weg sie selbst nehmen würde.

== 3
# The pack: three of four things go, one stays home; this choice opens and closes ways all through the book.
Auf deinem Bett liegen vier Dinge: ein Seil, eine Laterne, ein Laib Brot und eine warme Decke. Die Blechdose mit den Reisern kommt obendrauf.

Du packst ein, packst aus und packst wieder ein. Drei Dinge passen in den Rucksack, das vierte nicht.

? flag advice | Omas Antwort klingt dir noch im Ohr: „Ich? Ich würde die Flussstraße nehmen. Lang ist nicht schlimm.“

Draußen bellt Pip. Er will los. Welches Ding bleibt zu Hause?
> 4 ! take lantern, take bread, take blanket | Das Seil bleibt hier.
> 4 ! take rope, take bread, take blanket | Die Laterne bleibt hier.
> 4 ! take rope, take lantern, take blanket | Das Brot bleibt hier.
> 4 ! take rope, take lantern, take bread | Die Decke bleibt hier.

== 4
# The signpost: river road, gorge, or the tunnel (only with the lantern); each choice names its cost. At the gate Gran says to be early at the hut, because storms come up on the mountain in the afternoon (this is what "early" pays off tomorrow).
? time <= 1 | Oma bringt dich bis zum Gartentor und drückt dich fest. „Halt das Moos nass“, sagt sie. „Und sei früh an der Hütte, dann kommst du morgen früh los. Am Nachmittag gibt es oben oft Gewitter.“
? time >= 2 | Du bist wieder am Wegweiser. Die Sonne steht schon höher als vorhin.

Der alte Wegweiser am Ende des Dorfes hat drei Arme. Einer zeigt zum Fluss, einer zur Schlucht, einer zum Stollen im Berg. Hinter allen dreien liegt der Pass, die tiefste Stelle zwischen den Gipfeln. Ganz oben ragt das Horn in den Himmel, spitz wie ein Bleistift.

? flag advice | Du denkst an Omas Worte: Lang ist nicht schlimm.

Pip setzt sich neben dich und wartet.
> 5 | Nimm die Flussstraße: lang, aber freundlich.
> 12 | Nimm den Schluchtweg: kurz, aber über eine nasse Brücke.
> 19 ? has lantern | Geh zum alten Stollen: der kürzeste Weg, aber stockdunkel.

== 5
# On the river road a lamb is stuck in brambles on the bank, well above the water; the old shepherd Jorin asks for help (his dog must hold the flock, so it cannot go; in 8 it frees the lamb later).
Die Flussstraße führt durch Wiesen. Der Fluss ist braun und schnell vom Regen. Pip schnuppert an jedem Zaunpfahl.

Hinter einer Biegung hörst du ein Lamm schreien. Es steckt am Ufer in einem Brombeerbusch fest und blökt kläglich.

Oben auf dem Weg steht ein alter Schäfer mit einem Stock. Sein Hund hält die anderen Schafe zusammen und kann nicht weg. „Hilfst du mir?“, ruft er. „Ich bin Jorin. Mit meinen alten Knien komm ich da nicht runter.“
> 6 | Hilf Jorin und dem Lamm, auch wenn das Ufer steil ist.
> 8 | Wink ihm zu und geh weiter, dann bist du schneller an der Fähre.

== 6
# Down the slippery bank to the bush, well above the river: the rope makes it quick; without it Jorin holds the reader with his stick, slow, and the moss dries a little.
Das Ufer ist steil und rutschig. Das Lamm zappelt in den Dornen, ein gutes Stück über dem Wasser. Pip legt sich flach ins Gras und winselt leise.

Jorin zeigt mit dem Stock auf eine dicke Wurzel. „Daran kann man sich festhalten“, sagt er. „Und ich halte dich mit meinem Stock. Aber die Dornen sind gemein.“

Du ziehst die Jacke fester. Wie kommst du hinunter?
> 7 ? has rope | Bind das Seil an die Wurzel und lass dich daran hinunter.
> 7 ! time +1, moss -1 | Kletter ohne Seil hinunter, Jorin hält dich am Stock, ganz langsam.

== 7
# Jorin thanks the reader with two lessons: his dog whistle (long, short, long) that every dog knows, and the weather sign: a cloud hat on the Horn means a storm on the ridge.
! flag jorin
Zu zweit zieht ihr das Lamm aus den Dornen. Es blökt empört und rennt zu seiner Mutter. Jorin lacht.

„Danke“, sagt er. „Zu verschenken hab ich nichts. Aber ich bring dir was bei.“ Er steckt zwei Finger in den Mund und pfeift: lang, kurz, lang. Pip spitzt sofort die Ohren. „So rufen wir hier die Hunde. Jeder Hund im Tal kennt das.“

Dann zeigt er hinauf zum Horn. „Und noch was. Trägt das Horn einen Hut aus Wolken, dann bleib vom Grat weg. Dann kommt ein Gewitter.“
> 8 | Geh gleich weiter zur Fähre.
> 8 ! moss =3 | Mach erst das Moos im Fluss nass, damit die Reiser frisch bleiben.

== 8
# Ama's ferry: she takes bread or a song as the fare; pulling the ferry yourself (or giving bread) earns her greeting for her sister Tamo. A reader who walked past the lamb hears that Jorin's dog has pulled it out.
! time +1
? no jorin | Hinter dir hörst du ein Blöken. Jorins Hund hat das Lamm aus dem Busch gezogen.

Am Fluss liegt die Fähre: ein breites Floß an einem dicken Seil. Leider liegt sie am anderen Ufer. An einem Pfahl hängt eine Glocke, und du läutest.

Eine Frau mit grauem Zopf kommt aus einem Häuschen. Sie zieht die Fähre Hand über Hand herüber. „Ich bin Ama“, sagt sie. „Wer über den Fluss will, zahlt. Geld will ich keins. Ich nehme Brot oder ein Lied.“

Sie zwinkert dir zu. Pip springt schon auf das Floß.
> 9 ? has bread ! drop bread, flag ama | Gib ihr dein Brot, auch wenn du es dann nicht mehr hast.
> 9 | Sing ihr ein Lied, so gut du kannst.
> 9 ! flag ama | Biete an, die Fähre selbst zu ziehen, auch wenn das harte Arbeit ist.

== 9
# On the ferry: Ama gives a password for Tamo ("the heron is back") if earned; on the far bank a steep path (hard on old Pip) or a slow flat one (Pip is grateful).
Die Fähre schaukelt, und unter den Brettern gurgelt das Wasser. Ama erzählt von ihrer Schwester Tamo. Die führt oben die Sattelhütte.

? flag ama | „Grüß Tamo von mir“, sagt Ama. „Sag ihr: Der Reiher ist wieder da. Dann weiß sie, dass du von mir kommst.“
? flag jorin | Als du von Jorins Lamm erzählst, lacht Ama. „Der alte Jorin! Wenn der pfeift, schauen im Nachbartal die Kühe auf.“

Am anderen Ufer beginnt der Lärchenwald. Ein steiler Pfad führt gerade hinauf. Daneben windet sich ein flacher Weg in vielen Kehren. Pip ist alt, und der steile Pfad ist hart für ihn.
> 10 | Nimm den steilen Pfad: schnell, aber hart für Pip.
> 10 ! time +1, moss -1, pip +1 | Nimm den flachen Weg mit den vielen Kurven: langsam, aber leicht für Pip.

== 10
# A hare: Pip bolts into the wood; Jorin's whistle brings him back at once, calling costs time, walking on hurts his trust.
Im Lärchenwald ist es still. Nur ein Specht klopft irgendwo. Plötzlich springt ein Hase über den Weg. Pip bellt einmal und ist weg, mitten ins Unterholz.

Du rufst. Nichts. Weit weg knacken Zweige.

Pip ist alt. Aber wenn er einen Hasen sieht, vergisst er das.
> 11 ? flag jorin | Pfeif Jorins Ruf: lang, kurz, lang.
> 11 ! time +1, moss -1 | Ruf nach ihm und warte, auch wenn es dauert.
> 11 ! pip -1 | Geh einfach weiter, er wird dich schon finden.

== 11
# Out of the wood below the hut; Pip is back (pleased if he trusts the reader, sulking if not); the spring can wet the moss and rest Pip, at the cost of time.
Der Wald hört auf. Vor dir liegt eine steile Alm, eine Bergwiese, auf der im Sommer Kühe grasen. Oben, in einer Senke zwischen zwei Gipfeln, steht die Sattelhütte. Aus dem Schornstein steigt Rauch.

? pip >= 1 | Pip ist wieder bei dir. Er hechelt und sieht sehr zufrieden aus.
? pip <= 0 | Pip ist wieder da. Aber er trottet ein paar Schritte hinter dir und sieht dich nicht an.

Neben dem Pfad sprudelt eine Quelle aus dem Fels. Das Wasser ist eiskalt und klar.
> 25 | Geh gleich hinauf zur Hütte.
> 25 ! moss =3, time +1, pip +1 | Mach Rast an der Quelle, damit Pip trinkt und das Moos nass wird.

== 12
# The gorge: the reader holds the open tin into the spray and the moss is wet again; where the gorge is wide, the wet bridge hangs low over a still pool, with a cracked board and Gran's warning ("one does not run on wet wood"); rope, crawling, running (the warned risk, named in the choice) or back.
! moss =3
Der Schluchtweg ist schmal. Neben dir rauscht der Bach über die Steine. Gischt sprüht dir ins Gesicht, ganz feine Wassertropfen. Du hältst die offene Dose kurz in die Gischt, und das Moos wird wieder nass.

Dann kommt die Brücke. Hier ist die Schlucht breit, und die Brücke hängt nur knapp über einem stillen Tümpel. Sie ist nur ein paar Bretter breit, mit einem Seil als Geländer. Die Bretter glänzen vor Nässe. In der Mitte hat eines einen langen Riss.

Du hörst Omas Stimme im Kopf: „Auf nassem Holz rennt man nicht.“

Pip bleibt stehen und sieht dich an.
sign: Auf nassem Holz rennt man nicht
> 14 ? has rope | Bind dich mit dem Seil am Geländer fest und geh hinüber.
> 15 | Kriech auf Händen und Knien hinüber, langsam, aber sicher.
> 13 | Renn hinüber, auch wenn Oma sagt: Auf nassem Holz rennt man nicht.
> 4 ? time <= 1 ! time +1 | Geh zurück zum Wegweiser und nimm einen anderen Weg.

== 13 end bad: Ins Wasser
# Bad ending (gentle): the cracked board breaks, the reader slips under the one rope into the still pool, stands chest-deep, unhurt, and wades out to Pip; the tin floats away; home to Gran's kitchen, Pip warming the reader's feet; new cuttings are cut in winter.
Du rennst los. Beim dritten Schritt knackt es. Das Brett mit dem Riss bricht, und du rutschst unter dem Seil hindurch.

Platsch! Du stehst bis zur Brust im kalten Wasser. Nichts tut weh. Du watest ans Ufer, zu Pip.

Dann siehst du die Blechdose. Sie schwimmt davon, erst langsam, dann schneller, den Bach hinunter.

Am Abend sitzt du still in Omas Küche. Oma wickelt dich in eine Decke. Pip liegt auf deinen Füßen und wärmt sie. „Die Dose ist nicht wichtig“, sagt sie. „Du bist wichtig. Im Winter schneiden wir neue Reiser.“

== 14
# Across safely on the rope, carrying Pip; leaving the rope for the next walker is a kindness that is heard of at the hut.
Du knotest das Seil um deinen Bauch und um das Geländer. Pip nimmst du auf den Arm. Er ist schwer und warm und hält ganz still.

Schritt für Schritt gehst du hinüber. Über das Brett mit dem Riss machst du einen großen Schritt. Das Seil würde dich halten, wenn du rutschst. Du rutschst nicht.

Drüben setzt du Pip ab. Er schüttelt sich, als wäre er selbst gelaufen. Das Seil hängt noch am Geländer.
> 16 | Bind das Seil los und nimm es mit.
> 16 ! drop rope, flag kind | Lass das Seil hängen, damit es dem Nächsten hilft.

== 15
# Crawling across works; Pip will not follow alone: go back and carry him slowly along the rail (time) or lure him with bread (trust); he steps only on the whole boards.
! time +1
Du kniest dich hin. Das Holz ist kalt und glitschig. Hand um Hand kriechst du los. Über das Brett mit dem Riss tastest du dich ganz am Rand entlang. Es knarrt, aber es hält.

Drüben drehst du dich um. Pip steht noch auf der anderen Seite. Er winselt und trippelt hin und her. Allein traut er sich nicht.
> 16 ! time +1 | Geh zurück, nimm Pip auf den Arm und geh ganz langsam am Geländer entlang hinüber.
> 16 ? has bread ! pip +1 | Lock ihn mit Brot über die heilen Bretter, Stück für Stück.

== 16
# The waterfall and a little diving bird; old steps lead up; resting in the sun pleases Pip but dries the moss.
Hinter der Brücke stürzt ein Wasserfall in die Schlucht. In der Gischt hüpft ein kleiner dunkler Vogel von Stein zu Stein. Er taucht sogar unter und kommt trocken wieder heraus. Pip staunt genauso wie du.

Neben dem Wasserfall führen alte Stufen in den Fels. Sie sind steil, aber trocken. Oben scheint die Sonne.
> 17 | Steig gleich die Stufen hinauf.
> 17 ! time +1, moss -1, pip +1 | Ruh dich mit Pip in der Sonne aus, auch wenn das Moos dabei trocknet.

== 17
# A crocus meadow with a view of the hut and an old stone shelter.
Oben liegt eine Wiese voller Krokusse, weiß und lila. Der Lärm der Schlucht ist plötzlich weit weg. Von hier siehst du schon die Sattelhütte.

Am Rand der Wiese steht ein alter Unterstand aus Steinen. Die Tür hängt schief. Drinnen ist es dunkel.
> 25 | Geh weiter zur Hütte.
> 18 | Schau in den dunklen Unterstand.

== 18
# The weather twig: up means fair weather, down means rain; the reader learns to read it (it pays off tomorrow morning).
! flag stick
Im Unterstand riecht es nach Heu und kaltem Rauch. An der Wand hängt ein Brett mit einem dünnen Tannenzweig. Daneben hat jemand mit Kreide geschrieben: Zweig hoch, Wetter schön. Zweig runter, Regen kommt.

So einen Wetterzweig hat Oma auch. Er spürt, wie feucht die Luft ist. Heute zeigt er nach oben.

Auf einem Bord liegt ein altes Heft. Darin stehen die Namen von Wanderern, manche sind älter als Oma.
> 25 | Lass alles, wie es ist, und geh zur Hütte.
> 25 | Schreib deinen Namen und Pips Namen ins Heft, dann geh zur Hütte.

== 19
# The tunnel mouth (lantern only): a walkers' way with a sign and a rail, cold air, old rails; shouting first gives an echo; going back is allowed once.
Der Stollen ist ein schwarzes Loch im Berg. Alte Schienen führen hinein. Am Eingang hängt ein Schild: Wanderweg zur Sattelhütte. Daneben läuft ein rostiges Geländer hinein. Aus dem Dunkel kommt ein kalter Hauch, der nach Stein und nassem Eisen riecht.

Pip drückt sich an dein Bein. Er mag es hier nicht.

Über dem Eingang ist eine Jahreszahl in den Fels gehauen. Damals war sogar Oma noch nicht geboren.
> 20 | Mach die Laterne an und geh hinein.
> 20 ! flag echo | Ruf erst laut in den Stollen hinein.
> 4 ? time <= 1 ! time +1 | Geh lieber zurück zum Wegweiser und nimm einen anderen Weg.

== 20
# The fork in the tunnel: a narrow passage with a fresh draught (Gran's rule: fresh air comes from the way out) or the rails to the old part, where something glitters.
? flag echo | „Hallo!“, rufst du. „Hallo … allo … llo …“, antwortet der Berg. Pip bellt, und der Berg bellt zurück. Du lachst, und der Berg lacht mit.

Im Licht der Laterne glänzen die Wände nass. Irgendwo tropft es, immer im gleichen Takt. Pip läuft so dicht neben dir, dass er dich bei jedem Schritt streift.

Nach einer Weile teilt sich der Gang. Der eine ist eng und niedrig. Von dort weht ein leiser, frischer Luftzug, der die Flamme zittern lässt. Im anderen führen die Schienen weiter in den alten Teil. Ganz hinten glitzert etwas.
> 21 | Geh dem frischen Luftzug nach, durch den engen Gang.
> 23 | Folg den Schienen zu dem alten Teil, wo es glitzert.

== 21
# A short shaft with an iron ladder of ten rungs to the sky; Pip cannot climb: carry him up in the blanket on your back, or follow his nose along a side passage (time).
Der enge Gang steigt an, und der Luftzug wird stärker. Dann stehst du am Fuß eines kurzen Schachts. Eine eiserne Leiter führt nach oben. Sie hat nur zehn Sprossen, und oben siehst du schon den Himmel.

Pip setzt sich hin und sieht die Leiter an. Dann sieht er dich an. Ein Hund kann keine Leiter hinauf.

Neben der Leiter geht ein schmaler Gang weiter. Pip schnuppert daran und wedelt.
> 22 ? has blanket | Knote Pip in die Decke und trag ihn auf dem Rücken hinauf.
> 22 ! time +1 | Folg Pip in den schmalen Gang, auch wenn es ein Umweg ist.

== 22
# Out into the light high above the hut; a flat rock offers a view of tomorrow's two ways.
Du kommst hinaus ins Licht und musst blinzeln. Du stehst hoch oben am Hang, viel höher, als du gedacht hast. Unter dir, ganz nah, liegt die Sattelhütte.

Pip wälzt sich im Gras und niest. Er ist sehr froh, dass der Berg vorbei ist.

Neben dem Ausgang liegt ein großer, flacher Felsen in der Sonne.
> 25 | Geh hinunter zur Hütte.
> 24 | Kletter auf den Felsen und schau dich um.

== 23
# The crystal wall at the end of the rails: an old grate closes the old part, black water behind it; a fallen crystal to keep; a dead end, back to the draught.
! flag crystal, time +1
Die Schienen enden an einem alten Gitter. Es versperrt den Weg. Dahinter glänzt schwarzes Wasser, still wie ein Spiegel. Als du die Laterne hebst, funkelt die Wand. Überall sitzen kleine, klare Kristalle im Stein, wie Eis, das nicht schmilzt.

Vor dem Gitter liegt einer, so groß wie dein Daumen. Er ist von der Wand gefallen. Du steckst ihn in die Tasche.

Weiter geht es hier nicht.
> 21 | Geh zurück und nimm den Gang mit dem Luftzug.
> 21 ! pip +1 | Setz dich kurz mit Pip hin und schau die Kristalle an, dann geh zurück.

== 24
# From the rock: the ridge (short, no shelter, under the Horn) and the Stone Valley (long, sheltered); a tiny cloud over the Horn.
! flag seen
Vom Felsen aus siehst du den ganzen Pass. Morgen führen zwei Wege hinüber. Der Grat ist ein schmaler Rücken direkt unter dem Horn. Er ist kurz, aber dort oben gibt es keinen Schutz. Der andere Weg führt durch das Steintal. Er ist länger und windet sich zwischen großen Blöcken, aber dort ist man geschützt.

Der Himmel ist blau. Nur über dem Horn hängt ein winziges Wölkchen.

Pip legt dir den Kopf aufs Knie.
> 25 | Geh hinunter zur Hütte.
> 25 ? has bread ! pip +1 | Teil dein Brot mit Pip, dann geh hinunter.

== 25
# The saddle hut and Tamo: arriving by midday counts as early (tomorrow's weather), and the early reader spends the afternoon helping Tamo with firewood until evening; Ama's greeting, the crystal, the echo from the tunnel, dry moss and a sulking Pip show here.
must: time <= 7
? time <= 3 ! flag early
Die Sattelhütte ist aus dunklem Holz und hat rote Fensterläden. Vor der Tür steht ein steinerner Trog voll Wasser. Eine kleine Frau kommt heraus. „Du bist das Kind mit den Reisern“, sagt sie. „Ich bin Tamo.“

? time <= 3 | Du warst schnell. Bis zum Abend hilfst du Tamo beim Holz.
? time >= 4 | Die Sonne ist schon hinter dem Grat. In der Stube brennt Licht.
? flag ama | Du sagst: „Der Reiher ist wieder da.“ Tamo strahlt. „Dann kommst du von Ama. Dann gibt es die doppelte Portion.“
? flag crystal | Du zeigst ihr den Kristall. „Bergkristall“, sagt Tamo. „Den hebst du gut auf.“
? flag echo | Tamo lacht: „Hast du im Stollen gerufen? Der Berg hat gesungen.“
? moss <= 1 | Tamo hebt den Deckel der Dose. „Das Moos ist zu trocken“, sagt sie und zeigt auf den Trog.
? pip <= 0 | Pip legt sich an die Tür, weit weg von dir. Er ist noch beleidigt.
> 26 ? moss <= 2 | Mach das Moos am Trog nass, bevor du isst.
> 27 | Iss Tamos Suppe und geh schlafen.
> 27 ? has bread ! pip +1 | Teil dein Brot mit Pip, dann iss und geh schlafen.

== 26
# Soaking the moss at the trough; Tamo names tomorrow's two ways and says: look at the Horn first thing.
! moss =3
Das Wasser im Trog ist so kalt, dass deine Finger kribbeln. Du drückst das Moos unter Wasser, bis keine Blasen mehr aufsteigen. Die Reiser darin sehen frisch aus, grün unter der Rinde.

Tamo sieht dir zu. „Morgen gibt es zwei Wege über den Pass“, sagt sie. „Den Grat und das Steintal. Der Grat ist schnell. Aber schau morgen früh zuerst aufs Horn.“
> 27 | Iss Tamos Suppe und geh schlafen.
> 27 ? has bread ! pip +1 | Teil dein Brot mit Pip, dann iss und geh schlafen.

# ---------------------------------------------------------------------------------------------------------------
# Chapter 2: the pass, from the hut over the top and down to the edge of Hochwiese.

== 27 chapter 2
# Morning at the hut: early readers see a clear Horn; late readers are tired from the long way, sleep long and see the cloud hat; the twig, the kind deed (a shepherd found the rope in the night) and the view from the rock show; Tamo says Cleo waits at the top (she sent word); a trusting Pip offers his own way.
! unflag advice, unflag echo, unflag crystal, unflag ama
? flag early ! time =8
? no early ! time =9
? flag early | Tamo weckt dich früh. Das Horn steht klar vor dem grauen Himmel.
? no early | Vom langen Weg bist du so müde, dass du lange schläfst. Das Horn trägt eine graue Wolke auf der Spitze, wie einen Hut.
? flag kind | Tamo erzählt: „In der Nacht kam noch ein Hirte. An der Schluchtbrücke hing ein Seil für ihn.“
? flag stick and flag early | Du denkst an den Wetterzweig. Bei so trockener Luft zeigt er nach oben.
? flag stick and no early | Du denkst an den Wetterzweig. Bei so feuchter Luft zeigt er nach unten.
? flag seen | Vom Felsen aus hast du beide Wege schon gesehen.

Tamo packt dir Käse ein. „Oben am Pass wartet Cleo auf dich. Ich hab ihr Bescheid gegeben“, sagt sie. „Und auf dem Grat schützt dich nichts vor dem Wetter.“
? pip >= 2 | Pip läuft zu dir und wieder zur Tür, als wollte er dir etwas zeigen.
> 28 | Nimm den Grat: kurz, aber ohne Schutz.
> 31 | Nimm das Steintal: lang, aber geschützt.
> 34 ? pip >= 2 | Lass Pip den Weg wählen, er war früher oft mit Oma hier oben.

== 28
# On the ridge the reader first looks at the Horn (the sign stands in that plain line): early readers have sun; late readers see the cloud hat grow and hear thunder (Jorin's warning): go on (the warned risk), go down off the ridge to a small stone shelter hut a little below it and wait (the safe choice a child may copy: leave the ridge in lightning), or go down to the Stone Valley.
! unflag kind, unflag stick, unflag seen
Der Grat ist ein schmaler Rücken aus Fels und Gras. Zu beiden Seiten geht es steil hinunter, aber der Weg ist breit genug. Der Wind zerrt an deiner Jacke. Pip hält die Nase in den Wind.

Zuerst schaust du hinauf zum Horn. Trägt es einen Wolkenhut?

? no early | Ja. Der Wolkenhut wird dicker und dunkler. Von weit her grollt es. Die Luft riecht nach Regen.
? no early and flag jorin | Jorins Worte fallen dir ein: Trägt das Horn einen Hut, bleib vom Grat weg.
? no early | Ein Stück unter dem Grat steht eine kleine Schutzhütte aus Stein.
? flag early | Nein. Die Sonne kommt über die Berge. Tief unten siehst du den Fluss und die Fähre.

Ein Pfad führt vom Grat hinunter ins Steintal.
sign: Wolkenhut
> 118 ? flag early | Geh weiter über den Grat, solange die Sonne scheint.
> 30 ? no early | Lauf schnell weiter über den Grat, vor dem Gewitter her.
> 47 ? no early | Lauf mit Pip hinunter zur Schutzhütte und warte das Gewitter ab, auch wenn es dauert.
> 31 | Steig hinunter ins Steintal, wo es geschützt, aber langsamer ist.

== 29
# The sunny ridge ends at a rock step as high as the reader; the rope or Pip's trust gives the quick way down, the scree detour costs time.
Die Sonne wärmt dir den Rücken. Der Fels ist trocken und rau, und der Wind riecht nach Gras.

Dann endet der Weg an einer Felsstufe. Sie ist so hoch wie du. Für deine Füße gibt es Tritte im Fels. Für Pips Pfoten nicht.

? pip >= 2 | Pip setzt sich an die Kante und sieht dich an. Er wedelt. Er wartet, was du sagst.
? pip <= 1 | Pip weicht vor der Kante zurück. Er traut der Stufe nicht, und dir auch nicht ganz.

Etwas weiter unten führt ein Umweg über ein Geröllfeld voller loser Steine.
> 35 ? has rope | Bind Pip das Seil um die Brust und lass ihn langsam hinunter.
> 35 ? pip >= 2 | Kletter zuerst hinunter und fang Pip auf, wenn er springt.
> 36 ! time +1 | Nimm den Umweg über das Geröll: sicher, aber langsam.

== 30 end mixed: Vom Gewitter umgedreht
# Mixed ending: the storm catches the reader on the ridge; shelter behind a rock, back to the hut soaked; a shepherd carries the tin over, late; a few weeks later two cuttings have taken; Gran pins the news to the cupboard.
Du gehst weiter. Bald ist das Horn ganz in der Wolke verschwunden. Die ersten Tropfen sind dick und kalt. Dann donnert es so laut, dass Pip sich an deine Beine drückt.

Du kauerst dich hinter einen Felsen, bis der Regen nachlässt. Pip zittert am ganzen Körper, und du hältst ihn fest. Als es aufklart, ist der Tag fast vorbei.

Nass bis auf die Haut gehst du zurück zur Hütte. Tamo kocht Tee und schickt einen Hirten mit der Dose los. Er kennt jeden Stein. Aber als er ankommt, sind die Reiser nicht mehr ganz frisch.

Ein paar Wochen später hörst du aus Hochwiese: Zwei Reiser sind angewachsen. Oma hängt die Nachricht an den Küchenschrank. „Zwei“, sagt sie. „Und nächstes Jahr schauen wir zuerst aufs Horn.“

== 31
# The Stone Valley: house-sized blocks, cairns, fog creeping in, and Tamo's rule for fog (never leave the cairns, or you walk in a circle).
! unflag kind, unflag stick, unflag seen
Im Steintal liegen Felsblöcke, so groß wie Häuser. Zwischen ihnen windet sich der Pfad. Jemand hat Steinmännchen gebaut, kleine Türmchen aus flachen Steinen. Sie zeigen den Weg.

Hier ist es still, kein Wind. Aber von oben schiebt sich langsam Nebel ins Tal. Bald siehst du nur noch das nächste Steinmännchen.

Tamo hat dir beim Frühstück noch gesagt: „Im Nebel geh von Steinmännchen zu Steinmännchen. Wer sie verlässt, läuft im Kreis.“
> 32 | Geh von Steinmännchen zu Steinmännchen, immer nur bis zum nächsten.
> 54 ? time <= 10 ! time +1 | Setz dich unter einen großen Block und warte, ob sich der Nebel hebt.
> 54 ? time >= 11 | Setz dich unter einen großen Block und warte, ob sich der Nebel hebt.
> 99 ? flag jorin | Pfeif Jorins Ruf und lass Pip vor dir hergehen, er hat die bessere Nase.

== 32
# A fallen cairn in thick fog: follow the stream up, rebuild the cairn for the next walker (time), or cut straight across the blocks (leaving the cairns: the warned risk).
Der Nebel wird dichter, nicht dünner. Du siehst deine Füße kaum. Dann stehst du vor einem Haufen Steine. Das Steinmännchen hier ist umgefallen.

Irgendwo vor dir gluckert ein Bach. Der Pfad ist unter den losen Steinen kaum zu erkennen. Gerade bergauf, quer über die Blöcke, wäre es kürzer.
> 59 | Folg dem Glucksen des Bachs bergauf, denn Wasser kommt immer von oben.
> 33 ? time <= 10 ! time +1, flag cairn | Bau das Steinmännchen wieder auf, damit der Nächste den Weg findet.
> 33 ? time >= 11 ! flag cairn | Bau das Steinmännchen wieder auf, damit der Nächste den Weg findet.
> 38 | Kletter quer über die Blöcke bergauf: kürzer, aber ohne Steinmännchen.

== 33
# Out of the fog at a clear tarn below the pass; a rebuilt cairn stands behind; soak the moss (time) or let Pip splash (trust, time).
? flag cairn | Hinter dir steht das Steinmännchen wieder. Wer nach dir kommt, findet den Weg.
Langsam wird der Nebel dünner. Die Steine bekommen Farben, dann siehst du Gras, dann Himmel. Vor dir liegt ein kleiner runder See, so klar, dass du jeden Kiesel siehst.

Dahinter steigt eine Wiese sanft zum Pass hinauf. Pip läuft ans Ufer und trinkt.
> 40 | Steig gleich hinauf zum Pass.
> 40 ? time <= 10 ! moss =3, time +1 | Leg das Moos ins Seewasser, bis es ganz nass ist, auch wenn es Zeit kostet.
> 40 ? time >= 11 ! moss =3 | Leg das Moos ins Seewasser, bis es ganz nass ist, auch wenn es Zeit kostet.
> 106 ? time <= 10 ! pip +1, time +1 | Lass Pip im flachen Wasser planschen und sieh ihm eine Weile zu.
> 106 ? time >= 11 ! pip +1 | Lass Pip im flachen Wasser planschen und sieh ihm eine Weile zu.

== 34
# Trusting Pip opens a third way: the old sheep path Gran walked every summer; the sun dries the moss a little; at a fork, marmots above or sheep below.
! unflag kind, unflag stick, unflag seen
! moss -1
Pip trabt los. Er nimmt weder den Grat noch das Steintal. Er biegt in einen schmalen Pfad ein, den du noch nie bemerkt hast. Er führt quer über die steilen Wiesen.

Das ist ein Schafsteig, getreten von vielen Schafen in vielen Sommern. Früher war Oma jeden Sommer hier oben, mit den Schafen und mit Pip. Er kennt den Weg noch.

Die Sonne scheint warm auf die Wiesen und auf deinen Rucksack, und das Moos trocknet ein wenig. Dann teilt sich der Pfad. Oben pfeifen Murmeltiere. Unten grasen Schafe.
> 41 | Nimm den oberen Pfad: kürzer, aber Pip wird bei Murmeltieren zappelig.
> 61 | Nimm den unteren Pfad zu den Schafen: länger, aber Pip kennt sich mit Schafen aus.

== 35
# Under the Horn in sun and dry wind the tin grows warm: wrap it in the blanket or let the moss dry a step; the lookout rock costs time.
Der Grat wird breiter. Jetzt gehst du direkt unter dem Horn. Seine Wand ist so steil, dass nur schwarze Dohlen darauf sitzen.

Die Sonne brennt, und der Wind ist trocken. Du spürst, wie die Dose im Rucksack warm wird. Warmes Moos trocknet schnell.

Neben dem Weg ragt ein Felsen auf, wie ein Turm. Von dort sieht man bestimmt weit.
> 63 ? has blanket | Wickel die Dose in die Decke, damit die Sonne nicht an das Moos kommt.
> 63 ! moss -1 | Geh einfach weiter, auch wenn das Moos ein wenig trocknet.
> 37 ! time +1 | Kletter auf den Felsen und schau dich um, auch wenn es Zeit kostet.

== 36
# The scree detour in the sun: slow but safe; Pip hops from stone to stone as if it were a game; back on the ridge under the Horn.
Lose Steine liegen hier, groß und klein, wie ausgekippte Murmeln für Riesen. Bei jedem Schritt klappert und rutscht es ein bisschen. Die Sonne macht die Steine warm.

Pip hüpft von Stein zu Stein, als wäre es ein Spiel. Einmal rutscht er, fängt sich aber gleich wieder und schüttelt sich. Er sieht dich an, als wollte er sagen: Hast du das gesehen?

Am Ende des Geröllfelds kommst du wieder auf den Grat.
> 35 | Geh weiter, dem Horn entgegen.
> 35 ! pip +1 | Lob Pip für jeden Sprung, bis er vor Stolz ganz hoch hüpft.

== 37
# The lookout rock: Hochwiese far below with its grey dead orchard, and the three ways down from the pass; this shows again at the pass.
! flag view
Von oben siehst du weit. Hinter dem Pass fällt das Land in grünen Stufen ab. Ganz unten liegt Hochwiese. Mitten im Dorf ist ein grauer Fleck: der tote Obstgarten.

Vom Pass führen drei Wege hinunter. Einer zieht in vielen Kehren über die Almen. Ein weißes Schneefeld reicht weit hinab. Und ein Bach springt steil über Felsen ins Dorf.

Die Sonne brennt auf den Felsen und auf deinen Rucksack.
> 40 ? has blanket | Wickel die Dose in die Decke und steig hinunter zum Pass.
> 40 ! moss -1 | Steig gleich hinunter zum Pass, auch wenn das Moos dabei trocknet.

== 38
# Off the cairns the reader walks in a circle (the warned risk); Jorin's whistle or Pip's nose leads back, waiting costs two hours, walking on blind ends the journey.
Du kletterst über Blöcke, rauf und runter und wieder rauf. Bald weißt du nicht mehr, wo oben ist. Den Bach hörst du nicht mehr. Kein Steinmännchen weit und breit.

Dann siehst du einen Block, der aussieht wie ein schlafender Bär. An dem bist du schon einmal vorbeigekommen. Du läufst im Kreis.

? pip >= 2 | Pip drückt sich an dein Bein und schnuppert in die Luft. Er wirkt ganz ruhig.
? pip <= 1 | Pip winselt leise und schaut in den Nebel.
sign: Du läufst im Kreis
> 33 ? flag jorin | Pfeif Jorins Ruf, dann bleibt Pip bei dir und sucht den Weg.
> 33 ? pip >= 2 | Halte dich an Pips Halsband und lass dich von seiner Nase führen.
> 52 ? time <= 9 ! time +2 | Setz dich hin und warte, bis der Nebel sich hebt, auch wenn das lange dauert.
> 52 ? time >= 10 ! time =11 | Setz dich hin und warte, bis der Nebel sich hebt, auch wenn das lange dauert.
> 39 | Geh weiter bergauf, irgendwohin, irgendwann musst du ja ankommen.

== 39 end bad: Im Nebel im Kreis
# Bad ending (gentle): walking blind in the fog brings the reader back to the hut by evening; the fog stays all next day, too late for the cuttings; home.
Du gehst weiter. Und weiter. Der Nebel wird grau, dann dunkelgrau. Es wird Abend.

Plötzlich riechst du Rauch. Vor dir leuchtet ein Fenster. Es ist die Sattelhütte. Du bist im Kreis gelaufen, den ganzen Weg zurück.

Tamo macht große Augen. Dann kocht sie Tee und stellt Pip eine Schüssel hin. Am Morgen liegt der Nebel noch im Steintal, dick wie Milchsuppe. Am Mittag auch. Für die Reiser ist es zu spät.

Tamo bringt dich und Pip hinunter ins Tal. Oma steht am Gartentor. Sie hört sich alles an und nickt. „Nebel ist schlau“, sagt sie. „Mich hat er auch schon mal im Kreis geschickt.“

== 40
# The top of the pass, where all ways meet; the wind up here dries the moss a step, and the text says so; Cleo, a goat girl from Hochwiese, waits for the child with the cuttings and warns that goats eat anything green; the pass stone costs a little time. The time is raised to midday if it is earlier, never lowered.
! unflag jorin, unflag early, unflag cairn
! moss -1
? time <= 9 ! time =10
Du stehst oben am Pass. Hier oben pfeift immer ein Wind. Er trocknet auch das Moos in deiner Dose ein bisschen. Auf der anderen Seite fällt das Land in grünen Stufen ab. Tief unten liegen Dächer und Gärten: Hochwiese.

Auf einem Stein sitzt ein Mädchen mit einem Stock. Um sie herum grasen Ziegen. „Endlich!“, ruft sie. „Bist du das Kind mit den Reisern? Ich bin Cleo. Ich bring dich runter.“

Eine kleine schwarze Ziege schnuppert an deinem Rucksack. Cleo schiebt sie weg. „Pass gut auf deine Dose auf“, sagt sie. „Ziegen fressen alles, was grün ist.“

Pip und die schwarze Ziege beschnuppern sich. Dann niest Pip.
> 105 | Frag Cleo, welcher Weg hinunterführt.
> 62 ? time <= 10 ! time +1 | Schau dir zuerst den großen Stein mitten am Pass an, das kostet etwas Zeit.
> 62 ? time >= 11 | Schau dir zuerst den großen Stein mitten am Pass an, das kostet etwas Zeit.

== 105
# Cleo names the three ways down in her own quick words (easy but sunny shepherds' path, quick wet snowfield, short steep brook); the view from the lookout rock (or from the pass stone) shows here.
Cleo zeigt mit ihrem Stock hinunter. „Drei Wege gibt es“, sagt sie.

„Der Hirtenweg ist bequem, aber da brennt die Sonne. Auf dem Schneefeld rutschst du runter, schnell, aber nass. Und der Bachweg ist kurz und steil, die Steine sind glatt.“
? flag view | Vom Felsen aus hast du alle drei Wege gesehen. Der Bachweg führt wirklich am schnellsten ins Dorf.

Die Ziegen sind schon unterwegs, den Hirtenweg hinunter. Sie kennen ihn auswendig.
> 43 | Geh mit Cleo den bequemen Hirtenweg, auch wenn die Sonne das Moos trocknet.
> 44 | Rutsch über das Schneefeld: schnell, aber du wirst nass.
> 45 | Nimm den kurzen, steilen Bachweg, wo die Steine glatt sind.

== 41
# A marmot whistles and Pip wants to chase it down the slope: Jorin's whistle, bread or a calm word hold him; letting him run costs time.
Plötzlich pfeift es, laut und schrill. Auf einem Stein sitzt ein Murmeltier, dick und braun, wie ein Kissen mit Zähnen. Es warnt die anderen.

Pip erstarrt. Er zittert vor Aufregung am ganzen Körper. Gleich rennt er los, quer über den steilen Hang. Aber vorher schaut er noch einmal zu dir zurück.
> 42 ? flag jorin | Pfeif Jorins Ruf, bevor er losrennt.
> 42 ? has bread ! drop bread | Lock ihn mit deinem Brot zurück, dann ist das Brot aber weg.
> 42 ? pip >= 2 | Sag ganz ruhig „Bleib“, er hört auf dich.
> 53 | Lass ihn laufen, ein alter Hund fängt sowieso kein Murmeltier.

== 42
# The sheep path ends at a spring beside a flat stone carved with Gran's little sheep sign; soak the moss (time) or follow Pip to a small ruined hut (time).
Der Schafsteig endet an einer Quelle. Daneben liegt ein flacher Stein, warm von der Sonne. In den Stein ist ein kleines Schaf geritzt. Du kennst das Zeichen. Oma malt es auf ihre Marmeladengläser.

Pip legt sich auf den Stein, als wäre es seiner. Dann springt er auf und läuft zu einer kleinen Hütte am Hang. Er bellt und schaut zurück.

Bis zum Pass ist es nicht mehr weit.
> 40 | Steig gleich hinauf zum Pass.
> 40 ! moss =3, time +1 | Mach das Moos an der Quelle nass, auch wenn es ein wenig dauert.
> 55 ! time +1 | Folg Pip zu der Hütte, auch wenn es ein Umweg ist.

== 43
# Down the long shepherds' path with Cleo in the sun (the moss dries a step); a brown goat follows and noses at the rucksack; Cleo tells of the one clear night of frost; Pip may herd (trust).
! unflag view
! moss -1
Der Hirtenweg zieht in langen Kehren über die Almen. Die Sonne scheint warm. Eine braune Ziege mit krummem Horn ist euch nachgelaufen. Immer wieder stupst sie mit der Nase an deinen Rucksack. Sie riecht die Reiser.

Cleo erzählt vom Frost. „Es war eine einzige klare Nacht, vor einer Woche“, sagt sie. „Am Morgen waren alle Knospen braun. Dan sagt, die alten Bäume waren schon müde. Jetzt kommen sie nicht wieder.“

? pip >= 2 | Pip umkreist die Ziege. Er sieht aus, als hätte er Lust auf Arbeit.
> 100 ? pip >= 2 ! pip +1 | Lass Pip die Ziege zurücktreiben, wie er es früher bei Oma getan hat.
> 49 | Trag den Rucksack vor dem Bauch, auch wenn das unbequem ist.
> 49 ? has bread ! drop bread | Gib der Ziege dein Brot, dann lässt sie den Rucksack in Ruhe.

== 44
# Sliding down the old snowfield with Cleo: she says why it is safe here (only meadow at the bottom) and that one never slides where stones lie below; on the blanket like a sledge, or on the seat of the trousers; Pip races alongside; a second slide with Pip costs time.
! unflag view
Das Schneefeld ist alt und körnig, wie grober Zucker. Es reicht vom Pass weit hinunter. Unten wird es flach und endet in einer Wiese.

„Hier geht das, unten ist nur Wiese“, sagt Cleo. „Wo unten Steine sind, rutscht man nie.“ Dann setzt sie sich hin und saust los, mit einem Freudenschrei.
? has blanket | Du setzt dich auf deine Decke, hältst den Rucksack fest und stößt dich ab. Die Decke saust über den Schnee wie ein Schlitten.
? lacks blanket | Du setzt dich in den Schnee und stößt dich ab. Der Schnee spritzt überall hin, in den Kragen, in die Ärmel, sogar in den Rucksack.

Pip rennt bellend neben dir her. Er will gewinnen. Unten bleibst du in der Wiese liegen und lachst.
> 50 | Steh auf und geh weiter, Hochwiese ist schon nah.
> 102 ? has blanket and time >= 11 ! pip +1 | Steig noch einmal hinauf und rutsch mit Pip auf dem Schoß, auch wenn es Zeit kostet.
> 102 ? has blanket and time <= 10 ! time +1, pip +1 | Steig noch einmal hinauf und rutsch mit Pip auf dem Schoß, auch wenn es Zeit kostet.

== 45
# The short steep brook path: the reader holds the open tin into the spray and the moss is wet again; wet stones are slippery for old Pip: the rope round his chest like a short lead, stone by stone; walking with him through the grass beside the brook (a detour, slow; no carrying on wet stones); or showing him each dry stone (trust).
! unflag view
! moss =3
Der Bachweg ist steil. Neben dir springt der Bach über Felsen, und feine Gischt sprüht dir ins Gesicht. Du hältst die offene Dose kurz in die Gischt, und das Moos wird wieder nass.

Cleo hüpft von Stein zu Stein wie eine ihrer Ziegen. Für dich sind die meisten Steine glatt und nass. Und für Pip mit seinen alten Beinen erst recht.

? pip >= 2 | Pip schaut auf die Steine und dann auf dich. Er traut sich, wenn du es ihm zeigst.
> 51 ? has rope | Bind Pip das Seil um die Brust, wie eine kurze Leine, und geh Stein für Stein.
> 51 ! time +1 | Geh mit Pip neben dem Bach durchs Gras hinunter, langsam, auch wenn es ein Umweg ist.
> 51 ? pip >= 2 ! pip +1 | Geh voran und zeig Pip jeden trockenen Stein.

== 46
# After the storm the ridge is wet and the air washed, a rainbow over the valley; the same kind of rock step, now slippery: rope or trust, or the wet scree.
Das Gewitter zieht über das Tal davon. Der Fels glänzt nass, und über dem Steintal steht ein Regenbogen. Die Luft ist kühl und frisch.

Bald kommst du an eine Felsstufe, so hoch wie du. Die Tritte im Fels sind nass und glatt. Pip schaut hinunter und dann zu dir.

? pip >= 2 | Er wedelt. Er traut dir.
? pip <= 1 | Er zittert ein wenig. So nass mag er die Stufe nicht.
> 48 ? has rope | Bind Pip das Seil um die Brust und lass ihn langsam hinunter, Pfote für Pfote.
> 48 ? pip >= 2 | Kletter vorsichtig hinunter und fang Pip auf, wenn er springt.
> 60 | Nimm den Umweg über das nasse Geröll: sicher, aber langsam.

== 47
# The reader waits out the storm with Pip in a small stone shelter hut a little below the ridge (off the ridge, out of the lightning); the blanket keeps both warm (trust); it costs two hours; then back up and on along the wet ridge or down to the Stone Valley.
! time +2
? has blanket ! pip +1
Ihr schlüpft in die kleine Hütte. Kaum sitzt ihr, da fallen die ersten Tropfen. Dann blitzt es, und der Donner rollt über den Grat. Es regnet so dicht wie aus einer Gießkanne.

Ihr sitzt im Trockenen. Pip drückt sich an dich. Er zittert bei jedem Donner.
? has blanket | Du holst die Decke heraus und wickelst euch beide ein. Pip seufzt und legt den Kopf auf dein Knie.
? lacks blanket | Es wird kalt. Du nimmst Pip in den Arm, damit ihr euch gegenseitig wärmt.

Nach langer Zeit grollt es nur noch weit weg.
> 46 | Steig wieder auf den Grat und geh weiter, jetzt, wo der Regen aufhört.
> 31 | Steig über die nassen Wiesen ins Steintal hinunter, wo es geschützt ist.

== 48
# Under the Horn after the storm: in the cool wet air the moss at least dries no further (true for every moss value on the sheet); an ibex mother and two young on the wet wall; watching them pleases Pip (the clock already stands at afternoon after the storm, so it costs no more).
Unter dem Horn ist der Grat breit und grün. Der Regen hat alles gewaschen. In der kühlen Luft trocknet das Moos wenigstens nicht weiter.

Hoch oben an der nassen Wand stehen Steinböcke, eine Mutter und zwei Junge. Sie klettern, wo nicht einmal Gras wächst. Pip bellt einmal. Die Steinböcke schauen nur herunter, ganz ruhig.

Vor dir senkt sich der Grat zum Pass hinunter.
> 40 | Geh hinunter zum Pass.
> 40 ! pip +1 | Schau mit Pip den Steinböcken zu, auch wenn es spät wird.

== 49
# A summer dairy halfway down: Cleo's aunt makes cheese, gives milk and points to the trough for the moss (time).
Auf halbem Weg steht eine Almhütte. Davor rührt eine Frau in einem großen Kessel. Es riecht nach warmer Milch. „Meine Tante“, sagt Cleo. „Sie macht Käse.“

Die Tante gibt dir einen Becher Milch. Dann schaut sie in deine Dose. „Das Moos hat Durst“, sagt sie und zeigt auf den Trog am Brunnen.

Pip bekommt eine Käserinde und kaut sie mit großem Ernst.
> 56 | Bedank dich und geh gleich weiter ins Dorf.
> 56 ! moss =3, time +1 | Mach das Moos im Trog nass und ruh dich kurz aus.
> 101 ? time <= 10 ! time +1 | Hilf der Tante beim Käse, auch wenn es Zeit kostet.
> 101 ? time >= 11 | Hilf der Tante beim Käse, auch wenn es Zeit kostet.

== 50
# At the foot of the snowfield: without the blanket the trousers are soaked but snow has soaked the moss too; with it the reader is dry; an icy meltwater brook to cross.
? lacks blanket ! moss =3
? lacks blanket | Deine Hose ist klatschnass. Du schaust nach der Dose. Schnee ist hineingerieselt und schmilzt. Das Moos ist wieder ganz nass.
? has blanket | Die Decke ist nass, aber du bist trocken. Und die Dose auch.
Unter dem Schnee gluckert Schmelzwasser hervor und wird zu einem breiten Bach. Er ist flach, aber eiskalt. Auf der anderen Seite führt ein Pfad hinunter nach Hochwiese.
> 57 | Wate barfuß hindurch und lass Pip allein hinüberspringen.
> 57 ! pip +1 | Trag Pip auf dem Arm hinüber, damit er keine kalten Pfoten bekommt.
> 57 ? lacks blanket ! time +1 | Setz dich erst in die Sonne, bis deine Hose trocken ist.

== 51
# A waterfall pool halfway down; Cleo shows the wooden water channel that once watered the orchard: down the brook (steep) or along the channel (flat, a long bend, time).
Auf halbem Weg stürzt der Bach in ein rundes Becken. Das Wasser ist grün und klar. Von dem Becken führt eine schmale Rinne aus Holz am Hang entlang.

„Das ist unser Wasserweg“, sagt Cleo. „Der bringt das Wasser bis in den Obstgarten. Früher hat Dan die Bäume damit gegossen.“

Pip trinkt aus der Rinne und niest, weil das Wasser so kalt ist.
> 58 | Steig weiter am Bach hinunter: steil, aber kurz.
> 103 ? time <= 11 ! time +1 | Geh an der Holzrinne entlang: flach, aber im großen Bogen.
> 103 ? time >= 12 | Geh an der Holzrinne entlang: flach, aber im großen Bogen.

== 52
# Sitting still in the fog with Pip; after two hours it lifts and a cairn stood twenty steps away all along.
Du setzt dich auf einen Stein. Pip legt sich dicht neben dich. Er ist warm wie ein Ofen. Es ist ganz still. Nur manchmal tropft es von einem Felsen.

Du wartest lange. Du zählst bis hundert, dann noch einmal. Pip schläft dabei ein und schnarcht leise.

Endlich wird der Nebel heller. Und da, keine zwanzig Schritte weit, steht ein Steinmännchen. Du musst lachen. Pip wacht auf und wedelt, als hätte er es die ganze Zeit gewusst.
> 33 | Geh zum Steinmännchen und weiter bergauf.

== 53
# Pip chases the marmots, who simply vanish into their burrows; he comes back proud with a muddy nose; scolding him costs trust. Waiting costs an hour (no more once it is afternoon).
? time <= 10 ! time +1
Pip saust los. Die Murmeltiere pfeifen und verschwinden in ihren Löchern, eins nach dem anderen. Pip steckt die Nase in ein Loch und bellt hinein. Drinnen bleibt es still.

Du wartest. Und wartest. Endlich kommt Pip zurück, die Nase voller Erde. Er sieht sehr stolz aus. Gefangen hat er natürlich nichts.
> 42 | Wisch ihm die Nase ab und geh weiter.
> 42 ! pip -1 | Schimpf mit ihm, auch wenn er dann beleidigt ist.

== 54
# Waiting under a leaning block on a stone bench; the fog tears open for a moment and shows the row of cairns up to a tarn.
Unter dem Block ist es trocken. Jemand hat hier eine Bank aus Steinen gebaut. Du setzt dich, und Pip legt sich auf deine Füße.

Der Nebel zieht vorbei wie langsamer Rauch. Einmal pfeift ein Murmeltier, ganz nah, und Pip spitzt die Ohren.

Dann reißt der Nebel für einen Augenblick auf. Du siehst eine lange Reihe Steinmännchen, bergauf bis zu einem kleinen See. Schnell merkst du dir den Weg.
> 33 | Geh los, solange du die Reihe noch vor Augen hast.

== 55
# Gran's old summer hut: Pip lies in his old corner; on a nail hangs a small brass bell; goats and sheep follow a bell (this pays off in Hochwiese).
Die Hütte ist aus Steinen gebaut, das Dach ist halb eingefallen. Pip läuft hinein und legt sich in eine Ecke, als hätte er dort schon hundertmal gelegen.

Über der Tür ist wieder Omas Schaf geritzt. Das war Omas Sommerhütte. An einem rostigen Nagel hängt eine kleine Glocke aus Messing. Du schüttelst sie. Sie klingt hell und klar.

Oma hat dir erzählt: Ziegen und Schafe laufen einer Glocke nach. Meistens jedenfalls.
> 40 ! flag bell | Nimm die Glocke mit, sie ist klein und passt in die Tasche.
> 40 | Lass die Glocke hängen, wo sie immer gehangen hat.

== 56
# Arriving at the long goat stable at the top of Hochwiese; the latch is old (goats are in at night, if the latch holds); the grey orchard below.
Der Weg endet an einem langen Stall am oberen Rand von Hochwiese. Cleo rüttelt an der Stalltür. „Nachts sind die Ziegen hier drin“, sagt sie. „Wenn der Riegel hält.“

Von hier siehst du über die Dächer. Mitten im Dorf steht der alte Obstgarten. Die Bäume sind grau und kahl, kein Blatt, keine Knospe.

Cleo zieht dich am Ärmel. „Komm. Alle warten auf dich.“
> 64 | Geh mit Cleo hinunter auf den Dorfplatz.
> 120 ? time <= 11 ! time +1 | Hilf Cleo erst, die Ziegen in den Stall zu bringen.
> 120 ? time >= 12 | Hilf Cleo erst, die Ziegen in den Stall zu bringen.

== 57
# The snowfield path ends at Hochwiese's beehives above the village; the bees hum with nothing to visit, because the orchard bears no blossom.
Der Pfad führt an bunten Bienenkästen vorbei. Die Bienen summen müde um die Kästen herum. „Das sind unsere Bienen“, sagt Cleo. „Die suchen Blüten. Aber unser Obstgarten blüht nicht mehr.“

Weiter unten siehst du die Dächer von Hochwiese. Mitten im Dorf stehen graue Bäume ohne ein einziges Blatt.

Pip schnappt nach einer Biene und lässt es dann lieber.
> 64 | Lauf mit Cleo hinunter auf den Dorfplatz.

== 58
# The brook path ends at the little mill at the bottom of the village; the miller waves: everyone is waiting.
Unten am Dorf klappert eine kleine Mühle. Das Wasserrad dreht sich langsam. Ein Mann mit Mehl im Bart winkt dir zu. „Da bist du ja!“, ruft er. „Alle warten auf dich.“

Von hier unten siehst du die Häuser von Hochwiese den Hang hinaufsteigen. Mitten im Dorf stehen graue Bäume ohne ein Blatt.
> 64 | Geh mit Cleo hinauf zum Dorfplatz.

== 59
# Following the stream up through the fog to a small waterfall with wet rock beside it: tie the rope round Pip's chest and help him up from above, step by step; light the lantern to look for a better way; or take the slow grassy slope.
Der Bach führt dich bergauf, Stein für Stein. Dann rauscht vor dir ein kleiner Wasserfall aus dem Nebel. Daneben ist der Fels nass und steil, aber er hat gute Tritte.

Pip schaut den Fels hinauf und dann zu dir. Im Nebel siehst du die Tritte nur schlecht.

Etwas weiter weg führt ein Grashang hinauf. Er ist flacher, aber du weißt nicht, wohin er führt.
> 33 ? has rope | Bind Pip das Seil um die Brust und hilf ihm von oben, Tritt für Tritt.
> 119 ? has lantern | Zünd die Laterne an und schau, ob es einen besseren Weg gibt.
> 33 ? time <= 10 ! time +1 | Nimm den flachen Grashang, langsam und ohne Sicht.
> 33 ? time >= 11 | Nimm den flachen Grashang, langsam und ohne Sicht.

== 60
# The detour over wet scree after the storm: slow and slippery; Pip is cleverer and only steps on stones that do not wobble.
Das Geröll ist nass vom Regen. Die Steine glänzen und rutschen. Du gehst langsam, wie auf Eiern.

Pip ist schlauer als du. Er tritt nur auf die großen Steine, die nicht wackeln. Nach einer Weile gehst du einfach hinter ihm her, Schritt für Schritt in seine Spuren.

Aus dem Tal steigen weiße Wolkenfetzen auf, wie Dampf aus einem Topf.
> 48 | Folg Pip bis unter das Horn.
> 48 ! pip +1 | Lob Pip laut für jeden guten Stein, bis er stolz voranläuft.

== 61
# On the lower path a flock of sheep blocks the way; Pip remembers his old work and moves them on a sign; waiting costs time; bread lures them off.
Unten auf der Wiese grast eine große Herde Schafe. Sie stehen mitten auf dem Pfad und denken nicht daran, Platz zu machen.

Pip bleibt stehen. Seine Ohren stellen sich auf. Er duckt sich ein wenig, so wie früher, als er noch mit Oma Schafe gehütet hat. Er sieht dich an. Er wartet nur auf dein Zeichen.
> 104 ! pip +1 | Gib Pip ein Zeichen und lass ihn die Herde zur Seite treiben.
> 42 ! time +1 | Warte, bis die Schafe von selbst weiterziehen, auch wenn es dauert.
> 42 ? has bread ! drop bread | Lock die Schafe mit deinem Brot vom Pfad, dann ist es aber weg.

== 62
# The pass stone: a stone as big as a cupboard with a tin box and a book inside; first-timers write their name in the book (the reader writes theirs and Pip's); long ago someone scratched the same little sheep Gran paints; the view from the lookout rock shows here too, as in 105; then the same three ways.
Mitten am Pass steht ein Stein, so groß wie ein Schrank. Im Stein steckt eine Blechkiste mit einem Buch. „Das ist der Passstein“, sagt Cleo. „Wer zum ersten Mal über den Pass geht, schreibt sich hinein.“

Du schreibst deinen Namen ins Buch. Und daneben, etwas kleiner: PIP.

Ganz unten in den Stein ist ein kleines Schaf geritzt, alt und verwittert. Genau so ein Schaf malt Oma auf ihre Marmeladengläser.

? flag view | Vom Felsen aus hast du alle drei Wege gesehen. Der Bachweg führt wirklich am schnellsten ins Dorf.
> 43 | Geh mit Cleo den bequemen Hirtenweg, auch wenn die Sonne das Moos trocknet.
> 44 | Rutsch über das Schneefeld: schnell, aber du wirst nass.
> 45 | Nimm den kurzen, steilen Bachweg, wo die Steine glatt sind.

== 63
# At the end of the sunny ridge a cheeky jackdaw steals some of Tamo's cheese; laugh and go on, or give the rest to Pip (trust).
Am Ende des Grats machst du Rast auf einem warmen Stein. Du packst Tamos Käse aus. Da landet eine Dohle neben dir, schwarz und frech, mit hellen Augen.

Sie legt den Kopf schief. Du legst den Kopf schief. Zack! Schon hat sie ein Stück Käse im Schnabel und hüpft davon. Pip bellt empört.

Ein Stück Käse ist noch übrig.
> 40 | Lach über die Dohle und steig weiter zum Pass.
> 40 ! pip +1 | Gib Pip den Rest vom Käse, bevor die Dohle wiederkommt.

== 99
# Pip leads through the fog on Jorin's whistle, nose to the ground; he stops at a fallen cairn: rebuild it for the next walker (time) or follow Pip on.
Pip hört den Pfiff und trabt los, die Nase dicht am Boden. Alle paar Schritte bleibt er stehen und wartet, bis du ihn siehst. Dann trabt er weiter.

Einmal hörst du ihn hecheln, aber du siehst ihn nicht. Du pfeifst noch einmal. Sofort taucht er wieder auf, wedelnd, als wäre das ein Spiel.

Dann sitzt er vor einem Haufen Steine. Das Steinmännchen hier ist umgefallen. Pip schnuppert daran und schaut dich an.
> 33 ? time <= 10 ! time +1, flag cairn | Bau das Steinmännchen wieder auf, damit der Nächste den Weg findet.
> 33 ? time >= 11 ! flag cairn | Bau das Steinmännchen wieder auf, damit der Nächste den Weg findet.
> 33 | Folg Pip weiter, er kennt den Weg auch ohne Steinmännchen.

== 100
# Pip herds the brown goat back up the slope like in Gran's days; Cleo stares and wants to borrow him.
Pip duckt sich und läuft in einem großen Bogen um die Ziege herum. Er bellt nicht. Er schaut sie nur an, ganz fest.

Die Ziege meckert laut. Dann dreht sie um und trottet den Hang hinauf, zurück zu den anderen. Pip trabt hinter ihr her, bis sie bei der Herde ist. Dann kommt er zurück und setzt sich neben dich, als wäre nichts gewesen.

Cleo starrt ihn an. „Das hat er bei deiner Oma gelernt?“, fragt sie. „Kann ich ihn mir mal ausleihen?“
> 49 | Lach und sag, dass Pip nicht zu verleihen ist.

== 101
# Making cheese with Cleo's aunt; she looks at the clear sky and gives the second frost warning: after such a clear day frost often comes, then you cover young trees.
Die Tante gibt dir einen langen Holzlöffel. Du rührst im Kessel, bis dir der Arm wehtut. Die Milch wird dick und weich, wie Pudding.

Pip sitzt neben dem Kessel und wartet. Er weiß genau, dass gleich etwas abfällt.

Die Tante schaut in den Himmel. Kein Wölkchen ist zu sehen. „So ein klarer Tag“, sagt sie. „Danach kommt oft eine kalte Nacht. Dann deckt man die jungen Bäume zu, sonst holt sie der Frost.“

Zum Abschied gibt sie dir ein Stück Käse, eingewickelt in ein Tuch.
> 56 | Bedank dich und geh mit Cleo weiter ins Dorf.

== 102
# A second slide with Pip on the reader's lap on the blanket; Cleo cheers.
Du stapfst noch einmal hinauf. Pip springt dir auf den Schoß, und los geht es.

Die Decke saust über den Schnee. Pips Ohren flattern im Wind. Er bellt die ganze Zeit, vor lauter Freude. Unten kippt ihr um und rollt in die Wiese.

Cleo klatscht in die Hände. „Das war die schnellste Fahrt in diesem Jahr!“, ruft sie.

Pip leckt dir den Schnee von der Nase.
> 50 | Steh auf, schüttel den Schnee ab und geh weiter.

== 103
# Along the wooden channel: one board has slipped and water spills down the slope; the reader and Cleo put it back, so the water reaches the orchard again (the dry ground only made the frost worse; sets channel: Cleo tells Dan at supper in 111).
! flag channel
Die Holzrinne führt am Hang entlang, fast ganz eben. Das Wasser gluckert neben dir her.

Dann kommt eine Stelle, wo ein Brett verrutscht ist. Das Wasser läuft einfach den Hang hinunter, statt weiter durch die Rinne.

„Darum ist der Boden im Obstgarten so trocken!“, ruft Cleo. „Das hat den alten Bäumen beim Frost auch nicht geholfen.“ Ihr packt zu zweit an und schiebt das Brett zurück. Es ist schwer und glitschig. Aber dann fließt das Wasser wieder weiter, hinunter zum Obstgarten.

Cleo strahlt. „Das erzählen wir Dan.“
> 56 | Folg der Rinne bis zum Dorf.

== 104
# Pip moves the sheep off the path on a sign, the way he did for Gran; an old ewe lets him pass as if she knew him.
Du hebst die Hand. Pip saust los, tief geduckt. Er läuft einen großen Bogen um die Herde, erst hierhin, dann dorthin, ganz ohne Bellen.

Die Schafe drängen sich zusammen und trotten zur Seite. Der Pfad ist frei.

Ein altes Schaf bleibt stehen und schaut Pip lange an. Pip schaut zurück. Dann geht das Schaf weiter, ganz langsam, als würde es ihn kennen.

Pip kommt zurück, mit hängender Zunge und leuchtenden Augen.
> 42 | Lob ihn und geh weiter auf dem Schafsteig.

== 106
# Pip splashes in the tarn and shakes himself dry all over the reader; a happy dog.
Pip watet ins flache Wasser. Er schnappt nach den kleinen Wellen. Dann legt er sich einfach hin, mitten in den See, und schnauft zufrieden.

Als er herauskommt, stellt er sich direkt neben dich. Du weißt, was jetzt kommt. Zu spät! Pip schüttelt sich, und du bist nass von oben bis unten.

Pip sieht so glücklich aus wie lange nicht. Du musst lachen.
> 40 | Wring deine Ärmel aus und steig hinauf zum Pass.

== 118
# Early on the sunny ridge a family of chamois crosses the path; a trusting Pip stays at the reader's side, otherwise he barks once.
Die Sonne steht noch tief, und der Grat leuchtet golden. Plötzlich springt ein ganzes Rudel Gämsen über den Weg. Sie sind braun, mit kleinen krummen Hörnern.

? pip >= 2 | Pip bleibt dicht bei dir und schaut ihnen nur nach. Er zittert vor Aufregung, aber er bleibt.
? pip <= 1 | Pip bellt einmal laut. Die Gämsen springen davon, schneller, als du schauen kannst.

Die letzte Gämse ist ganz klein. Sie dreht sich noch einmal um, dann ist sie weg.
> 29 | Geh weiter über den Grat.

== 119
# The lantern shows old steps beside the waterfall; Pip goes ahead, the reader holds on to the rock; up in the fog.
Die Laterne macht im Nebel eine kleine, goldene Kugel aus Licht. Im Licht siehst du alte Stufen neben dem Wasserfall. Jemand hat sie vor langer Zeit in den Fels gehauen.

Pip geht vor, du hältst dich am Fels fest. Stufe für Stufe steigt ihr hinauf.

Oben leckt Pip dir die Hand, als wollte er sagen: Gut gemacht.
> 33 | Folg dem Bach weiter bergauf.

== 120
# Helping Cleo bring the goats into the long stable: the latch of the stable and of the garden gate are old (setting up the goat night); a trusting Pip helps; the brown goat with the crooked horn slips out again and two small ones follow her (so she can be in the vegetable garden in 65, and goats still roam the square in 64).
Die Ziegen wollen nicht in den Stall. Sie wollen überallhin, nur nicht hinein. Cleo schiebt, du lockst, und eine braune Ziege mit krummem Horn springt auf eine Kiste.

? pip >= 2 | Pip läuft einmal um die Herde herum. Da gehen sie hinein, eine nach der anderen. Nur die braune entwischt wieder, und zwei kleine laufen ihr nach.
? pip <= 1 | Pip setzt sich lieber hin und schaut zu. Es dauert, aber am Ende sind fast alle drin. Nur die braune entwischt wieder, und zwei kleine laufen ihr nach.

Cleo schließt die Tür mit einem Stück Draht. „Der Riegel ist alt“, sagt sie. „Und der am Gartentor ist ganz kaputt.“
> 64 | Geh mit Cleo hinunter auf den Dorfplatz.

# ---------------------------------------------------------------------------------------------------------------
# Chapter 3: Hochwiese, the village and the grafting.

== 64 chapter 3
# Hochwiese: the dead orchard and twelve young stems waiting; Dan on his bench; goats roam the square; dry moss shows; the reader wets the moss at the well (goats!), goes straight to Dan, or follows Pip. The time is raised to 11 (afternoon) if it is lower, and never lowered; chapter 2 caps it at 12.
? time <= 10 ! time =11
Der Dorfplatz von Hochwiese ist mit runden Steinen gepflastert. In der Mitte plätschert ein Brunnen. Dahinter liegt der alte Obstgarten, grau und kahl.

Zwischen den alten Bäumen stehen zwölf junge Stämmchen in einer Reihe, dünn wie Besenstiele. Auf sie kommen die Reiser.

Ziegen laufen frei über den Platz. Auf einer Bank sitzt ein alter Mann. „Das ist Dan“, sagt Cleo. „Er weiß alles über Bäume.“
? moss == 1 | Die Dose fühlt sich warm an. Das Moos ist fast trocken.
? moss <= 0 | Die Dose ist warm und leicht. Das Moos ist ganz trocken.
? pip >= 2 | Pip hebt die Nase und zieht zu dem dicksten der grauen Bäume.
> 65 | Mach zuerst das Moos am Brunnen nass, wo die Ziegen herumlaufen.
> 68 ? time <= 11 | Bring die Dose gleich zu Dan.
> 69 ? time >= 12 | Bring die Dose gleich zu Dan.
> 67 ? pip >= 2 | Lauf Pip nach und schau, was er an dem alten Baum gefunden hat.
> 112 | Sag erst den Leuten auf dem Platz Hallo, sie winken dir schon.

== 65
# At the well the moss gets wet again, but a white goat comes for the green cuttings while Cleo needs help in the vegetable garden. Every way helps Cleo: shut the tin in the pack first (121), set Pip to guard it, lure the goat with Gran's bell, or leave the tin open on the well (the warned risk, 66).
! moss =3
Du öffnest die Dose und hältst das Moos ins kalte Brunnenwasser. Es saugt sich voll, bis es tropft.

Da hörst du ein Meckern. Eine weiße Ziege trabt heran. Ihre Augen hängen an den grünen Reisern. Cleos Worte fallen dir ein: Ziegen fressen alles, was grün ist.

Im selben Moment ruft Cleo von der anderen Seite des Platzes: „Hilf mir! Die braune ist im Gemüsegarten!“
? pip >= 2 | Pip stellt sich zwischen dich und die Ziege und sieht dich an. Er wartet auf ein Wort.
sign: fressen alles, was grün ist
> 121 | Mach die Dose zu, steck sie in den Rucksack und hilf Cleo.
> 70 ? pip >= 2 ! pip +1 | Sag Pip, er soll die Dose bewachen, und lauf zu Cleo.
> 113 ? flag bell | Läute Omas Glocke und lock die Ziege vom Brunnen weg.
> 66 | Lass die Dose offen am Brunnen stehen, du bist ja gleich zurück.

== 66 end bad: Die Ziege war schneller
# Bad ending (gentle): the reader left the tin open on the well; while they help Cleo the white goat eats the cuttings; Dan laughs a little; home over the pass, Gran plans to bring new cuttings together.
Du lässt die offene Dose am Brunnen stehen und rennst los. Zu zweit treibt ihr die braune Ziege aus dem Gemüsegarten. Als du dich umdrehst, steht die weiße Ziege am Brunnen. Sie kaut. Aus ihrem Maul hängt ein grüner Zweig. Die Dose ist leer.

Pip bellt sie an. Die Ziege kaut ruhig weiter.

Dan kommt herüber und seufzt. Dann lacht er doch ein bisschen. „Die frisst sogar Hüte“, sagt er. „Meinen besten hat sie auch schon gefressen.“

Am nächsten Tag gehst du mit Pip über den Pass nach Hause. Oma hört sich alles an. Dann sagt sie: „Im Winter schneiden wir neue Reiser. Und dann bringen wir sie zusammen hin. Mein Knie, du und ich.“

== 67
# Pip digs at the foot of the oldest dead tree and finds a thin green shoot from its living root; Dan kneels: the oldest tree in the village will get a cutting too. Reached from 64, 70, 112, 113 and 121 (Pip's trust 2 or more); the well is offered only while the moss is not yet wet (3).
! flag root
Pip läuft zu dem dicksten der grauen Bäume. Er schnüffelt um den Stamm herum und fängt an zu graben. Erde fliegt.

„Pip, nicht!“, rufst du. Dann siehst du es auch. Unten an der Wurzel, halb unter altem Laub, wächst ein dünner grüner Trieb.

Cleo holt Dan. Der alte Mann kniet sich mühsam hin und streicht über den Trieb. „Die Wurzel lebt noch“, flüstert er. „Das ist der älteste Baum im Dorf. Hier setzen wir auch ein Reis drauf.“

Pip sitzt daneben und sieht sehr wichtig aus.
> 68 ? time <= 11 | Geh mit Dan zu seiner Bank und zeig ihm die Dose.
> 69 ? time >= 12 | Geh mit Dan zu seiner Bank und zeig ihm die Dose.
> 65 ? moss <= 2 | Lauf erst zum Brunnen und mach das Moos nass, auch wenn dort Ziegen sind.

== 70
# Pip guards the tin and the white goat thinks better of it, while the reader helps Cleo in the vegetable garden; then on to Dan, or after Pip to the old tree (67) if the root is not yet found.
Pip setzt sich vor die Dose. Die weiße Ziege kommt näher. Pip knurrt ganz leise, nur einmal. Die Ziege bleibt stehen und überlegt es sich anders.

Zu zweit treibt ihr die braune Ziege aus dem Gemüsegarten. Cleo lacht und wischt sich die Hände an der Hose ab. „Danke“, sagt sie.

Die Dose steht noch auf dem Brunnenrand. Das Moos darin ist nass und die Reiser sind grün.
> 68 ? time <= 11 | Bring die Dose zu Dan.
> 69 ? time >= 12 | Bring die Dose zu Dan.
> 67 ? no root | Lauf Pip nach, er schnüffelt am dicksten alten Baum.

== 68
# Dan, the old grafter with shaking hands, judges the cuttings by the moss (dry means brown under the bark, most are lost) and teaches the one rule with its reason: the green layer under the bark is where the tree grows, green to green; a cutting that got too dry has no green left (the sign stands in that plain line); by daylight the village children may help.
Dan hat einen weißen Bart wie Wolle. Seine Hände zittern ein wenig, als er die Dose öffnet.
? moss >= 3 | „Grün und frisch“, sagt er. „Als wären sie heute geschnitten.“
? moss == 2 | „Gut“, sagt er. „Ein bisschen müde, aber gut.“
? moss == 1 | „Die haben Durst“, sagt er. „Ein paar sind schlapp.“
? moss <= 0 | Er schüttelt den Kopf. „Zu trocken“, sagt er leise. „Unter der Rinde sind sie schon braun. Die meisten sind hin.“

Dann zeigt er dir, wie es geht: das Stämmchen schräg anschneiden, das Reis auch, die Schnitte aufeinanderlegen, fest binden. „Unter der Rinde ist eine dünne grüne Schicht“, sagt er. „Da wächst der Baum. Grün an Grün, nur dann wachsen sie zusammen. Wird ein Reis zu trocken, ist kein Grün mehr da.“
sign: Zu trocken
> 72 ? moss <= 0 | Versuch es trotzdem mit Dan, Reis für Reis.
> 73 ? moss >= 1 | Fang mit Dan allein an, langsam, er erklärt dir jeden Schnitt.
> 74 ? moss >= 1 | Hol die Kinder aus dem Dorf dazu: schneller, aber wilder.
> 71 ? moss >= 1 | Zeig Dan erst den Zettel, der unter dem Deckel klebt.

== 69
# Arriving at dusk: Dan judges the moss (dry means brown under the bark) and teaches green to green as the light goes; the children are at supper; the grafting must be done tonight by lamp or lantern light. Under the capped clock no reader comes here with moss 2, so there is no moss 2 line. The sign stands in Dan's plain lesson, as in 68.
Dan hat einen weißen Bart wie Wolle. Es dämmert schon, und seine Hände zittern ein wenig, als er die Dose öffnet.
? moss >= 3 | „Grün und frisch“, sagt er. „Als wären sie heute geschnitten.“
? moss == 1 | „Die haben Durst“, sagt er. „Ein paar sind schlapp.“
? moss <= 0 | Er schüttelt den Kopf. „Zu trocken“, sagt er leise. „Unter der Rinde sind sie schon braun. Die meisten sind hin.“

Dann zeigt er dir, wie es geht: schräg schneiden, aufeinanderlegen, fest binden. „Unter der Rinde ist eine grüne Schicht“, sagt er. „Da wächst der Baum. Grün an Grün, nur dann wachsen sie zusammen. Wird ein Reis zu trocken, ist kein Grün mehr da.“

„Die Kinder sind beim Abendessen“, sagt Cleo. „Und morgen ist es für die Reiser zu spät.“
sign: Zu trocken
> 72 ? moss <= 0 | Versuch es trotzdem mit Dan, Reis für Reis.
> 79 ? moss >= 1 | Fang mit Dan gleich an, im letzten Licht.
> 71 ? moss >= 1 | Zeig Dan erst den Zettel, der unter dem Deckel klebt.

== 72 end mixed: Zu trocken
# Mixed ending: the cuttings dried on the way; Dan grafts them all anyway; in early summer Cleo writes that three of twelve have leaves; Dan already puts moss in the well; Gran fetches a new tin.
Ihr arbeitet bis in die Nacht. Dan schneidet, du hältst und bindest. Aber die meisten Reiser sind unter der Rinde braun statt grün. Dan setzt sie trotzdem alle.

Im Frühsommer schreibt Cleo dir einen Brief. Drei Stämmchen haben Blätter bekommen. Drei von zwölf.

„Drei sind besser als keins“, schreibt sie. „Dan sagt, nächstes Jahr bringst du die anderen. Er legt schon mal Moos in den Brunnen.“

Oma liest den Brief zweimal. Dann holt sie schon mal eine neue Dose vom Regal.

== 73
# Grafting with Dan by daylight: he cuts with shaking hands and the first cut lies a little off; the reader must remember green to green and fix each one (slow), or bind fast.
Dan holt ein kleines Messer, Bast zum Binden und einen Topf mit Baumwachs. „Das Messer bleibt bei mir“, sagt er. „Du hältst, und du bindest.“

Er schneidet das erste Stämmchen schräg an, dann das erste Reis. Seine Hände zittern. Du legst die Schnitte aufeinander. Sie sehen gut aus. Aber ganz genau passen sie nicht.

Dan reicht dir den Bast und wartet.
> 75 ! flag green | Schieb das Reis hin und her, bis Grün an Grün liegt, auch wenn es dauert.
> 76 | Bind es gleich fest, Dan hat das schließlich schon tausendmal gemacht.

== 74
# Cleo whistles up the village children and everyone wants to bind; Dan keeps the knife; a boy binds his cutting upside down: teach green to green first (slow) or let everyone start.
! flag kids
Cleo steckt zwei Finger in den Mund und pfeift. Gleich kommen Kinder aus allen Gassen, fünf, sechs, sieben. Alle wollen helfen.

Dan lacht. „Na gut“, sagt er. „Ich schneide, ihr bindet. Das Messer bleibt bei mir.“

Er schneidet schneller, als du denkst. Bald hält jedes Kind ein Stämmchen, ein Reis und eine Rolle Bast. Ein Junge bindet sein Reis verkehrt herum an, mit den Knospen nach unten. Die anderen kichern.
> 77 ! flag green, time +1 | Zeig jedem Kind, wie Grün an Grün liegt, auch wenn alle ungeduldig werden.
> 78 | Lass alle gleich losbinden, Hauptsache, es macht Spaß und geht schnell.

== 75
# Every cutting set green to green; Dan seals them with wax and tells that Gran grew up in Hochwiese: her trees came from these trees, and now they come back. Done by late afternoon (time 11).
Du schiebst jedes Reis so lange, bis die grünen Ränder genau aufeinanderliegen. Dann bindest du sie fest, so fest wie einen Schuh. Dan streicht Wachs darüber, damit kein Regen hineinkommt.

Beim siebten Stämmchen nickt Dan. „Du machst das wie deine Oma“, sagt er.

Du staunst. „Oma hat hier gewohnt?“

„Sie ist hier aufgewachsen“, sagt Dan. „Als Kinder haben wir hier zusammen Äpfel gepflückt. Ihre Bäume kommen von unseren. Und jetzt kommen unsere von ihren.“

Am späten Nachmittag steht die Reihe fertig da: zwölf Stämmchen mit weißem Bast und glänzendem Wachs.
> 80 ? flag root | Geh mit Dan zum alten Baum, bevor es dunkel wird.
> 111 ? no root | Geh mit Cleo zum Abendessen, die Reihe ist fertig.

== 76
# Binding fast: the row is done quickly, by late afternoon (time 11); once Dan holds a stem to the light and grumbles that his eyes are old; some joints may not take.
Du bindest schnell und fest. Dan schneidet, du bindest, Dan streicht Wachs darüber. Es geht flott voran.

Nur einmal hält Dan ein Stämmchen ins Licht und brummt etwas in seinen Bart. Dann schüttelt er den Kopf und macht weiter. „Meine Augen sind alt“, sagt er. „Ich seh das nicht mehr so genau.“

Am späten Nachmittag steht die Reihe fertig da: zwölf Stämmchen mit weißem Bast. Pip schnüffelt an jedem einzelnen, als wollte er nachzählen.
> 80 ? flag root | Geh mit Dan zum alten Baum, bevor es dunkel wird.
> 111 ? no root | Geh mit Cleo zum Abendessen, die Reihe ist fertig.

== 77
# The children learn green to green as a chant; the boy rebinds his cutting the right way up; done by evening (time 12). The chalked sort names come only from Gran's note in 71.
Du nimmst das erste Kind an der Hand und zeigst es ihm. Die grüne Schicht, ganz dünn unter der Rinde. „Grün an Grün“, sagst du.

Bald sagen es alle. Dann singen sie es: „Grün an Grün, sonst wird nichts blühn!“ Dan lacht so, dass sein Bart wackelt.

Der Junge bindet sein Reis noch einmal, diesmal richtig herum.

Am Abend stehen zwölf Stämmchen mit Bast und Wachs in der Reihe. Und allen geht das Lied nicht mehr aus dem Kopf.
> 80 ? flag root | Geh mit allen zum alten Baum, bevor es dunkel wird.
> 111 ? no root | Geh mit Cleo zum Abendessen, die Reihe ist fertig.

== 78
# Everyone binds as they like: fast and funny, Pip gets wrapped in bast like a parcel; some cuttings sit crooked and Dan sighs once; the reader can still teach green to green and have all rebind (time).
Alle binden los. Bast fliegt, Wachs tropft, alle reden durcheinander. Ein Mädchen wickelt Pip in einen langen Streifen Bast, wie ein Paket. Pip lässt es sich gefallen, aber er schaut beleidigt.

Manche Reiser sitzen schief. Ein paar Knoten sind locker. Aber alle lachen, und nach einer Stunde ist die Reihe fertig.

Dan geht die Reihe entlang und sagt nichts. Nur bei einem Stämmchen seufzt er leise.
> 80 ? flag root | Geh mit allen zum alten Baum, bevor es dunkel wird.
> 111 ? no root | Geh mit Cleo zum Abendessen, die Reihe ist fertig.
> 77 ! flag green, time +1 | Zeig den Kindern jetzt Grün an Grün, dann binden alle noch einmal neu.

== 79
# Grafting at dusk: Cleo holds Dan's old flickering lamp; the cuts are hard to see; the lantern shows green to green, without it the reader feels the edges (slow), or binds fast before it is dark.
Dan holt Messer, Bast und Wachs. Cleo bringt seine alte Öllampe. Sie flackert und macht mehr Schatten als Licht. „Das Messer bleibt bei mir“, sagt Dan. „Du hältst, und du bindest.“

Er schneidet das erste Stämmchen schräg an, dann das erste Reis. Du legst die Schnitte aufeinander. Ob Grün an Grün liegt, siehst du in diesem Licht kaum.
> 81 ? has lantern ! flag green | Halte deine Laterne nah heran und schieb, bis Grün an Grün liegt.
> 81 ? lacks lantern ! flag green, time +1 | Fühl mit den Fingern, bis die Ränder genau aufeinanderliegen, auch wenn es dauert.
> 82 | Bind schnell, bevor es ganz dunkel ist.

== 81
# Done green to green by the light at hand; Dan is pleased and tells that Gran grew up in Hochwiese.
Reis für Reis schiebst du, bis die Ränder genau aufeinanderliegen. Dann bindest du fest, und Dan streicht Wachs darüber.

„Du machst das wie deine Oma“, sagt Dan leise. „Sie ist hier aufgewachsen, weißt du. Als Kinder haben wir hier zusammen Äpfel gepflückt. Ihre Bäume kommen von unseren.“

Als das letzte Stämmchen fertig ist, stehen schon die Sterne am Himmel.
> 80 ? flag root | Geh mit Dan und Cleo zum alten Baum.
> 111 ? no root | Geh mit Cleo zum Abendessen, die Reihe ist fertig.

== 82
# Bound fast in the dark: done before night, but nobody could see the green; Dan says nothing.
Du bindest, so schnell du kannst. Dan schneidet und streicht Wachs darüber. Cleo hält die Lampe, bis ihr die Arme lahm werden.

Als das letzte Stämmchen fertig ist, ist es ganz dunkel. Ob alles richtig sitzt, sieht keiner mehr. Dan sagt nichts. Er wischt nur sein Messer ab.

Pip gähnt so laut, dass Cleo lachen muss.
> 80 ? flag root | Geh mit Dan und Cleo zum alten Baum.
> 111 ? no root | Geh mit Cleo zum Abendessen, die Reihe ist fertig.

== 80
# At the oldest tree: Dan grafts a spare piece left over from the twelve cuttings onto the shoot Pip found. In the dark (from 81 or 82: time 12 or 13, never with the children) Cleo holds the lamp up; from 77 (time 12, children, still light) and from 75, 76, 78 (time 11) there is no lamp line.
? time >= 12 and no kids | Cleo hält die Lampe hoch.

Dan hat noch ein Reststück von einem Reis übrig. Das setzt er auf den grünen Trieb am alten Baum. Du hältst, und du bindest. Pip schaut zu, als müsste er aufpassen.

„So“, sagt Dan und klopft auf die alte Rinde. „Jetzt hast du wieder etwas zu tun, alter Freund.“

Er meint den Baum. Aber Pip wedelt trotzdem.
> 111 | Geh mit Dan und Cleo zum Abendessen.

== 83
# Night falls clear and still, and it gets icy cold: Dan warns that frost comes tonight and fresh cuts cannot take it; blanket, straw, a lantern watch, or sleep and hope (the warned risk). Reached only from 111, so the time is already 12 or 13.
Es ist dunkel geworden. Der Himmel ist klar, und die Sterne funkeln. Kein Lüftchen regt sich, und es wird eisig kalt.

Dan hebt die Nase wie Pip. „Klare Nacht, kalte Nacht“, sagt er. „Heute Nacht kommt Frost, genau wie vor einer Woche. Frische Schnitte vertragen das nicht.“

Cleo reibt sich die Arme. „In der Scheune ist Stroh“, sagt sie. „Aber das ist viel zu schleppen.“
? pip >= 2 | Pip lehnt sich an dein Bein. Er ist müde, aber er bleibt bei dir.
? pip <= 1 | Pip gähnt und trottet zur warmen Küche hinüber.
sign: Heute Nacht kommt Frost
> 84 ? has blanket | Leg deine Decke über die frischen Schnitte.
> 85 | Schlepp mit Cleo Stroh aus der Scheune, auch wenn es lange dauert.
> 86 ? has lantern | Halte mit deiner Laterne Wache und weck alle, wenn es friert.
> 87 | Geh schlafen und hoff, dass Dan sich irrt.

== 84
# The blanket covers half the row and Cleo brings old sacks for the rest; the grafts are safe from frost.
Du breitest deine Decke über die Reihe. Sie reicht für die Hälfte. Cleo bringt alte Kartoffelsäcke für den Rest. Zusammen steckt ihr alles mit Stöcken fest, damit nichts verrutscht.

Die Reihe sieht jetzt aus wie eine lange Raupe, die schläft.

Dann zeigt Cleo auf das Gartentor.
> 88 | Geh mit Cleo zum Gartentor.

== 85
# Carrying straw takes an hour (time +1, at most to 13, night), but every stem gets a thick straw hat; safe from frost.
? time <= 12 ! time +1
Ihr schleppt Stroh, einen Armvoll nach dem anderen. Die Scheune ist weit, und das Stroh piekst. Nach einer Stunde trägt jedes Stämmchen einen dicken Strohhut.

Cleo lacht. „Die sehen aus wie zwölf kleine Vogelscheuchen.“
? pip >= 2 | Pip trägt auch ein Büschel Stroh im Maul. Er lässt es irgendwo fallen, aber er hilft.

Dann zeigt Cleo auf das Gartentor.
> 88 | Geh mit Cleo zum Gartentor.

== 86
# The lantern watch: at midnight the grass turns white with frost; the big bell at the well calls the village.
! time =13
Du setzt dich mit deiner Laterne an den Rand des Gartens. Dan bringt dir eine zweite Jacke. Die Sterne funkeln, und es wird kälter und kälter.
? pip >= 2 | Pip rollt sich auf deinen Füßen zusammen. So bleiben sie warm.

Um Mitternacht glitzert das Gras plötzlich weiß. Raureif! Der Frost kommt.

Am Brunnen hängt eine große Glocke. Damit ruft man das Dorf, wenn es brennt oder hagelt.
> 89 | Läute die Glocke am Brunnen, dann wacht das ganze Dorf auf.

== 87 end mixed: Der Frost in der Nacht
# Mixed ending: the reader sleeps; the frost blackens the fresh cuts; in early summer four of twelve have leaves; Gran: four more than before.
Du schläfst tief in Cleos Haus, unter einer dicken Decke. Draußen wird es still und kalt.

Am Morgen ist das ganze Gras weiß. Die frischen Schnitte an den Stämmchen sind dunkel geworden. Dan geht die Reihe entlang und sagt lange nichts.

Im Frühsommer schreibt Cleo dir einen Brief. Vier Stämmchen haben Blätter bekommen. Vier von zwölf.

„Dan sagt, Frost ist der schlimmste Gast im Garten“, schreibt sie. „Nächstes Jahr decken wir sie zu. Kommst du wieder?“

Oma faltet den Brief zusammen und lächelt. „Vier alte Bäume leben wieder“, sagt sie. „Vier mehr als vorher.“

== 88
# The garden gate has no latch and goats sometimes get out at night (young bark is like cake to them): rope, the heavy cart (time), Pip on guard (trust), or nothing.
Das Gartentor hängt schief. Der Riegel ist abgebrochen. Drüben im Stall meckern die Ziegen.

„Manchmal kommen sie nachts trotzdem raus“, sagt Cleo. „Und junge Rinde ist für Ziegen wie Kuchen.“
? pip >= 2 | Pip setzt sich vor das Tor, als wüsste er, worum es geht.
> 90 ? has rope | Bind das Tor mit deinem Seil fest zu.
> 90 ! time +1 | Schieb mit Cleo den schweren Handkarren vor das Tor, auch wenn das dauert.
> 91 ? pip >= 2 | Bitte Pip, die Nacht über am Tor zu wachen.
> 92 | Lass das Tor, wie es ist, die Ziegen sind ja im Stall.

== 89
# The bell wakes Hochwiese: everyone brings blankets, sacks and tablecloths; small smoky fires between the rows; Dan tells stories till dawn.
Bim, bam, bim! Fenster gehen auf, Türen schlagen. Bald steht das ganze Dorf im Obstgarten, im Nachthemd und mit Mänteln darüber.

„Frost!“, rufst du und zeigst auf das weiße Gras. Mehr musst du nicht sagen.

Alle bringen, was sie haben: Decken, Säcke, Tischtücher. Ein Mann mit Mehl im Bart deckt ein Stämmchen mit seiner Schürze zu. Neben der Reihe machen sie kleine Feuer, die mehr rauchen als brennen. Der Rauch liegt wie eine warme Decke über dem Garten.

Dan erzählt Geschichten, bis es hell wird.
> 110 | Bleib wach bis zum Morgen und hör Dan zu.

== 90
# Morning after the frost with the gate shut: the row is safe under its covers and two goats stand outside looking offended.
! time =14
Am Morgen ist das Gras weiß vom Raureif. Aber unter ihren Hüllen sind alle Stämmchen heil. Das Tor ist noch zu. Draußen stehen zwei Ziegen und schauen beleidigt.
? flag kids | Alle Kinder kommen gerannt, um nachzusehen.

Dan geht die Reihe entlang, Stämmchen für Stämmchen. Dann klopft er dir auf die Schulter. „Jetzt müssen wir nur noch warten“, sagt er.
> 107 | Hilf Dan, die Hüllen von den Stämmchen zu nehmen.

== 91
# Pip guards the gate all night in a straw nest, and the reader sleeps right beside him under Dan's old coat (the blanket may be on the row, so the coat serves every way); Dan looks in on them twice in the night; one bleat, one deep bark; at dawn two goats stand outside, offended. Time 13 here raises 12 or keeps 13 (88 is never later than 13).
! time =13
Pip legt sich quer vor das Tor. Cleo bringt Stroh, und du baust ihm ein warmes Nest. Dan bringt einen alten Mantel für euch beide. Dann schläfst du gleich daneben im Stroh. Dan schaut in der Nacht zweimal nach euch.

In der Nacht weckt dich einmal ein Meckern, dann ein kurzes, tiefes Bellen. Danach ist es still.

Am Morgen liegt Pip immer noch vor dem Tor, den Kopf auf den Pfoten. Draußen stehen zwei Ziegen und schauen beleidigt. Im Garten ist jedes Stämmchen heil.

Dan krault Pip hinter den Ohren. „So einen Wächter hatten wir lange nicht“, sagt er.
> 108 | Sag Cleo und Dan auf Wiedersehen, Pip hat sich eine Belohnung verdient.

== 92
# With the gate open two goats get in at night and nibble three stems before the reader and Cleo chase them out; Dan waxes the bitten ones again.
! time =13
! flag goats
Mitten in der Nacht weckt dich ein Meckern. Du rennst hinaus. Zwei Ziegen stehen im Garten und knabbern an den Stämmchen. Cleo und du, ihr jagt sie hinaus.

Am Morgen zählt Dan nach. An drei Stämmchen fehlt ein Stück Rinde, gleich unter dem Reis. Er streicht noch einmal Wachs darüber. „Vielleicht schaffen sie es trotzdem“, sagt er.

Dann sagt er nur noch: „Ziegen.“ Und schüttelt den Kopf.
> 109 | Hilf Dan noch, das Tor zu flicken, dann sag auf Wiedersehen.

== 93 end good: Zwölf von zwölf
# Good ending (the best craft): fresh moss (2 or more), every cutting green to green, the row covered and the gate shut, without the children: all twelve take, and Dan says why in the letter (moss, green to green, a cover on the frost night: blanket and sacks or straw, both called „Hüllen“ in 90 and 107, and the shut gate); Pip's root (if found) takes too; Gran wants to go and see.
Im Frühsommer kommt ein Brief aus Hochwiese. Cleo hat ein Bild gemalt: zwölf Stämmchen, und an jedem ein grünes Blatt.

„Alle zwölf sind angewachsen!“, schreibt sie. „Dan sagt: Frisches Moos, Grün an Grün, eine Hülle in der Frostnacht und ein Tor, das zu ist. Das hat er seit fünfzig Jahren nicht gesehen.“
? flag root | „Und am alten Baum wächst dein Reis auch!“

Oma liest den Brief zweimal. Dann putzt sie sich die Nase, ziemlich lange. „Im Herbst gehen wir hin“, sagt sie. „Knie hin oder her. Ich will sehen, wie meine alten Sorten wieder wachsen, da, wo ich als Kind Äpfel gepflückt habe.“

Pip liegt unter dem Tisch und wedelt so fest, dass es auf dem Boden klopft.

== 94 end good: Der alte Baum
# Good ending (what Pip did): the shoot Pip found on the oldest tree has taken: the old tree lives on with a cutting from Gran's tree; Gran sat under it as a child. Reached with the root when the row was not perfect: green to green but tired moss (1), or not green to green.
Im Frühsommer kommt ein Brief aus Hochwiese, und darin liegt ein kleines grünes Blatt.

„Das ist vom alten Baum“, schreibt Cleo. „Der Trieb, den Pip gefunden hat, ist angewachsen. Der älteste Baum im Dorf lebt weiter, mit einem Reis von deiner Oma.“
? flag green | „In der Reihe sind nicht alle angewachsen“, schreibt sie weiter. „Ein paar waren wohl zu müde von der langen Reise.“
? no green | „In der Reihe sind nicht alle angewachsen, aber die meisten“, schreibt sie weiter.

Oma hält das Blatt gegen das Licht. „Unter diesem Baum hab ich als Kind gesessen“, sagt sie leise.

Pip bekommt an diesem Abend die doppelte Portion. Er weiß genau, wofür.

== 95 end good: Ein Garten voller Kinder
# Good ending (who helped): the children grafted green to green; with fresh moss (2 or more) eleven of twelve take, with tired moss (1) nine; each child waters a tree and they still sing the song; Pip's root named if found.
Im Frühsommer kommt ein dicker Brief aus Hochwiese. Darin sind sieben Zettel, von sieben Kindern.

„Mein Baum hat drei Blätter!“, steht auf dem ersten. „Meiner hat vier!“, steht auf dem zweiten. Auf dem letzten ist ein Bild: ein Stämmchen, richtig herum gebunden.
? moss >= 2 | Cleo schreibt: „Elf von zwölf sind angewachsen!“
? moss <= 1 | Cleo schreibt: „Neun von zwölf sind angewachsen. Ein paar waren wohl zu müde von der langen Reise.“

„Jedes Kind gießt jetzt seinen eigenen Baum“, schreibt sie. „Und alle singen immer noch das Lied. Dan hält sich die Ohren zu, aber er lacht.“
? flag root | „Und am alten Baum wächst dein Reis auch!“

Oma hängt die Zettel an den Küchenschrank. Da hängen sie den ganzen Sommer.

== 96 end good: Die Nacht der Laternen
# Good ending (helping the whole village): since the frost night a lantern hangs at the well and someone keeps watch on every clear night; how many grafts take reads green and the moss (eleven of twelve, with Dan's dry reason that one just would not, only with green and moss 2 or more; else nine); Pip's root named if found.
Im Frühsommer kommt ein Brief aus Hochwiese.

„Seit der Frostnacht hängt bei uns eine Laterne am Brunnen“, schreibt Cleo. „In jeder klaren Nacht hält jemand Wache. Das machen jetzt alle so, sogar Dan.“
? flag green and moss >= 2 | „Und die Bäume? Elf von zwölf sind angewachsen! Einer wollte einfach nicht, sagt Dan. Das gibt es.“
? flag green and moss <= 1 | „Und die Bäume? Neun von zwölf sind angewachsen. Ein paar waren wohl zu müde von der langen Reise.“
? no green | „Und die Bäume? Neun von zwölf sind angewachsen. Dan sagt, nächstes Mal Grün an Grün, dann alle.“
? flag root | „Und am alten Baum, wo Pip gegraben hat, wächst das Reis auch!“

Oma nickt langsam. „Das haben wir früher auch so gemacht“, sagt sie. „Und Dan ist dabei jedes Mal eingeschlafen.“

== 97 end good: Neun von zwölf
# Good ending (a good start): nine of twelve take; the cause shows (goats, then Dan's new latch from 109 keeps them out; green not quite to green; or tired cuttings); Pip's root named if found (only on the goat way, 116); Gran thinks of apple sauce.
Im Frühsommer kommt ein Brief aus Hochwiese. „Neun von zwölf sind angewachsen!“, schreibt Cleo. „Neun Bäume mit den alten Sorten. Dan sagt, das ist ein guter Anfang.“
? flag goats | „Drei hatten die Ziegen angeknabbert“, schreibt sie. „Dan sagt, an seinem neuen Riegel kommt keine Ziege mehr vorbei.“
? no goats and no green | „Bei ein paar lag Grün nicht ganz an Grün“, schreibt sie. „Dan sagt, das lernt jeder einmal.“
? no goats and flag green | „Ein paar waren wohl zu müde von der langen Reise“, schreibt sie.
? flag root | „Aber am alten Baum, wo Pip gegraben hat, wächst das Reis!“

Oma liest den Brief und lächelt. „Neun“, sagt sie. „Weißt du, wie viel Apfelmus das einmal wird?“

Pip leckt sich die Schnauze. Bei dem Wort Apfelmus hört er immer gut zu.

== 98 end good: Pips Nachtwache
# Good ending (what Pip did): the children now call it Pip's gate and the goats still keep away; how many grafts take reads green and the moss (eleven of twelve, one just would not, only with green and moss 2 or more; else nine); Pip's root named if found.
Im Frühsommer kommt ein Brief aus Hochwiese. Darin liegt eine Zeichnung: ein alter Hund vor einem Tor, und hinter dem Tor lauter kleine Bäume.

„Die Kinder sagen jetzt Pips Tor dazu“, schreibt Cleo. „Und die Ziegen machen immer noch einen Bogen darum.“
? flag green and moss >= 2 | „Elf von zwölf sind angewachsen. Einer wollte einfach nicht. Dan ist trotzdem sehr stolz auf euch zwei.“
? flag green and moss <= 1 | „Neun Bäume sind angewachsen. Ein paar waren wohl zu müde von der langen Reise.“
? no green | „Neun Bäume sind angewachsen. Dan sagt, nächstes Mal Grün an Grün, dann alle.“
? flag root | „Und am alten Baum, den Pip gefunden hat, wächst das Reis auch!“

Oma zeigt Pip die Zeichnung. Pip schnuppert daran und gähnt. Er weiß ja, wie er aussieht.

== 71
# Gran's note under the lid names the old kinds (invented names) and asks Dan to put one by the well where it stood; Dan reads it out and smiles; Cleo chalks the names. Sets note: Gran asks after the tree at the well in 114 to 117.
! flag note
Unter dem Deckel klebt ein Zettel. Darauf steht in Omas krakeliger Schrift: „Für Dan.“ Darunter stehen Namen. Bienenwinkel. Winterlaterne. Kleiner Sauertopf. Und noch neun andere.

„Das sind die Sorten“, sagt Dan. „Jedes Reis eine.“ Er liest weiter und lächelt. „Hier steht: Den Bienenwinkel bitte an den Brunnen. Da hat er früher gestanden.“

Dan schüttelt den Kopf. „Deine Oma vergisst nichts.“

Cleo holt Kreide und schreibt an jedes Stämmchen einen Namen.
> 73 ? time <= 11 | Fang mit Dan allein an, langsam, er erklärt dir jeden Schnitt.
> 74 ? time <= 11 | Hol die Kinder aus dem Dorf dazu: schneller, aber wilder.
> 79 ? time >= 12 | Fang mit Dan gleich an, im letzten Licht.

== 111
# Supper at Cleo's house in the evening (time raised to 12 if it was 11): soup, Dan comes too, Pip under the table; if the reader mended the channel (103), Cleo tells Dan and he is glad; Cleo's father looks at the very clear sky and says it was just as clear a week ago (the frost warning before the night).
? time <= 11 ! time =12
Bei Cleo gibt es Kartoffelsuppe mit Speck. Dan kommt auch und setzt sich ans Fenster. Pip liegt unter dem Tisch, und irgendwie fallen dauernd Brotstücke hinunter.
? flag channel | Cleo erzählt Dan von der Wasserrinne. „Ihr habt das Brett zurückgeschoben?“, fragt er. „Dann bekommt der Garten endlich wieder Wasser.“

Cleos Vater schaut hinaus. Über dem Horn stehen schon die Sterne. Kein Wölkchen ist zu sehen. „So klar war es vor einer Woche auch“, sagt er leise.

Dan legt den Löffel hin. Alle sind auf einmal still.
> 83 | Geh nach dem Essen mit Dan noch einmal hinaus in den Garten.

== 112
# The people on the square greet the reader; the baker Anna gives pretzels to the reader and Pip and shows the big bell at the well, rung for fire, hail or frost; Pip's root (67) is offered here too.
Die Leute kommen näher. Eine Frau mit weißer Schürze drückt dir eine warme Brezel in die Hand. „Ich bin Anna, die Bäckerin“, sagt sie. „Und eine für den Hund.“ Pip schluckt seine Brezel fast in einem Stück hinunter.

Anna zeigt auf den Brunnen. Dort hängt eine große Glocke an einem Holzgestell. „Die läuten wir, wenn es brennt oder hagelt“, sagt sie. „Oder wenn Frost kommt. Aber vor einer Woche hat ihn keiner bemerkt.“

Ein paar Ziegen umkreisen dich und schnuppern an deinem Rucksack.
> 68 ? time <= 11 | Bring die Dose gleich zu Dan.
> 69 ? time >= 12 | Bring die Dose gleich zu Dan.
> 65 | Mach erst das Moos am Brunnen nass, wo die Ziegen herumlaufen.
> 67 ? pip >= 2 | Lauf Pip nach, er schnüffelt am dicksten alten Baum.

== 113
# Gran's bell: the white goat trots after the sound, away from the tin, while the reader helps Cleo in the vegetable garden; then on to Dan, or after Pip to the old tree (67) if his trust is 2 or more and the root is not yet found.
Du holst Omas Glocke aus der Tasche und läutest. Bim, bim, bim. Die weiße Ziege hebt den Kopf. Dann trabt sie hinter dem Klang her, weg vom Brunnen.

Du läutest weiter und gehst langsam zum Gemüsegarten. Jetzt kommt auch die braune Ziege, und beide laufen dir nach wie Küken. Cleo lacht so, dass sie sich setzen muss.

„So eine Glocke brauch ich auch“, sagt sie.

Die Dose steht noch auf dem Brunnenrand. Das Moos darin ist nass und die Reiser sind grün.
> 68 ? time <= 11 | Bring die Dose zu Dan.
> 69 ? time >= 12 | Bring die Dose zu Dan.
> 67 ? pip >= 2 and no root | Lauf Pip nach, er schnüffelt am dicksten alten Baum.

== 121
# The careful way at the well: the reader shuts the tin, puts it in the pack and helps Cleo in the vegetable garden; the white goat gets nothing; then on to Dan, or after Pip to the old tree (67) if his trust is 2 or more and the root is not yet found.
Du drückst den Deckel fest zu und steckst die Dose in den Rucksack. Die weiße Ziege kommt zu spät. Sie schnuppert an den Rucksackriemen und meckert enttäuscht.

Dann rennst du mit dem Rucksack zu Cleo. Zu zweit treibt ihr die braune Ziege aus dem Gemüsegarten. Cleo lacht und wischt sich die Hände an der Hose ab. „Danke“, sagt sie.

Im Rucksack ist das Moos nass, und die Reiser sind grün.
> 68 ? time <= 11 | Bring die Dose zu Dan.
> 69 ? time >= 12 | Bring die Dose zu Dan.
> 67 ? pip >= 2 and no root | Lauf Pip nach, er schnüffelt am dicksten alten Baum.

== 107
# Farewell in the morning with the gate shut: Dan gives a little wooden apple he carved; give Cleo Gran's bell, or promise to come back in autumn.
Mit Dan nimmst du die Hüllen von den Stämmchen. Darunter glänzt das Wachs in der Sonne.

Dann ist es Zeit für den Abschied. Dan gibt dir einen kleinen Apfel aus Holz, den er selbst geschnitzt hat. „Für deine Oma“, sagt er.

Cleo bringt dich bis zum Dorfrand. Sie scharrt mit dem Fuß und schaut auf ihre Schuhe.
> 114 ? flag bell | Schenk Cleo Omas Glocke, damit sie ihre Ziegen rufen kann.
> 114 | Versprich Cleo, dass du im Herbst wiederkommst.

== 108
# Farewell after Pip's night watch: the children all want to stroke the hero; Dan gives Pip a sausage; Pip is tired and proud on the way up.
! time =14
Als die Kinder hören, was Pip getan hat, wollen ihn alle streicheln. Pip lässt sich kraulen, bis er umkippt und alle viere in die Luft streckt.

Dan bringt eine Wurst und hält sie Pip hin. „Für den Wächter“, sagt er feierlich. Pip nimmt sie ganz vorsichtig, als wüsste er, dass das eine Ehre ist.

Cleo bringt euch bis zum Dorfrand. Auf dem Weg nach oben bleibt Pip immer wieder stehen. Er ist sehr müde und sehr stolz.
> 115 | Geh mit Pip über den Pass nach Hause.

== 109
# Mending the gate with Dan after the goat night; Dan is not cross, he wanted to mend it for ten years; Cleo promises to watch the bitten stems.
! time =14
Dan holt Hammer, Nägel und ein neues Brett. Du hältst, Dan hämmert. Bald hat das Tor einen neuen Riegel, dick wie ein Arm.

„Das Tor wollte ich schon seit zehn Jahren flicken“, sagt Dan. „Jetzt hab ich endlich einen Grund.“

Cleo verspricht, jeden Tag nach den angeknabberten Stämmchen zu schauen. Dann bringt sie dich bis zum Dorfrand.
> 116 | Geh mit Pip über den Pass nach Hause.

== 110
# The morning after the lantern night: the frost melts in the sun, every graft is safe under the village's blankets; breakfast in the orchard; Dan hangs the reader's lantern at the well, to stay there for the next frost night.
! time =14
! drop lantern
Als die Sonne aufgeht, glitzert der ganze Garten. Dann schmilzt der Raureif, und unter den Decken und Tischtüchern ist jedes Stämmchen heil.

Anna, die Bäckerin, bringt einen Korb mit Brezeln. Alle frühstücken mitten im Obstgarten, müde und froh. Pip geht von einem zum anderen und sammelt Brezelstücke.

Dan nimmt deine Laterne und hängt sie an den Brunnen. „Die bleibt jetzt hier, für die nächste Frostnacht“, sagt er. „Wenn du sie wiederhaben willst, musst du sie holen kommen.“
> 117 | Sag allen auf Wiedersehen und geh mit Pip nach Hause.

== 114
# Home in Gran's kitchen: the reader tells all (green to green, the children's song or the children's bast, the old tree, Gran's note, each if it happened); then a few weeks of waiting. The router: children and green to green go to 95; without the children, green to green with fresh moss (2 or more) goes to 93, with or without the root; otherwise the root goes to 94 and the rest to 97. The sheet's time is set to 15, „Wieder zu Hause“ (the way home takes more than a day, so the word names no day).
! time =15
Oma wartet am Gartentor. In der Küche erzählst du alles, vom Pass, von Cleo und von Dan. Oma hält den Holzapfel in beiden Händen.
? flag green | Du zeigst ihr mit zwei Zweigen, wie Grün an Grün liegt. Sie nickt. „Genau so“, sagt sie.
? flag kids and flag green | Du singst ihr das Lied der Kinder vor. Oma lacht und singt beim zweiten Mal mit.
? flag kids and no green | Du erzählst, wie ein Mädchen Pip in Bast gewickelt hat, wie ein Paket. Oma muss sehr lachen.
? flag root | Du erzählst vom alten Baum und von Pips Fund. Oma wird ganz still.
? flag note | „Und der Bienenwinkel?“, fragt Oma. „Dan pflanzt ihn an den Brunnen“, sagst du. Sie lächelt zufrieden.

Dann heißt es warten. Ein paar Wochen lang.
> 95 ? flag kids and flag green | Warte auf den Brief aus Hochwiese.
> 94 ? flag kids and no green and flag root | Warte auf den Brief aus Hochwiese.
> 97 ? flag kids and no green and no root | Warte auf den Brief aus Hochwiese.
> 93 ? no kids and flag green and moss >= 2 | Warte auf den Brief aus Hochwiese.
> 94 ? no kids and flag green and moss <= 1 and flag root | Warte auf den Brief aus Hochwiese.
> 97 ? no kids and flag green and moss <= 1 and no root | Warte auf den Brief aus Hochwiese.
> 94 ? no kids and no green and flag root | Warte auf den Brief aus Hochwiese.
> 97 ? no kids and no green and no root | Warte auf den Brief aus Hochwiese.

== 115
# Home in Gran's kitchen: the reader tells of Pip's night watch; Gran asks after the tree at the well if the note was read; Gran gives Pip the best spot by the stove; a few weeks of waiting. Time 15, „Wieder zu Hause“.
! time =15
Oma wartet am Gartentor. Pip läuft zu ihr und drückt den Kopf an ihr Knie.

In der Küche erzählst du alles. Als du von Pips Nachtwache erzählst, schaut Oma ihn lange an. „Du alter Wächter“, sagt sie. „Das hast du bei den Schafen gelernt.“
? flag note | „Und der Bienenwinkel?“, fragt Oma. „Dan pflanzt ihn an den Brunnen“, sagst du. Sie lächelt zufrieden.

Pip bekommt den besten Platz am Ofen. Dann heißt es warten. Ein paar Wochen lang.
> 98 | Warte auf den Brief aus Hochwiese.

== 116
# Home in Gran's kitchen: the reader tells of the goat night; Gran laughs and tells of a goat that once ate her washing; she asks after the tree at the well if the note was read; a few weeks of waiting. Time 15, „Wieder zu Hause“.
! time =15
Oma wartet am Gartentor. In der Küche erzählst du alles, auch von den Ziegen in der Nacht.

Oma lacht. „Ziegen!“, sagt sie. „Als ich so alt war wie du, hat mir eine Ziege die ganze Wäsche von der Leine gefressen. Auch die Socken.“
? flag note | „Und der Bienenwinkel?“, fragt Oma. „Dan pflanzt ihn an den Brunnen“, sagst du. Sie lächelt zufrieden.

Dann wird sie wieder ernst. „Drei angeknabbert. Mal sehen, ob sie es schaffen.“ Jetzt heißt es warten. Ein paar Wochen lang.
> 97 | Warte auf den Brief aus Hochwiese.

== 117
# Home in Gran's kitchen: the reader tells of the bell and the night of the whole village; Gran remembers ringing that bell as a girl; she asks after the tree at the well if the note was read; a few weeks of waiting. Time 15, „Wieder zu Hause“.
! time =15
Oma wartet am Gartentor. In der Küche erzählst du von der Glocke am Brunnen. Und von der Nacht, in der das ganze Dorf gewacht hat.

Oma legt ihre Hand auf deine. „Die Glocke“, sagt sie. „Die hab ich als Mädchen auch einmal geläutet. Bei Hagel.“ Sie lächelt. „Und deine Laterne hängt jetzt da.“
? flag note | „Und der Bienenwinkel?“, fragt Oma. „Dan pflanzt ihn an den Brunnen“, sagst du. „Gleich neben deine Laterne.“ Sie lächelt zufrieden.

Dann heißt es warten. Ein paar Wochen lang.
> 96 | Warte auf den Brief aus Hochwiese.
