# Über den Pass. Probe für den Entwurf G28: Kapitel 1 und der Anfang von Kapitel 2.
# Format: siehe ../format.md. Diese Datei ist die erste Sprache; die englische ist neu geschrieben.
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
count time 1..12 start 1 shown Zeit: Tag 1, früh | Tag 1, vormittags | Tag 1, mittags | Tag 1, nachmittags | Tag 1, abends | Tag 1, spätabends | Tag 1, nachts | Tag 2, früh | Tag 2, vormittags | Tag 2, mittags | Tag 2, nachmittags | Tag 2, abends
count moss 0..3 start 3 clamp shown Moos: trocken | fast trocken | feucht | nass
count pip 0..5 start 1 clamp hidden
flag advice
flag jorin
flag ama
flag kind
flag stick
flag echo
flag crystal
flag seen
flag early
flag pipway
flag cairn
chapter 1: Das Tal
chapter 2: Der Pass

== 1 chapter 1
In der Nacht hat es gefroren. Am Morgen steht ein Bote aus Hochwiese in Omas Küche. „Der Frost hat unsere Apfelbäume erwischt“, sagt er. „Die alten Sorten sind hin.“

Oma holt eine Blechdose vom Regal. Darin liegen dünne Zweige in nassem Moos. „Reiser von unseren alten Bäumen“, sagt sie. „In Hochwiese setzt man sie auf junge Stämme. Dann wachsen die alten Sorten weiter. Die Reiser halten drei Tage, wenn das Moos nass bleibt.“

Der Bote hat sich den Fuß vertreten, und Omas Knie ist zu schlecht für den Pass. Sie sieht dich an. „Du kennst den Weg zur Hütte. Und Pip kennt dich.“

Unter dem Tisch hebt Pip den Kopf. Er ist Omas alter Hund, und er wedelt schon.
> 2 | Frag Oma nach den Wegen über den Berg.
> 3 | Sag, dass du den Weg kennst, und geh packen.

== 2
Oma breitet ihre alte Karte auf dem Tisch aus. „Bis zur Sattelhütte gibt es drei Wege“, sagt sie.

„Die Flussstraße ist lang, aber freundlich. Du triffst Leute, und Ama bringt dich mit ihrer Fähre über den Fluss.

Der Schluchtweg ist kurz. Aber heute Nacht hat es geregnet. Die Bretter der Brücke sind sicher nass, und eines ist morsch.

Der alte Stollen geht mitten durch den Berg. Er ist der kürzeste Weg, aber dort ist es stockdunkel. Ohne Licht gehst du da nicht hinein. Und merk dir: Frische Luft kommt immer vom Ausgang.“

Sie faltet die Karte zusammen. „Abends musst du an der Hütte sein. Tamo, die Wirtin, wartet auf dich.“
> 3 | Geh packen.
> 3 ! flag advice | Frag Oma, welchen Weg sie nehmen würde.

== 3
Auf deinem Bett liegen vier Dinge: ein Seil, eine Laterne, ein Laib Brot und eine warme Decke. Die Blechdose mit den Reisern kommt obendrauf.

Du probierst es hin und her. Drei Dinge passen in den Rucksack, das vierte nicht.

? flag advice | Omas Antwort klingt dir noch im Ohr: „Ich? Ich nähme die Flussstraße. Lang ist nicht schlimm.“

Draußen bellt Pip. Er will los. Welches Ding bleibt zu Hause?
> 4 ! take lantern, take bread, take blanket | Das Seil bleibt hier.
> 4 ! take rope, take bread, take blanket | Die Laterne bleibt hier.
> 4 ! take rope, take lantern, take blanket | Das Brot bleibt hier.
> 4 ! take rope, take lantern, take bread | Die Decke bleibt hier.

== 4
? time <= 1 | Oma bringt dich bis zum Gartentor und drückt dich fest. „Halt das Moos nass“, sagt sie.
? time >= 2 | Du bist wieder am Wegweiser. Die Sonne steht schon höher als vorhin.

Am Ende des Dorfes steht der alte Wegweiser. Ein Arm zeigt zum Fluss, einer zur Schlucht, einer zum Stollen im Berg. Hinter allen dreien liegt der Pass. Ganz oben ragt das Horn in den Himmel, spitz wie eine Nase.

? flag advice | Du denkst an Omas Worte: Lang ist nicht schlimm.

Pip setzt sich neben dich und wartet.
> 5 | Nimm die Flussstraße.
> 12 | Nimm den Schluchtweg.
> 19 ? has lantern | Geh zum alten Stollen.

== 5
Die Flussstraße führt durch Wiesen. Der Fluss ist braun und schnell vom Regen. Pip schnuppert an jedem Zaunpfahl.

Hinter einer Biegung hörst du ein Lamm schreien. Es steckt unten am Ufer in einem Brombeerbusch fest, und das Wasser leckt schon an seinen Beinen.

Oben auf dem Weg steht ein alter Schäfer mit einem Stock. Er muss die anderen Schafe zusammenhalten. „Hilfst du mir?“, ruft er. „Ich bin Jorin. Mit meinen alten Knien komm ich da nicht runter.“
> 6 | Hilf ihm.
> 8 | Wink ihm zu und geh weiter.

== 6
Das Ufer ist steil und rutschig. Das Lamm zappelt in den Dornen. Pip legt sich flach ins Gras und winselt leise.

Jorin zeigt mit dem Stock auf eine dicke Wurzel. „Daran kann man sich festhalten“, sagt er. „Aber die Dornen sind gemein.“

Du ziehst die Jacke fester. Wie kommst du hinunter?
> 7 ? has rope | Bind das Seil an die Wurzel und lass dich daran hinunter.
> 7 ! time +1, moss -1 | Kletter ohne Seil hinunter, ganz langsam.

== 7
! flag jorin
Zu zweit zieht ihr das Lamm aus den Dornen. Es blökt empört und rennt zu seiner Mutter. Jorin lacht.

„Danke“, sagt er. „Zu verschenken hab ich nichts. Aber ich bring dir was bei.“ Er steckt zwei Finger in den Mund und pfeift: lang, kurz, lang. Pip spitzt sofort die Ohren. „So rufen wir hier die Hunde. Jeder Hund im Tal kennt das.“

Dann zeigt er hinauf zum Horn. „Und noch was. Trägt das Horn einen Hut aus Wolken, dann bleib vom Grat weg. Dann kommt ein Gewitter.“
> 8 | Geh weiter zur Fähre.
> 8 ! moss =3 | Mach erst das Moos im Bach nass.

== 8
! time +1
Am Fluss liegt die Fähre: ein breites Floß an einem dicken Seil. Leider liegt sie am anderen Ufer. An einem Pfahl hängt eine Glocke, und du läutest.

Eine Frau mit grauem Zopf kommt aus einem Häuschen. Sie zieht die Fähre Hand über Hand herüber. „Ich bin Ama“, sagt sie. „Wer über den Fluss will, zahlt. Geld will ich keins. Ich nehme Brot, oder ein Lied.“

Sie zwinkert dir zu. Pip springt schon auf das Floß.
> 9 ? has bread ! drop bread, flag ama | Gib ihr dein Brot.
> 9 | Sing ihr ein Lied.
> 9 ! flag ama | Biete an, die Fähre selbst zu ziehen. Das ist harte Arbeit.

== 9
Die Fähre schaukelt, und unter den Brettern gurgelt das Wasser. Ama erzählt von ihrer Schwester Tamo. Die führt oben die Sattelhütte.

? flag ama | „Grüß Tamo von mir“, sagt Ama. „Sag ihr: Der Reiher ist wieder da. Dann weiß sie, dass du von mir kommst.“
? flag jorin | Als du von Jorins Lamm erzählst, lacht Ama. „Der alte Jorin! Wenn der pfeift, schauen im Nachbartal die Kühe auf.“

Am anderen Ufer beginnt der Lärchenwald. Ein steiler Pfad führt gerade hinauf. Daneben windet sich ein flacher Weg in vielen Kehren. Pip ist alt, und der steile Pfad ist hart für ihn.
> 10 | Nimm den steilen Pfad.
> 10 ! time +1, moss -1, pip +1 | Nimm den flachen Weg mit den Kehren.

== 10
Im Lärchenwald ist es still. Nur ein Specht klopft irgendwo. Plötzlich springt ein Hase über den Weg. Pip bellt einmal und ist weg, mitten ins Unterholz.

Du rufst. Nichts. Weit weg knacken Zweige.

Pip ist alt. Aber wenn er einen Hasen sieht, vergisst er das.
> 11 ? flag jorin | Pfeif Jorins Ruf: lang, kurz, lang.
> 11 ! time +1, moss -1 | Ruf nach ihm und warte.
> 11 ! pip -1 | Geh weiter. Er findet dich schon.

== 11
Der Wald hört auf. Vor dir liegt eine steile Alm. Oben, in einer Senke zwischen zwei Gipfeln, steht die Sattelhütte. Aus dem Schornstein steigt Rauch.

Pip ist wieder bei dir. Er hechelt und sieht sehr zufrieden aus.

Neben dem Pfad sprudelt eine Quelle aus dem Fels. Das Wasser ist eiskalt und klar.
> 25 | Geh gleich hinauf zur Hütte.
> 25 ! moss =3, time +1, pip +1 | Mach Rast an der Quelle. Pip trinkt, und das Moos wird nass.

== 12
! moss =3
Der Schluchtweg ist schmal. Auf einer Seite fällt der Fels steil ab, und tief unten donnert der Bach. Feine Gischt sprüht dir ins Gesicht. Sie macht sogar das Moos in der Dose wieder nass.

Dann kommt die Brücke. Sie ist nur ein paar Bretter breit, mit einem Seil als Geländer. Die Bretter glänzen vor Nässe. In der Mitte hat eines einen langen Riss.

Du hörst Omas Stimme im Kopf: „Auf nassem Holz rennt man nicht.“

Pip bleibt stehen und sieht dich an.
sign: Auf nassem Holz rennt man nicht
> 14 ? has rope | Bind dich mit dem Seil am Geländer fest und geh hinüber.
> 15 | Kriech auf Händen und Knien hinüber.
> 13 | Renn schnell hinüber, bevor du Angst bekommst.
> 4 ? time <= 1 ! time +1 | Geh zurück zum Wegweiser.

== 13 end bad: Ins Wasser
Du rennst los. Beim dritten Schritt knackt es. Das Brett mit dem Riss bricht, und du rutschst zwischen den Seilen hindurch.

Platsch! Unter der Brücke liegt ein tiefer, ruhiger Tümpel. Das Wasser ist kalt, aber nichts tut weh. Du paddelst ans Ufer und kletterst hinauf zu Pip.

Dann siehst du die Blechdose. Sie schwimmt davon, erst langsam, dann schneller, den Bach hinunter.

Am Abend sitzt du still in Omas Küche. Oma wickelt dich in eine Decke. „Die Dose ist nicht wichtig“, sagt sie. „Du bist wichtig. Im nächsten Frühling schneiden wir neue Reiser.“

== 14
Du knotest das Seil um deinen Bauch und um das Geländer. Pip nimmst du auf den Arm. Er ist schwer und warm und hält ganz still.

Schritt für Schritt gehst du hinüber. Über das Brett mit dem Riss machst du einen großen Schritt. Das Seil würde dich halten, wenn du rutschst. Du rutschst nicht.

Drüben setzt du Pip ab. Er schüttelt sich, als wäre er selbst gelaufen. Das Seil hängt noch am Geländer.
> 16 | Bind das Seil los und nimm es mit.
> 16 ! drop rope, flag kind | Lass das Seil hängen. Es hilft dem Nächsten.

== 15
! time +1
Du kniest dich hin. Das Holz ist kalt und glitschig. Hand um Hand kriechst du los. Über das Brett mit dem Riss tastest du dich ganz am Rand entlang. Es knarrt, aber es hält.

Drüben drehst du dich um. Pip steht noch auf der anderen Seite. Er winselt und trippelt hin und her. Allein traut er sich nicht.
> 16 ! time +1 | Kriech zurück und trag ihn herüber.
> 16 ? has bread ! pip +1 | Lock ihn mit einem Stück Brot.

== 16
Hinter der Brücke stürzt ein Wasserfall in die Schlucht. In der Gischt hüpft ein kleiner dunkler Vogel von Stein zu Stein. Er taucht sogar unter und kommt trocken wieder heraus. Pip staunt genauso wie du.

Neben dem Wasserfall führen alte Stufen in den Fels. Sie sind steil, aber trocken. Oben scheint die Sonne.
> 17 | Steig die Stufen hinauf.
> 17 ! time +1, moss -1, pip +1 | Ruh dich mit Pip in der Sonne aus.

== 17
Oben liegt eine Wiese voller Krokusse, weiß und lila. Der Lärm der Schlucht ist plötzlich weit weg. Von hier siehst du schon die Sattelhütte.

Am Rand der Wiese steht ein alter Unterstand aus Steinen. Die Tür hängt schief. Drinnen ist es dunkel.
> 25 | Geh weiter zur Hütte.
> 18 | Schau in den Unterstand.

== 18
! flag stick
Im Unterstand riecht es nach Heu und kaltem Rauch. An der Wand hängt ein Brett mit einem dünnen Tannenzweig. Daneben hat jemand mit Kreide geschrieben: Zweig hoch, Wetter schön. Zweig runter, Regen kommt.

So einen Wetterzweig hat Oma auch. Er spürt, wie feucht die Luft ist. Heute zeigt er nach oben.

Auf einem Bord liegt ein altes Heft. Darin stehen die Namen von Wanderern, manche sind älter als Oma.
> 25 | Lass alles, wie es ist, und geh zur Hütte.
> 25 | Schreib deinen Namen und Pips Namen ins Heft, dann geh zur Hütte.

== 19
Der Stollen ist ein schwarzes Loch im Berg. Alte Schienen führen hinein. Aus dem Dunkel kommt ein kalter Hauch, der nach Stein und nassem Eisen riecht.

Pip drückt sich an dein Bein. Er mag es hier nicht.

Über dem Eingang ist eine Jahreszahl in den Fels gehauen. Sie ist so alt, dass nicht einmal Oma damals schon geboren war.
> 20 | Mach die Laterne an und geh hinein.
> 20 ! flag echo | Ruf erst laut in den Stollen hinein.
> 4 ? time <= 1 ! time +1 | Geh lieber zurück zum Wegweiser.

== 20
? flag echo | „Hallo!“, rufst du. „Hallo … allo … llo …“, antwortet der Berg. Pip bellt zurück, und der Berg bellt auch. Dann lacht ihr beide, du und das Echo.

Im Licht der Laterne glänzen die Wände nass. Irgendwo tropft es, immer im gleichen Takt. Pip läuft so dicht neben dir, dass er dich bei jedem Schritt streift.

Nach einer Weile teilt sich der Gang. Der eine Gang ist eng und niedrig. Von dort weht ein leiser, frischer Luftzug, der die Flamme zittern lässt. Im anderen führen die Schienen weiter, schräg hinunter in die Tiefe.
> 21 | Geh dem Luftzug nach.
> 23 | Folge den Schienen nach unten.

== 21
Der enge Gang steigt an, und der Luftzug wird stärker. Dann stehst du am Fuß eines Schachts. Eine eiserne Leiter führt nach oben. Ganz oben siehst du einen kleinen Fleck Himmel.

Pip setzt sich hin und sieht die Leiter an. Dann sieht er dich an. Ein Hund kann keine Leiter hinauf.

Neben der Leiter geht ein schmaler Gang weiter. Pip schnuppert daran und wedelt.
> 22 ? has blanket | Knote Pip in die Decke und trag ihn auf dem Rücken hinauf.
> 22 ! time +1 | Folge Pip in den schmalen Gang.

== 22
Du kommst hinaus ins Licht und musst blinzeln. Du stehst hoch oben am Hang, viel höher, als du gedacht hast. Unter dir, ganz nah, liegt die Sattelhütte.

Pip wälzt sich im Gras und niest. Er ist sehr froh, dass der Berg vorbei ist.

Neben dem Ausgang liegt ein großer, flacher Felsen in der Sonne.
> 25 | Geh hinunter zur Hütte.
> 24 | Kletter auf den Felsen und schau dich um.

== 23
! flag crystal, time +1
Die Schienen enden in einer Halle. Hier steht schwarzes Wasser, still wie ein Spiegel. Als du die Laterne hebst, funkelt die Wand. Überall sitzen kleine, klare Kristalle im Stein, wie Eis, das nicht schmilzt.

Am Boden liegt einer, so groß wie dein Daumen. Er ist von der Wand gefallen. Du steckst ihn in die Tasche.

Weiter geht es hier nicht. Das Wasser ist zu tief.
> 21 | Geh zurück und nimm den Gang mit dem Luftzug.
> 21 ! pip +1 | Setz dich kurz mit Pip ans Wasser und schau, dann geh zurück.

== 24
! flag seen
Vom Felsen aus siehst du den ganzen Pass. Morgen führen zwei Wege hinüber. Der Grat ist ein schmaler Rücken direkt unter dem Horn. Er ist kurz, aber dort oben gibt es keinen Schutz. Der andere Weg führt durch das Steintal. Er ist länger und windet sich zwischen großen Blöcken, aber dort ist man geschützt.

Der Himmel ist blau. Nur über dem Horn hängt ein winziges Wölkchen.

Pip legt dir den Kopf aufs Knie.
> 25 | Geh hinunter zur Hütte.
> 25 ? has bread ! pip +1 | Teil dein Brot mit Pip, dann geh hinunter.

== 25
must: time <= 7
? time <= 3 ! flag early
Die Sattelhütte ist aus dunklem Holz und hat rote Fensterläden. Vor der Tür steht ein Brunnentrog. Eine kleine, kräftige Frau kommt heraus. „Du bist das Kind mit den Reisern“, sagt sie. „Ich bin Tamo.“

? time <= 3 | Die Sonne steht noch hoch. Du warst schnell.
? time >= 4 | Die Sonne ist schon hinter dem Grat verschwunden. In der Stube brennt Licht.
? flag ama | Du sagst: „Der Reiher ist wieder da.“ Tamo strahlt. „Dann kommst du von Ama. Dann gibt es die doppelte Portion.“
? flag crystal | Du zeigst ihr den Kristall. „Bergkristall“, sagt Tamo. „Den hebst du gut auf.“
? moss <= 1 | Tamo hebt den Deckel der Dose. „Das Moos ist fast trocken“, sagt sie und zeigt auf den Trog.
? pip <= 0 | Pip legt sich an die Tür, weit weg von dir. Er ist wohl noch beleidigt.

Drinnen duftet es nach Suppe.
> 26 ? moss <= 2 | Mach das Moos am Trog nass.
> 27 | Iss Tamos Suppe und geh schlafen.
> 27 ? has bread ! pip +1 | Teil dein Brot mit Pip, dann iss und geh schlafen.

== 26
! moss =3
Das Wasser im Trog ist so kalt, dass deine Finger kribbeln. Du drückst das Moos unter Wasser, bis keine Blasen mehr aufsteigen. Die Reiser darin sehen frisch aus, grün unter der Rinde.

Tamo sieht dir zu. „Morgen gibt es zwei Wege über den Pass“, sagt sie. „Den Grat und das Steintal. Der Grat ist schnell. Aber schau morgen früh zuerst aufs Horn.“
> 27 | Iss Tamos Suppe und geh schlafen.
> 27 ? has bread ! pip +1 | Teil dein Brot mit Pip, dann iss und geh schlafen.

== 27 chapter 2
? flag early ! time =8
? no early ! time =9
? flag early | Tamo weckt dich, als es draußen noch grau ist. „Wer früh kommt, kann früh gehen“, sagt sie. Das Horn steht klar und spitz vor dem hellen Himmel.
? no early | Als du aufwachst, scheint die Sonne schon in die Stube. Du hast lange geschlafen. Draußen trägt das Horn eine runde graue Wolke auf der Spitze, wie einen Hut.
? flag kind | Beim Frühstück erzählt Tamo: „Gestern Abend war ein Hirte da. Jemand hat an der Schluchtbrücke ein Seil gelassen. Er sagt Danke.“
? flag stick and flag early | Die Luft ist trocken. Der Wetterzweig im Unterstand zeigt heute sicher nach oben.
? flag stick and no early | Die Luft ist feucht und schwer. Der Wetterzweig im Unterstand zeigt jetzt sicher nach unten.
? flag seen | Du weißt noch, wie die Wege vom Felsen aus aussahen: der Grat kurz und offen, das Steintal lang und geschützt.

Tamo packt dir ein Stück Käse ein. Pip steht schon an der Tür.
> 28 | Nimm den Weg über den Grat.
> 31 | Nimm den Weg durch das Steintal.
> 31 ? pip >= 2 ! flag pipway | Lass Pip den Weg wählen.

== 28
Der Grat ist ein schmaler Rücken aus Fels und Gras. Zu beiden Seiten geht es steil hinunter, aber der Weg ist breit genug. Der Wind zerrt an deiner Jacke. Pip hält die Nase in den Wind.

? no early | Über dem Horn wird der Wolkenhut dicker und dunkler. Von weit her grollt es. Die Luft riecht nach Regen.
? no early and flag jorin | Jorins Worte fallen dir ein: Trägt das Horn einen Hut, bleib vom Grat weg.
? flag early | Die Sonne kommt über die Berge. Unter dir liegt das Tal noch im Schatten. Ganz klein siehst du den Fluss und die Fähre.

Ein Pfad führt vom Grat hinunter ins Steintal.
sign: Wolkenhut
> 29 ? flag early | Geh weiter über den Grat.
> 30 ? no early | Geh weiter über den Grat.
> 31 | Steig hinunter ins Steintal.

== 29 end open: Oben am Pass
Mittags stehst du ganz oben am Pass, direkt unter dem Horn. Der Wind ist warm. Auf der anderen Seite, tief unten, siehst du Dächer und Gärten: Hochwiese.

Pip bellt einmal, als wüsste er es auch.

Hier endet die Probe. Im fertigen Buch geht es weiter.

== 30 end mixed: Vom Gewitter umgedreht
Du gehst weiter. Bald ist das Horn ganz in der Wolke verschwunden. Die ersten Tropfen sind dick und kalt. Dann donnert es so laut, dass Pip sich an deine Beine drückt.

Du kauerst dich hinter einen Felsen, bis der Regen nachlässt. Ein Grat im Gewitter ist kein Ort für ein Kind und einen alten Hund. Als es aufklart, ist der Tag fast vorbei.

Nass bis auf die Haut gehst du zurück zur Hütte. Tamo kocht Tee und schickt einen Hirten mit der Dose los. Er kennt jeden Stein. Aber als er ankommt, sind die Reiser nicht mehr ganz frisch.

Im nächsten Frühling hörst du aus Hochwiese: Zwei Reiser sind angewachsen.

== 31
? flag pipway | Pip läuft ohne zu zögern zum Pfad ins Steintal, und du folgst ihm.
Im Steintal liegen Felsblöcke, so groß wie Häuser. Zwischen ihnen windet sich der Pfad. Jemand hat kleine Steinmännchen gebaut, Türmchen aus flachen Steinen, damit man den Weg findet.

Hier ist es still, kein Wind. Aber von oben schiebt sich langsam Nebel ins Tal. Bald siehst du nur noch das nächste Steinmännchen.
> 32 | Geh von Steinmännchen zu Steinmännchen.
> 32 ! time +1 | Setz dich auf einen Stein und warte, bis sich der Nebel hebt.
> 32 ? flag jorin ! flag pipway | Pfeif Jorins Ruf und lass Pip vorausgehen.

== 32
? flag pipway | Pip läuft vor dir her. Du siehst ihn kaum, aber du hörst ihn hecheln.
Der Nebel ist so dicht, dass du deine Füße kaum siehst. Dann stehst du vor einem Haufen Steine. Das Steinmännchen hier ist umgefallen.

Irgendwo vor dir gluckert ein Bach. Der Pfad ist unter dem Geröll kaum zu erkennen.
> 33 | Folge dem Glucksen des Bachs bergauf.
> 33 ! time +1, flag cairn | Bau das Steinmännchen wieder auf, dann geh weiter.

== 33 end open: Durch den Nebel
? flag cairn | Hinter dir steht das Steinmännchen wieder. Wer nach dir kommt, findet den Weg.
Langsam wird der Nebel dünner. Die Steine bekommen Farben, dann sieht man Gras, dann Himmel. Du stehst oben am Pass. Auf der anderen Seite liegt Hochwiese in der Sonne.

Hier endet die Probe. Im fertigen Buch geht es weiter.
