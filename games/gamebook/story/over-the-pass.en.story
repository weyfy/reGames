# Over the Pass. The whole book in English, written anew from the German book and its notes (G28).
# Format: see ../format.md. The note (#) above each passage says what happens there and what the reader must learn.
book: over-the-pass
lang: en
title: Over the Pass
start: 1
pack: 3
name pack: Backpack
thing rope: rope
thing lantern: lantern
thing bread: bread
thing blanket: blanket
count time 1..15 start 1 clamp shown Time: Day 1, early morning | Day 1, morning | Day 1, noon | Day 1, afternoon | Day 1, evening | Day 1, late evening | Day 1, night | Day 2, early morning | Day 2, morning | Day 2, noon | Day 2, afternoon | Day 2, evening | Day 2, night | Day 3, early morning | Home again
count moss 0..3 start 3 clamp shown Moss: dry | nearly dry | damp | wet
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
chapter 1: The Valley
chapter 2: The Pass
chapter 3: Highmeadow

# ---------------------------------------------------------------------------------------------------------------
# Chapter 1: the valley, from Gran's kitchen to the Saddle Hut.

== 1 chapter 1
# A spring morning: a messenger brings the news of last week's frost; Gran shows the cuttings in wet moss (two days if the moss stays wet), says why a seed will not do, and explains grafting in one plain picture; Pip will come.
One spring morning a messenger from Highmeadow stands in Gran's kitchen. "The frost got our apple trees," he says. "The old kinds are gone."

Gran takes a tin from the shelf. Inside, thin twigs lie in wet moss. "Cuttings from our old trees," she says. "Plant an apple seed, and you never get the same apple again. So you tie a cutting onto a young tree, and the two grow together. That is how the old kinds live on. The cuttings last two days, if the moss stays wet."

The messenger must go on. And Gran's knee is too bad for the pass. She looks at you. "You know the way to the hut. And Pip knows you."

Under the table Gran's old dog Pip lifts his head. His tail is already wagging.
> 2 | Ask Gran about the ways over the mountain before you set off.
> 3 | Say you know the way, and go and pack at once.

== 2
# Gran names the three ways to the hut and their risks (the wet bridge with a rotten board, the dark tunnel that is now a walkers' way with a handrail, the long friendly road) and the tunnel rule: fresh air comes from the way out.
Gran spreads her old map on the table. "There are three ways up to the Saddle Hut," she says.

"The river road is long, but friendly. You meet people, and Ama takes you over the river on her ferry.

"The gorge path is short. But it rained last night. The bridge boards will be wet, and one of them is rotten. That means old and soft. It could break.

"The old tunnel goes right through the mountain. It is the shortest way. These days it is a path for walkers, with a handrail. But inside it is pitch dark. Never go in without a light. And remember: fresh air always comes from the way out."

She folds the map. "Be at the hut by evening. Tamo runs the hut, and she is waiting for you."
> 3 | Thank Gran and go and pack your backpack.
> 3 ! flag advice | Ask Gran which way she would take herself.

== 3
# The pack: three of four things go, one stays home; this choice opens and closes ways all through the book.
Four things lie on your bed: a rope, a lantern, a loaf of bread and a warm blanket. The tin with the cuttings goes on top.

You pack, unpack and pack again. Three things fit in the backpack. The fourth does not.

? flag advice | Gran's answer is still in your ears: "Me? I would take the river road. Long isn't bad."

Outside, Pip barks. He wants to go. Which thing stays at home?
> 4 ! take lantern, take bread, take blanket | The rope stays here.
> 4 ! take rope, take bread, take blanket | The lantern stays here.
> 4 ! take rope, take lantern, take blanket | The bread stays here.
> 4 ! take rope, take lantern, take bread | The blanket stays here.

== 4
# The signpost: river road, gorge, or the tunnel (only with the lantern); each choice names its cost. At the gate Gran says to be early at the hut, because storms come up on the mountain in the afternoon (this is what "early" pays off tomorrow).
? time <= 1 | Gran walks you to the garden gate and hugs you hard. "Keep the moss wet," she says. "And get to the hut early, so you can start early tomorrow. Up there, storms often come in the afternoon."
? time >= 2 | You are back at the signpost. The sun is higher than before.

The old signpost at the end of the village has three arms. One points to the river, one to the gorge, one to the tunnel in the mountain. Beyond all three lies the pass, the lowest place between the peaks. High above it the Horn sticks up into the sky, as sharp as a pencil.

? flag advice | You think of Gran's words: long isn't bad.

Pip sits down next to you and waits.
> 5 | Take the river road: long, but friendly.
> 12 | Take the gorge path: short, but over a wet bridge.
> 19 ? has lantern | Go to the old tunnel: the shortest way, but pitch dark.

== 5
# On the river road a lamb is stuck in brambles on the bank, well above the water; the old shepherd Jorin asks for help (his dog must hold the flock, so it cannot go; in 8 it frees the lamb later).
The river road runs through meadows. After the rain the river is brown and fast. Pip sniffs every fence post.

Round a bend you hear a lamb crying. It is stuck in a bramble bush on the bank and bleats for help.

Up on the road stands an old shepherd with a long stick. His dog is keeping the other sheep together and cannot leave them. "Will you help me?" he calls. "I'm Jorin. With my old knees I can't get down there."
> 6 | Help Jorin and the lamb, even though the bank is steep.
> 8 | Wave to him and walk on, so you reach the ferry sooner.

== 6
# Down the slippery bank to the bush, well above the river: the rope makes it quick; without it Jorin holds the reader with his stick, slow, and the moss dries a little.
The bank is steep and slippery. The lamb kicks in the thorns, a good way above the water. Pip lies flat in the grass and whines softly.

Jorin points his stick at a thick root. "You can hold on to that," he says. "And I'll hold you with my stick. But those thorns are nasty."

You pull your jacket tight. How do you get down?
> 7 ? has rope | Tie the rope to the root and let yourself down on it.
> 7 ! time +1, moss -1 | Climb down without a rope, very slowly, while Jorin holds you with his stick.

== 7
# Jorin thanks the reader with two lessons: his dog whistle (long, short, long) that every dog knows, and the weather sign: a cloud hat on the Horn means a storm on the ridge.
! flag jorin
Together you pull the lamb out of the thorns. It bleats crossly and runs to its mother. Jorin laughs.

"Thank you," he says. "I've nothing to give you. But I can teach you something." He puts two fingers in his mouth and whistles: long, short, long. Pip's ears shoot up. "That's how we call dogs round here. Every dog in the valley knows it."

Then he points up at the Horn. "One more thing. When the Horn wears a hat of cloud, keep off the ridge up there. A storm is coming."
> 8 | Walk straight on to the ferry.
> 8 ! moss =3 | First wet the moss in the river, so the cuttings stay fresh.

== 8
# Ama's ferry: she takes bread or a song as the fare; pulling the ferry yourself (or giving bread) earns her greeting for her sister Tamo. A reader who walked past the lamb hears that Jorin's dog has pulled it out.
! time +1
? no jorin | Behind you there is a bleat. Jorin's dog has pulled the lamb out of the bush.

The ferry lies at the river: a wide raft on a thick rope. But it is on the far bank. A bell hangs on a post, and you ring it.

A woman with a grey plait comes out of a little house. She pulls the ferry across, hand over hand. "I'm Ama," she says. "If you want to cross, you pay. I don't want money. I take bread, or a song."

She winks at you. Pip has already jumped onto the raft.
> 9 ? has bread ! drop bread, flag ama | Give her your bread, even though then it is gone.
> 9 | Sing her a song, as well as you can.
> 9 ! flag ama | Offer to pull the ferry yourself, even though it is hard work.

== 9
# On the ferry: Ama gives a password for Tamo ("the heron is back") if earned; on the far bank a steep path (hard on old Pip) or a slow flat one (Pip is grateful).
The ferry rocks, and the water gurgles under the boards. Ama tells you about her sister Tamo, who runs the Saddle Hut up above.

? flag ama | "Say hello to Tamo from me," says Ama. "Tell her: the heron is back. Then she'll know you come from me."
? flag jorin | When you tell her about Jorin's lamb, Ama laughs. "Old Jorin! When he whistles, the cows look up in the next valley."

On the far bank the larch wood begins. A steep path goes straight up. Beside it a flat track winds up in lots of bends. Pip is old, and the steep path is hard for him.
> 10 | Take the steep path: quick, but hard for Pip.
> 10 ! time +1, moss -1, pip +1 | Take the flat track with all the bends: slow, but easy for Pip.

== 10
# A hare: Pip bolts into the wood; Jorin's whistle brings him back at once, calling costs time, walking on hurts his trust.
It is quiet in the larch wood. Only a woodpecker knocks somewhere. Suddenly a hare jumps across the path. Pip barks once and is gone, deep into the bushes.

You call. Nothing. Far off, twigs snap.

Pip is old. But when he sees a hare, he forgets that.
> 11 ? flag jorin | Whistle Jorin's call: long, short, long.
> 11 ! time +1, moss -1 | Call him and wait, however long it takes.
> 11 ! pip -1 | Walk on without him and trust him to find you.

== 11
# Out of the wood below the hut; Pip is back (pleased if he trusts the reader, sulking if not); the spring can wet the moss and rest Pip, at the cost of time.
The wood ends. In front of you lies a steep mountain meadow, where cows graze in summer. Up above, in a dip between two peaks, stands the Saddle Hut. Smoke rises from the chimney.

? pip >= 1 | Pip is back with you. He is panting and looks very pleased with himself.
? pip <= 0 | Pip is back. But he trots a few steps behind you and won't look at you.

Beside the path a spring bubbles out of the rock. The water is icy and clear.
> 25 | Go straight up to the hut.
> 25 ! moss =3, time +1, pip +1 | Rest at the spring, so Pip can drink and the moss gets wet.

== 12
# The gorge: the reader holds the open tin into the spray and the moss is wet again; where the gorge is wide, the wet bridge hangs low over a still pool, with a split board and Gran's warning ("never run on wet wood"); rope, crawling, running (the warned risk, named in the choice) or back.
! moss =3
The gorge path is narrow. Beside you the stream rushes over the stones. Spray blows in your face, tiny drops of water. You hold the open tin in the spray for a moment, and the moss is wet again.

Then comes the bridge. Here the gorge is wide, and the bridge hangs just above a still pool. It is only a few boards wide, with a rope for a rail. The boards are shiny and wet. In the middle, one has a long split.

You hear Gran's voice in your head: "Never run on wet wood."

Pip stops and looks at you.
sign: Never run on wet wood
> 14 ? has rope | Tie yourself to the rail with the rope and cross.
> 15 | Crawl across on your hands and knees: slow, but safe.
> 13 | Run across, even though Gran says: never run on wet wood.
> 4 ? time <= 1 ! time +1 | Go back to the signpost and take another way.

== 13 end bad: Into the Water
# Bad ending (gentle): the split board breaks, the reader slips under the one rope into the still pool, stands chest-deep, unhurt, and wades out to Pip; the tin floats away; home to Gran's kitchen, Pip warming the reader's feet; new cuttings are cut in winter.
You run. On the third step something snaps. The split board breaks, and you slip under the rope.

Splash! You are standing in cold water up to your chest. Nothing hurts. You wade to the bank, to Pip.

Then you see the tin. It floats away, slowly at first, then faster, down the stream.

That evening you sit quietly in Gran's kitchen. Gran wraps you in a blanket. Pip lies on your feet and keeps them warm. "The tin doesn't matter," Gran says. "You matter. In winter we'll take new cuttings."

== 14
# Across safely on the rope, carrying Pip; leaving the rope for the next walker is a kindness that is heard of at the hut.
You knot the rope round your middle and round the rail. You pick Pip up. He is heavy and warm and keeps very still.

Step by step you cross. You take a big step over the split board. The rope would hold you if you slipped. You don't slip.

On the other side you put Pip down. He shakes himself, as if he had walked it all by himself. The rope still hangs on the rail.
> 16 | Untie the rope and take it with you.
> 16 ! drop rope, flag kind | Leave the rope there, so it can help the next person.

== 15
# Crawling across works; Pip will not follow alone: go back and carry him slowly along the rail (time) or lure him with bread (trust); he steps only on the whole boards.
! time +1
You kneel down. The wood is cold and slimy. Hand over hand you crawl. Over the split board you feel your way along the very edge. It creaks, but it holds.

On the other side you turn round. Pip is still on the far side. He whines and trots back and forth. He won't come on his own.
> 16 ! time +1 | Go back, pick Pip up and walk across very slowly, holding the rail.
> 16 ? has bread ! pip +1 | Tempt him over the good boards with bread, bit by bit.

== 16
# The waterfall and a little diving bird; old steps lead up; resting in the sun pleases Pip but dries the moss.
Past the bridge a waterfall crashes into the gorge. In the spray a small dark bird hops from stone to stone. It even dives under the water and comes up dry. Pip stares as hard as you do.

Beside the waterfall, old steps lead up into the rock. They are steep, but dry. Up above, the sun is shining.
> 17 | Climb the steps straight away.
> 17 ! time +1, moss -1, pip +1 | Rest in the sun with Pip, even though the moss dries.

== 17
# A crocus meadow with a view of the hut and an old stone shed.
At the top is a meadow full of crocuses, white and purple. All at once the noise of the gorge is far away. From here you can already see the Saddle Hut.

At the edge of the meadow stands an old shed made of stones. Its door hangs crooked. Inside it is dark.
> 25 | Walk on to the hut.
> 18 | Look inside the dark shed.

== 18
# The weather twig: up means fair weather, down means rain; the reader learns to read it (it pays off tomorrow morning).
! flag stick
The shed smells of hay and cold smoke. On the wall hangs a board with a thin fir twig on it. Next to it someone has written in chalk: Twig up, fine weather. Twig down, rain is coming.

Gran has a weather twig like that too. It can feel how damp the air is. Today it points up.

An old notebook lies on a shelf. It is full of walkers' names, and some of them are older than Gran.
> 25 | Leave everything as it is and go to the hut.
> 25 | Write your name and Pip's name in the book, then go to the hut.

== 19
# The tunnel mouth (lantern only): a walkers' way with a sign and a handrail, cold air, old rails; shouting first gives an echo; going back is allowed once.
The tunnel is a black hole in the mountain. Old rails run into it. A sign hangs at the entrance: Walkers' path to the Saddle Hut. A rusty handrail runs in beside it. A cold breath comes out of the dark. It smells of stone and wet iron.

Pip presses against your leg. He doesn't like it here.

A year is cut into the rock above the entrance. It is so long ago that not even Gran had been born.
> 20 | Light the lantern and go in.
> 20 ! flag echo | First give a loud shout into the tunnel.
> 4 ? time <= 1 ! time +1 | Better go back to the signpost and take another way.

== 20
# The fork in the tunnel: a narrow way with a fresh draught (Gran's rule: fresh air comes from the way out) or the rails to the old part, where something glitters.
? flag echo | "Hello!" you shout. "Hello ... ello ... lo ...," the mountain answers. Pip barks, and the mountain barks back. You laugh, and the mountain laughs with you.

In the lantern light the walls shine wet. Somewhere water drips, always to the same beat. Pip walks so close to you that he brushes your leg at every step.

After a while the tunnel divides in two. One way is narrow and low. A soft, fresh draught comes from it and makes the flame shiver. In the other, the rails go on into the old part. Far at the back, something glitters.
> 21 | Follow the fresh draught through the narrow way.
> 23 | Follow the rails to the old part, where something glitters.

== 21
# A short shaft with an iron ladder of ten rungs to the sky; Pip cannot climb: carry him up in the blanket on your back, or follow his nose along a side passage (time).
The narrow way climbs, and the draught grows stronger. Then you stand at the foot of a short shaft. An iron ladder leads up. It has only ten rungs, and at the top you can already see the sky.

Pip sits down and looks at the ladder. Then he looks at you. A dog can't climb a ladder.

Beside the ladder a narrow passage goes on. Pip sniffs at it and wags his tail.
> 22 ? has blanket | Tie Pip into the blanket like a bundle and carry him up on your back.
> 22 ! time +1 | Follow Pip into the narrow passage, even though it is the long way round.

== 22
# Out into the light high above the hut; a flat rock offers a view of tomorrow's two ways.
You come out into the light and have to blink. You are high up the slope, much higher than you thought. Below you, very close, lies the Saddle Hut.

Pip rolls in the grass and sneezes. He is very glad the mountain is over.

Next to the way out, a big flat rock lies in the sun.
> 25 | Go down to the hut.
> 24 | Climb onto the rock and look around.

== 23
# The crystal wall at the end of the rails: old iron bars close the old part, black water behind them; a fallen crystal to keep; a dead end, back to the draught.
! flag crystal, time +1
The rails end at old iron bars. They block the way. Behind them black water shines, as still as a mirror. When you lift the lantern, the wall sparkles. Small clear crystals sit in the stone everywhere, like ice that never melts.

One lies in front of the bars, as big as your thumb. It has fallen from the wall. You put it in your pocket.

You can go no further here.
> 21 | Go back and take the way with the draught.
> 21 ! pip +1 | Sit with Pip for a moment and look at the crystals, then go back.

== 24
# From the rock: the ridge (short, no shelter, under the Horn) and the Stone Valley (long, sheltered); a tiny cloud over the Horn.
! flag seen
From the rock you can see the whole pass. Tomorrow two ways lead over it. The ridge is a narrow back of rock right under the Horn. It is short, but there is no shelter up there. The other way goes through the Stone Valley. It is longer and winds between huge boulders, but it is sheltered.

The sky is blue. Only over the Horn hangs one tiny cloud.

Pip lays his head on your knee.
> 25 | Go down to the hut.
> 25 ? has bread ! pip +1 | Share your bread with Pip, then go down.

== 25
# The Saddle Hut and Tamo: arriving by noon counts as early (tomorrow's weather), and the early reader spends the afternoon helping Tamo with firewood until evening; Ama's greeting, the crystal, the echo from the tunnel, dry moss and a sulking Pip show here.
must: time <= 7
? time <= 3 ! flag early
The Saddle Hut is made of dark wood and has red shutters. A stone trough of water stands by the door. A small woman comes out. "You're the child with the cuttings," she says. "I'm Tamo."

? time <= 3 | You were quick. So you help Tamo with the firewood until evening.
? time >= 4 | The sun is already behind the ridge. A lamp burns inside.
? flag ama | You say, "The heron is back." Tamo beams. "Then you come from Ama. That means a double helping."
? flag crystal | You show her the crystal. "Rock crystal," says Tamo. "Keep that safe."
? flag echo | Tamo laughs. "Did you shout in the tunnel? The mountain was singing."
? moss <= 1 | Tamo looks into the tin. "Too dry," she says, and points at the trough.
? pip <= 0 | Pip lies down by the door, far away from you. He is still sulking.
> 26 ? moss <= 2 | Wet the moss in the trough before you eat.
> 27 | Eat Tamo's soup and go to bed.
> 27 ? has bread ! pip +1 | Share your bread with Pip, then eat and go to bed.

== 26
# Soaking the moss at the trough; Tamo names tomorrow's two ways and says: look at the Horn first thing.
! moss =3
The water in the trough is so cold that your fingers tingle. You press the moss under until no more bubbles come up. The cuttings in it look fresh, green under the bark.

Tamo watches you. "Tomorrow there are two ways over the pass," she says. "The ridge and the Stone Valley. The ridge is quick. But tomorrow morning, look at the Horn first."
> 27 | Eat Tamo's soup and go to bed.
> 27 ? has bread ! pip +1 | Share your bread with Pip, then eat and go to bed.

# ---------------------------------------------------------------------------------------------------------------
# Chapter 2: over the pass, from the Saddle Hut down to the top of Highmeadow.

== 27 chapter 2
# Morning at the hut: early readers see a clear Horn; late readers are tired from the long way, sleep late and see the cloud hat; the twig, the kind deed (a shepherd found the rope in the night) and the view from the rock show; Tamo says Cleo waits at the top (she sent word); a trusting Pip offers his own way.
! unflag advice, unflag echo, unflag crystal, unflag ama
? flag early ! time =8
? no early ! time =9
? flag early | Tamo wakes you early. The Horn stands clear against the pale sky.
? no early | You are so tired that you sleep late. A grey cloud sits on the tip of the Horn, like a hat.
? flag kind | Tamo says: "A shepherd came in the night. Someone had left him a rope at the gorge bridge."
? flag stick and flag early | You think of the weather twig. In air this dry, it points up.
? flag stick and no early | You think of the weather twig. In air this damp, it points down.
? flag seen | You have already seen both ways from the rock.

Tamo packs you some cheese. "Cleo is waiting for you at the pass. I sent her word," she says. "And up on the ridge, nothing shelters you from the weather."
? pip >= 2 | Pip runs to you and back to the door, as if he wants to show you something.
> 28 | Take the ridge: short, but with no shelter.
> 31 | Take the Stone Valley: long, but sheltered.
> 34 ? pip >= 2 | Let Pip choose, because he often came up here with Gran.

== 28
# On the ridge the reader first looks at the Horn (the sign stands in that plain line): early readers have sun; late readers see the cloud hat grow and hear thunder (Jorin's warning): go on (the warned risk), go down off the ridge to a small stone shelter hut a little below it and wait (the safe choice a child may copy: leave the ridge in lightning), or go down to the Stone Valley.
! unflag kind, unflag stick, unflag seen
The ridge is a narrow back of rock and grass. It drops steeply on both sides, but the path is wide enough. Pip holds his nose into the wind.

First you look up at the Horn. Is it wearing a cloud hat?

? no early | It is. The cloud hat grows thicker and darker. Far away, thunder rumbles. The air smells of rain.
? no early and flag jorin | You remember Jorin's words: when the Horn wears a hat, keep off the ridge.
? no early | Just below the ridge stands a small stone hut, a shelter from storms.
? flag early | It is not. The sun is rising. Far below you see the river and the ferry.

A path leads down from the ridge into the Stone Valley.
sign: cloud hat
> 118 ? flag early | Walk on along the ridge while the sun is shining.
> 30 ? no early | Hurry on along the ridge, to stay ahead of the storm.
> 47 ? no early | Shelter in the stone hut with Pip and wait out the storm, however long it takes.
> 31 | Go down into the Stone Valley: sheltered, but slower.

== 29
# The sunny ridge ends at a rock step as high as the reader; the rope or Pip's trust gives the quick way down, the loose stones cost time.
The sun warms your back. The rock is dry and rough, and the wind smells of grass.

Then the path ends at a rock step. It is as high as you are. There are footholds in the rock for your feet. There are none for Pip's paws.

? pip >= 2 | Pip sits down at the edge and looks at you. He wags. He is waiting to hear what you say.
? pip <= 1 | Pip backs away from the edge. He does not trust the step, and not quite you either.

A little further down, a way round leads over a slope of loose stones.
> 35 ? has rope | Tie the rope round Pip's chest and let him down slowly.
> 35 ? pip >= 2 | Climb down first and catch Pip when he jumps.
> 36 ! time +1 | Go round over the loose stones: safe, but slow.

== 30 end mixed: Turned Back by the Storm
# Mixed ending: the storm catches the reader on the ridge; shelter behind a rock, back to the hut soaked; a shepherd carries the tin over, late; a few weeks later two cuttings have taken; Gran pins the news to the cupboard.
You walk on. Soon the Horn has vanished into the cloud. The first raindrops are fat and cold. Then the thunder is so loud that Pip presses against your legs.

You crouch behind a rock until the rain eases. Pip shakes all over, and you hold him tight. When the sky clears, the day is nearly over.

Soaked to the skin, you walk back to the hut. Tamo makes tea and sends a shepherd off with the tin. He knows every stone. But by the time he gets to Highmeadow, the cuttings are not quite fresh any more.

A few weeks later a letter comes from Highmeadow: two cuttings are growing. Gran pins it to the kitchen cupboard. "Two," she says. "And next year we look at the Horn first."

== 31
# The Stone Valley: boulders as big as houses, cairns, fog creeping in, and Tamo's rule for fog (never leave the cairns, or you walk in circles).
! unflag kind, unflag stick, unflag seen
In the Stone Valley lie boulders as big as houses. The path winds between them. Someone has built cairns, little towers of flat stones. They show the way.

It is quiet here, with no wind. But from above, fog is slowly creeping into the valley. Soon you can see only the next cairn.

At breakfast Tamo told you: "In fog, go from cairn to cairn. Anyone who leaves them walks in circles."
> 32 | Go from cairn to cairn, always just to the next one.
> 54 ? time <= 10 ! time +1 | Sit under a big boulder and wait to see if the fog lifts.
> 54 ? time >= 11 | Sit under a big boulder and wait to see if the fog lifts.
> 99 ? flag jorin | Whistle Jorin's call and let Pip go first, because his nose is better.

== 32
# A fallen cairn in thick fog: follow the stream up, rebuild the cairn for the next walker (time), or cut straight across the boulders (leaving the cairns: the warned risk).
The fog gets thicker, not thinner. You can hardly see your feet. Then you are standing in front of a heap of stones. The cairn here has fallen over.

Somewhere ahead a stream gurgles. Among the loose stones you can hardly see the path. Straight uphill, across the boulders, would be shorter.
> 59 | Follow the gurgling stream uphill, because water always comes from above.
> 33 ? time <= 10 ! time +1, flag cairn | Build the cairn up again, so the next walker finds the way.
> 33 ? time >= 11 ! flag cairn | Build the cairn up again, so the next walker finds the way.
> 38 | Climb straight uphill over the boulders: shorter, but with no cairns.

== 33
# Out of the fog at a clear small lake below the pass; a rebuilt cairn stands behind; soak the moss (time) or let Pip splash (trust, time).
? flag cairn | Behind you the cairn stands again. Whoever comes after you will find the way.
Slowly the fog grows thinner. The stones get their colours back, then you see grass, then sky. In front of you lies a small round lake. It is so clear that you can see every pebble.

Behind it a meadow climbs gently up to the pass. Pip runs to the water's edge and drinks.
> 40 | Climb straight up to the pass.
> 40 ? time <= 10 ! moss =3, time +1 | Lay the moss in the lake until it is soaking wet, even though it takes time.
> 40 ? time >= 11 ! moss =3 | Lay the moss in the lake until it is soaking wet, even though it takes time.
> 106 ? time <= 10 ! pip +1, time +1 | Let Pip splash in the shallow water and watch him for a while.
> 106 ? time >= 11 ! pip +1 | Let Pip splash in the shallow water and watch him for a while.

== 34
# Trusting Pip opens a third way: the old sheep track Gran walked every summer; the sun dries the moss a little; at a fork, marmots above or sheep below.
! unflag kind, unflag stick, unflag seen
! moss -1
Pip trots off. He takes neither the ridge nor the Stone Valley. He turns onto a narrow path you have never noticed. It runs across the steep meadows.

It is a sheep track, trodden by many sheep over many summers. Gran used to come up here every summer, with the sheep and with Pip. He still knows the way.

The sun shines warm on the meadows and on your backpack, and the moss dries a little. Then the path splits. Above, marmots whistle. Below, sheep are grazing.
> 41 | Take the upper path: shorter, but marmots make Pip fidgety.
> 61 | Take the lower path to the sheep: longer, but Pip knows all about sheep.

== 35
# Under the Horn in sun and dry wind the tin grows warm: wrap it in the blanket or let the moss dry a step; the lookout rock costs time.
The ridge gets wider. Now you are walking right under the Horn. Its wall is so steep that only black jackdaws can sit on it.

The sun is hot, and the wind is dry. You can feel the tin in your backpack getting warm. Warm moss dries fast.

Beside the path a rock sticks up like a tower. From up there you could surely see a long way.
> 63 ? has blanket | Wrap the tin in the blanket, so the sun can't get at the moss.
> 63 ! moss -1 | Just walk on, even if the moss dries a little.
> 37 ! time +1 | Climb the rock and look around, even though it costs time.

== 36
# The loose stones in the sun: slow but safe; Pip hops from stone to stone as if it were a game; back on the ridge under the Horn.
Loose stones lie here, big and small, like a giant's marbles tipped out of a bag. At every step something clatters and slides a little. The sun has warmed the stones.

Pip hops from stone to stone, as if it were a game. Once he slips, but he catches himself at once and shakes his ears. He looks at you as if to say: did you see that?

At the end of the loose stones you come back onto the ridge.
> 35 | Walk on towards the Horn.
> 35 ! pip +1 | Praise Pip for every jump, until he bounces with pride.

== 37
# The lookout rock: Highmeadow far below with its grey dead orchard, and the three ways down from the pass; this shows again at the pass.
! flag view
From up here you can see a long way. Beyond the pass the land falls away in green steps. Right at the bottom lies Highmeadow. In the middle of the village is a grey patch: the dead orchard.

Three ways lead down from the pass. One winds over the high meadows in lots of bends. A white snowfield reaches far down. And a brook leaps steeply over rocks into the village.

The sun beats down on the rock and on your backpack.
> 40 ? has blanket | Wrap the tin in the blanket and climb down to the pass.
> 40 ! moss -1 | Climb straight down to the pass, even though the moss dries on the way.

== 38
# Off the cairns the reader walks in circles (the warned risk); Jorin's whistle or Pip's nose leads back, waiting costs two hours, walking on blind ends the journey.
You climb over boulders, up and down and up again. Soon you don't know which way is up any more. You can't hear the stream now. There is no cairn anywhere.

Then you see a boulder that looks like a sleeping bear. You have walked past it before. You are walking in circles.

? pip >= 2 | Pip presses against your leg and sniffs the air. He seems quite calm.
? pip <= 1 | Pip whines softly and stares into the fog.
sign: You are walking in circles
> 33 ? flag jorin | Whistle Jorin's call, so Pip stays with you and looks for the way.
> 33 ? pip >= 2 | Hold on to Pip's collar and let his nose lead you.
> 52 ? time <= 9 ! time +2 | Sit down and wait for the fog to lift, even if it takes a long time.
> 52 ? time >= 10 ! time =11 | Sit down and wait for the fog to lift, even if it takes a long time.
> 39 | Walk on uphill, anywhere, because sooner or later you must get somewhere.

== 39 end bad: Round in Circles
# Bad ending (gentle): walking blind in the fog brings the reader back to the hut by evening; the fog stays all next day, too late for the cuttings; home, and Gran's comfort.
You walk on. And on. The fog turns grey, then dark grey. Evening comes.

Suddenly you smell smoke. A window glows ahead of you. It is the Saddle Hut. You have walked in a circle, all the way back.

Tamo's eyes go wide. Then she makes tea and puts down a bowl for Pip. Next morning the fog still lies in the Stone Valley, as thick as porridge. At noon it is still there. It is too late for the cuttings.

Tamo takes you and Pip down into the valley. Gran is waiting at the garden gate. She listens to it all and nods. "Fog is clever," she says. "It sent me round in circles once too."

== 40
# The top of the pass, where all ways meet; the wind up here dries the moss a step, and the text says so; Cleo, a goat girl from Highmeadow, waits for the child with the cuttings and warns that goats eat anything green; the pass stone costs a little time. The time is raised to noon if it is earlier, never lowered.
! unflag jorin, unflag early, unflag cairn
! moss -1
? time <= 9 ! time =10
You are standing at the top of the pass. There is always a wind up here. It dries the moss in your tin a little, too. On the far side the land falls away in green steps. Far below lie roofs and gardens: Highmeadow.

A girl with a stick sits on a stone. Goats graze all round her. "At last!" she calls. "Are you the child with the cuttings? I'm Cleo. I'll take you down."

A small black goat sniffs at your backpack. Cleo pushes it away. "Keep an eye on your tin," she says. "Goats eat anything green."

Pip and the black goat sniff each other. Then Pip sneezes.
> 105 | Ask Cleo which way leads down.
> 62 ? time <= 10 ! time +1 | First look at the big stone on the pass, though it costs a little time.
> 62 ? time >= 11 | First look at the big stone on the pass, though it costs a little time.

== 105
# Cleo names the three ways down in her own quick words (easy but sunny shepherds' path, quick wet snowfield, short steep brook); the view from the lookout rock shows here.
Cleo points down with her stick. "There are three ways," she says.

"The shepherds' path is easy, but the sun beats down on it. On the snowfield you slide down, fast, but wet. And the brook path is short and steep, and the stones are slippery."
? flag view | From the rock you saw all three ways. The brook path really is the quickest way to the village.

The goats are already on their way down the shepherds' path. They know it by heart.
> 43 | Take the easy shepherds' path with Cleo, even though the sun dries the moss.
> 44 | Slide down the snowfield: fast, but you will get wet.
> 45 | Take the short, steep brook path, where the stones are slippery.

== 41
# A marmot whistles and Pip wants to chase it down the slope: Jorin's whistle, bread or a calm word hold him; letting him run costs time.
Suddenly there is a whistle, loud and shrill. A marmot sits on a stone, fat and brown, like a cushion with teeth. It is warning the others.

Pip freezes. He trembles all over with excitement. Any moment now he will race off across the steep slope. But first he looks back at you once more.
> 42 ? flag jorin | Whistle Jorin's call before he runs.
> 42 ? has bread ! drop bread | Tempt him back with your bread, though then the bread is gone.
> 42 ? pip >= 2 | Say "Stay" very calmly, because he listens to you.
> 53 | Let him run, because an old dog never catches a marmot anyway.

== 42
# The sheep track ends at a spring beside a flat stone carved with Gran's little sheep sign; soak the moss (time) or follow Pip to a small fallen-in hut (time).
The sheep track ends at a spring. Beside it lies a flat stone, warm from the sun. A little sheep is scratched into the stone. You know that sign. Gran paints it on her jam jars.

Pip lies down on the stone as if it were his. Then he jumps up and runs to a small hut on the slope. He barks and looks back.

It is not far now to the pass.
> 40 | Climb straight up to the pass.
> 40 ! moss =3, time +1 | Wet the moss at the spring, even though it takes a little while.
> 55 ! time +1 | Follow Pip to the hut, even though it is a detour.

== 43
# Down the long shepherds' path with Cleo in the sun (the moss dries a step); a brown goat follows and noses at the backpack; Cleo tells of the one clear night of frost; Pip may herd (trust).
! unflag view
! moss -1
The shepherds' path winds in long bends over the high meadows. The sun is warm, and the moss dries a little. A brown goat with a crooked horn has followed you. Again and again she nudges your backpack. She can smell the cuttings.

Cleo tells you about the frost. "It was just one clear night, a week ago," she says. "In the morning every bud was brown. Dan says the old trees were tired already. Now they won't come back."

? pip >= 2 | Pip circles the goat. He looks as if he would like some work.
> 100 ? pip >= 2 ! pip +1 | Let Pip drive the goat back, as he used to do for Gran.
> 49 | Carry the backpack on your front, even though it is awkward.
> 49 ? has bread ! drop bread | Give the goat your bread, so she leaves the backpack alone.

== 44
# Sliding down the old snowfield with Cleo: she says why it is safe here (only meadow at the bottom) and that you never slide where stones lie below; on the blanket like a sledge, or on the seat of your trousers; Pip races alongside; a second slide with Pip costs time.
! unflag view
The snowfield is old and grainy, like coarse sugar. It reaches a long way down from the pass. At the bottom it flattens out and ends in a meadow.

"It's all right here, there's only meadow at the bottom," says Cleo. "Never slide where there are stones below." Then she sits down and shoots off with a whoop.
? has blanket | You sit on your blanket, hold the backpack tight and push off. The blanket whizzes over the snow like a sledge.
? lacks blanket | You sit down in the snow and push off. Snow sprays everywhere: down your collar, up your sleeves, even into the backpack.

Pip races beside you, barking. He wants to win. At the bottom you lie in the meadow and laugh.
> 50 | Get up and walk on, because Highmeadow is close now.
> 102 ? has blanket and time >= 11 ! pip +1 | Climb up again and slide with Pip on your lap, even though it costs time.
> 102 ? has blanket and time <= 10 ! time +1, pip +1 | Climb up again and slide with Pip on your lap, even though it costs time.

== 45
# The short steep brook path: the reader holds the open tin into the spray and the moss is wet again; wet stones are slippery for old Pip: the rope round his chest like a short lead, stone by stone; walking with him through the grass beside the brook (a detour, slow; nobody carries him on the wet stones); or showing him each dry stone (trust).
! unflag view
! moss =3
The brook path is steep. Beside you the brook leaps over rocks, and fine spray blows in your face. You hold the open tin in the spray for a moment, and the moss is wet again.

Cleo hops from stone to stone like one of her goats. For you most of the stones are wet and slippery. For Pip, with his old legs, they are even worse.

? pip >= 2 | Pip looks at the stones and then at you. He will dare it if you show him how.
> 51 ? has rope | Tie the rope round Pip's chest like a short lead and go stone by stone.
> 51 ! time +1 | Walk down with Pip through the grass beside the brook: slow, and a detour.
> 51 ? pip >= 2 ! pip +1 | Go first and show Pip every dry stone.

== 46
# After the storm the ridge is wet and the air washed, a rainbow over the valley; the same kind of rock step, now slippery: rope or trust, or the wet loose stones.
The storm moves away over the valley. The rock shines wet, and a rainbow arches over the Stone Valley. The air is cool and fresh.

Soon you come to a rock step as high as you are. The footholds are wet and slippery. Pip looks down and then at you.

? pip >= 2 | He wags. He trusts you.
? pip <= 1 | He trembles a little. He does not like the step when it is this wet.
> 48 ? has rope | Tie the rope round Pip's chest and let him down slowly, paw by paw.
> 48 ? pip >= 2 | Climb down carefully and catch Pip when he jumps.
> 60 | Go round over the wet loose stones: safe, but slow.

== 47
# The reader waits out the storm with Pip in a small stone shelter hut a little below the ridge (off the ridge, out of the lightning); the blanket keeps both warm (trust); it costs two hours; then back up and on along the wet ridge or down to the Stone Valley.
! time +2
? has blanket ! pip +1
You slip into the little hut. You have hardly sat down when the first drops fall. Then lightning flashes, and thunder rolls over the ridge. The rain pours down as if from a watering can.

You are dry in here. Pip presses close to you. He trembles at every clap of thunder.
? has blanket | You take out the blanket and wrap it round you both. Pip sighs and lays his head on your knee.
? lacks blanket | It gets cold. You hug Pip, so you keep each other warm.

After a long time the thunder only grumbles far away.
> 46 | Climb back up to the ridge and walk on, now that the rain is stopping.
> 31 | Go down over the wet meadows into the sheltered Stone Valley.

== 48
# Under the Horn after the storm: in the cool wet air the moss at least dries no further (true for every moss value on the sheet); an ibex mother and two young on the wet wall; watching them pleases Pip (the clock already stands at afternoon after the storm, so it costs no more).
Under the Horn the ridge is broad and green. The rain has washed everything clean. In the cool air, at least, the moss stops drying out.

High up on the wet rock wall stand ibex, wild goats with big curved horns: a mother and two young. They climb where not even grass grows. Pip barks once. The ibex just look down, quite calm.

Ahead of you the ridge slopes down to the pass.
> 40 | Go down to the pass.
> 40 ! pip +1 | Watch the ibex with Pip, even though it is getting late.

== 49
# A hut on the high meadow halfway down: Cleo's aunt makes cheese, gives milk and points to the trough for the moss (time).
Halfway down stands a hut on the high meadow. In front of it a woman is stirring a big pot. It smells of warm milk. "My aunt," says Cleo. "She makes cheese."

The aunt gives you a cup of milk. Then she looks into your tin. "That moss is thirsty," she says, and points at the trough by the well.

Pip gets a cheese rind and chews it very seriously.
> 56 | Say thank you and walk straight on to the village.
> 56 ! moss =3, time +1 | Wet the moss in the trough and rest for a moment.
> 101 ? time <= 10 ! time +1 | Help the aunt with the cheese, even though it costs time.
> 101 ? time >= 11 | Help the aunt with the cheese, even though it costs time.

== 50
# At the foot of the snowfield: without the blanket the trousers are soaked but snow has soaked the moss too; with it the reader is dry; an icy meltwater brook to cross.
? lacks blanket ! moss =3
? lacks blanket | Your trousers are soaking wet. You check the tin. Snow has got inside and is melting. The moss is wet through again.
? has blanket | The blanket is wet, but you are dry. And so is the tin.

Meltwater gurgles out from under the snow and turns into a wide brook. It is shallow, but icy cold. On the far side a path leads down to Highmeadow.
> 57 | Wade across barefoot and let Pip jump over on his own.
> 57 ! pip +1 | Carry Pip across in your arms, so his paws don't get cold.
> 57 ? lacks blanket ! time +1 | Sit in the sun first, until your trousers are dry.

== 51
# A waterfall pool halfway down; Cleo shows the wooden water channel that once watered the orchard: down the brook (steep) or along the channel (flat, a long bend, time).
Halfway down, the brook falls into a round pool. The water is green and clear. From the pool a narrow wooden channel runs along the slope.

"That's our water path," says Cleo. "It brings water all the way to the orchard. Dan used to water the trees with it."

Pip drinks from the channel and sneezes, because the water is so cold.
> 58 | Climb on down beside the brook: steep, but short.
> 103 ? time <= 11 ! time +1 | Walk along the wooden channel: flat, but a long way round.
> 103 ? time >= 12 | Walk along the wooden channel: flat, but a long way round.

== 52
# Sitting still in the fog with Pip; after two hours it lifts and a cairn stood twenty steps away all along.
You sit down on a stone. Pip lies close beside you, as warm as a stove. It is very quiet. Only now and then something drips from a rock.

You wait a long time. You count to a hundred, and then again. Pip falls asleep and snores softly.

At last the fog grows lighter. And there, not twenty steps away, stands a cairn. You have to laugh. Pip wakes up and wags, as if he had known all along.
> 33 | Walk to the cairn and on uphill.

== 53
# Pip chases the marmots, who simply vanish into their burrows; he comes back proud with a muddy nose; scolding him costs trust. Waiting costs an hour (no more once it is afternoon).
? time <= 10 ! time +1
Pip shoots off. The marmots whistle and vanish into their holes, one after another. Pip sticks his nose into a hole and barks into it. Inside, all stays quiet.

You wait. And wait. At last Pip comes back with a nose full of earth. He looks very proud. Of course he has caught nothing.
> 42 | Wipe his nose and walk on.
> 42 ! pip -1 | Scold him, even though he will sulk.

== 54
# Waiting under a leaning boulder on a stone bench; the fog tears open for a moment and shows the row of cairns up to a small lake.
Under the boulder it is dry. Someone has built a bench of stones here. You sit down, and Pip lies on your feet.

The fog drifts past like slow smoke. Once a marmot whistles, very close, and Pip's ears go up.

Then the fog tears open for a moment. You see a long row of cairns, uphill all the way to a small lake. Quickly you learn the way by heart.
> 33 | Set off while you can still see the row in your mind.

== 55
# Gran's old summer hut: Pip lies in his old corner; on a nail hangs a small brass bell; goats and sheep follow a bell (this pays off in Highmeadow).
The hut is built of stones, and half the roof has fallen in. Pip runs inside and lies down in a corner, as if he had lain there a hundred times.

Gran's sheep is scratched over the door. This was Gran's summer hut. A small brass bell hangs on a rusty nail. You shake it. It rings bright and clear.

Gran once told you: goats and sheep follow a bell. Most of the time, anyway.
> 40 ! flag bell | Take the bell with you, because it is small and fits in your pocket.
> 40 | Leave the bell hanging where it has always hung.

== 56
# Arriving at the long goat stable at the top of Highmeadow; the latch is old (goats are in at night, if the latch holds); the grey orchard below.
The path ends at a long stable at the top edge of Highmeadow. Cleo rattles the stable door. "At night the goats sleep in here," she says. "If the latch holds."

From here you can see over the roofs. In the middle of the village stands the old orchard. The trees are grey and bare, with not one leaf and not one bud.

Cleo tugs at your sleeve. "Come on. Everyone is waiting for you."
> 64 | Go down to the village square with Cleo.
> 120 ? time <= 11 ! time +1 | First help Cleo get the goats into the stable.
> 120 ? time >= 12 | First help Cleo get the goats into the stable.

== 57
# The snowfield path ends at Highmeadow's beehives above the village; the bees hum with nothing to visit, because the orchard bears no blossom.
The path leads past brightly painted beehives. The bees hum tiredly round them. "Those are our bees," says Cleo. "They're looking for blossom. But our orchard doesn't flower any more."

Further down you see the roofs of Highmeadow. In the middle of the village stand grey trees without a single leaf.

Pip snaps at a bee and then thinks better of it.
> 64 | Run down to the village square with Cleo.

== 58
# The brook path ends at the little mill at the bottom of the village; the miller waves: everyone is waiting.
At the bottom of the village a little mill clatters. Its water wheel turns slowly. A man with flour in his beard waves to you. "There you are!" he calls. "Everyone is waiting for you."

From down here you can see the houses of Highmeadow climbing the slope. In the middle of the village stand grey trees without a leaf.
> 64 | Walk up to the village square with Cleo.

== 59
# Following the stream up through the fog to a small waterfall with wet rock beside it: tie the rope round Pip's chest and help him up from above, step by step; light the lantern to look for a better way; or take the slow grassy slope.
The stream leads you uphill, stone by stone. Then a small waterfall roars out of the fog ahead. Beside it the rock is wet and steep, but it has good footholds.

Pip looks up the rock and then at you. In the fog you can hardly see the footholds.

A little further off, a grassy slope goes up. It is flatter, but you don't know where it leads.
> 33 ? has rope | Tie the rope round Pip's chest and help him up from above, foothold by foothold.
> 119 ? has lantern | Light the lantern and see if there is a better way.
> 33 ? time <= 10 ! time +1 | Take the flat grassy slope, slowly and without seeing far.
> 33 ? time >= 11 | Take the flat grassy slope, slowly and without seeing far.

== 60
# The way round over wet loose stones after the storm: slow and slippery; Pip is cleverer and only steps on stones that do not wobble.
The loose stones are wet from the rain. They shine and slide. You walk as carefully as if the stones were eggs.

Pip is cleverer than you. He only steps on the big stones that don't wobble. After a while you simply follow him, step by step in his tracks.

White wisps of cloud rise from the valley, like steam from a pot.
> 48 | Follow Pip to the foot of the Horn.
> 48 ! pip +1 | Praise Pip loudly for every good stone, until he leads the way proudly.

== 61
# On the lower path a flock of sheep blocks the way; Pip remembers his old work and moves them on a sign; waiting costs time; bread lures them off.
Down in the meadow a big flock of sheep is grazing. They stand right in the middle of the path and have no plans to move.

Pip stops. His ears go up. He crouches a little, the way he did when he herded sheep with Gran. He looks at you. He is only waiting for your sign.
> 104 ! pip +1 | Give Pip a sign and let him move the flock aside.
> 42 ! time +1 | Wait until the sheep move on by themselves, even if it takes a while.
> 42 ? has bread ! drop bread | Lure the sheep off the path with your bread, though then it is gone.

== 62
# The pass stone: a stone as big as a wardrobe with a tin box and a book inside; first-timers write their name in the book (the reader writes theirs and Pip's); long ago someone scratched the same little sheep Gran paints; the view from the lookout rock shows here too, as in 105; then the same three ways.
In the middle of the pass stands a stone as big as a wardrobe. In a hole in the stone sits a tin box with a book inside. "That's the pass stone," says Cleo. "Anyone crossing the pass for the first time writes their name in it."

You write your name in the book. And next to it, a bit smaller: PIP.

Low down on the stone a little sheep is scratched, old and worn. Gran paints exactly that sheep on her jam jars.

? flag view | From the rock you saw all three ways. The brook path really is the quickest way to the village.
> 43 | Take the easy shepherds' path with Cleo, even though the sun dries the moss.
> 44 | Slide down the snowfield: fast, but you will get wet.
> 45 | Take the short, steep brook path, where the stones are slippery.

== 63
# At the end of the sunny ridge a cheeky jackdaw steals some of Tamo's cheese; laugh and go on, or give the rest to Pip (trust).
At the end of the ridge you rest on a warm stone. You unpack Tamo's cheese. Then a jackdaw lands beside you, black and cheeky, with pale eyes.

It tilts its head. You tilt your head. Snap! It has a piece of cheese in its beak and hops away. Pip barks, outraged.

One piece of cheese is left.
> 40 | Laugh at the jackdaw and climb on to the pass.
> 40 ! pip +1 | Give Pip the rest of the cheese before the jackdaw comes back.

== 99
# Pip leads through the fog on Jorin's whistle, nose to the ground; he stops at a fallen cairn: rebuild it for the next walker (time) or follow Pip on.
Pip hears the whistle and trots off, nose close to the ground. Every few steps he stops and waits until you can see him. Then he trots on.

Once you hear him panting, but you can't see him. You whistle again. At once he is back, wagging, as if it were a game.

Then he sits down in front of a heap of stones. The cairn here has fallen over. Pip sniffs at it and looks at you.
> 33 ? time <= 10 ! time +1, flag cairn | Build the cairn up again, so the next walker finds the way.
> 33 ? time >= 11 ! flag cairn | Build the cairn up again, so the next walker finds the way.
> 33 | Follow Pip on, because he knows the way even without cairns.

== 100
# Pip herds the brown goat back up the slope like in Gran's days; Cleo stares and wants to borrow him.
Pip crouches and runs in a wide curve round the goat. He doesn't bark. He just looks at her, very hard.

The goat bleats loudly. Then she turns and trots back up the slope to the others. Pip follows her until she is with the herd. Then he comes back and sits down beside you, as if nothing had happened.

Cleo stares at him. "He learned that from your gran?" she asks. "Can I borrow him some time?"
> 49 | Laugh and say that Pip is not for lending.

== 101
# Making cheese with Cleo's aunt; she looks at the clear sky and gives the second frost warning: after such a clear day frost often comes, then you cover young trees.
The aunt gives you a long wooden spoon. You stir the pot until your arm aches. The milk turns thick and soft, like pudding.

Pip sits beside the pot and waits. He knows perfectly well that something will drop soon.

The aunt looks up. There is not a cloud in the sky. "Such a clear day," she says. "A cold night often comes after it. Then you cover the young trees, or the frost gets them."

When you leave, she gives you a piece of cheese wrapped in a cloth.
> 56 | Say thank you and walk on to the village with Cleo.

== 102
# A second slide with Pip on the reader's lap on the blanket; Cleo cheers.
You stamp back up once more. Pip jumps onto your lap, and off you go.

The blanket whizzes over the snow. Pip's ears flap in the wind. He barks all the way down, for sheer joy. At the bottom you tip over and roll into the meadow.

Cleo claps her hands. "That was the fastest run this year!" she calls.

Pip licks the snow off your nose.
> 50 | Get up, shake off the snow and walk on.

== 103
# Along the wooden channel: one board has slipped and water spills down the slope; the reader and Cleo put it back, so the water reaches the orchard again (the dry ground only made the frost worse; sets channel: Cleo tells Dan at supper in 111).
! flag channel
The wooden channel runs along the slope, almost flat. The water gurgles along beside you.

Then you come to a place where a board has slipped. The water simply runs away down the slope, instead of on through the channel.

"So that's why the orchard ground is so dry!" cries Cleo. "That didn't help the old trees in the frost either." Together you take hold of the board and push it back. It is heavy and slippery. But then the water flows on again, down to the orchard.

Cleo beams. "We'll tell Dan."
> 56 | Follow the channel to the village.

== 104
# Pip moves the sheep off the path on a sign, the way he did for Gran; an old ewe lets him pass as if she knew him.
You raise your hand. Pip shoots off, crouching low. He runs in a wide curve round the flock, first this way, then that, without a single bark.

The sheep huddle together and trot to the side. The path is clear.

An old ewe stops and looks at Pip for a long time. Pip looks back. Then the ewe walks on, very slowly, as if she knew him.

Pip comes back with his tongue hanging out and his eyes shining.
> 42 | Praise him and walk on along the sheep track.

== 106
# Pip splashes in the lake and shakes himself dry all over the reader; a happy dog.
Pip wades into the shallow water. He snaps at the little waves. Then he simply lies down, right in the lake, and snorts happily.

When he comes out, he stands right next to you. You know what comes next. Too late! Pip shakes himself, and you are wet from top to bottom.

Pip looks happier than he has in ages. You have to laugh.
> 40 | Wring out your sleeves and climb up to the pass.

== 118
# Early on the sunny ridge a herd of chamois crosses the path; a trusting Pip stays at the reader's side, otherwise he barks once.
The sun is still low, and the ridge glows golden. Suddenly a whole herd of chamois leaps across the path. Chamois are small wild goats, brown, with little hooked horns.

? pip >= 2 | Pip stays close to you and just watches them go. He trembles with excitement, but he stays.
? pip <= 1 | Pip barks once, loudly. The chamois leap away, faster than you can see.

The last chamois is very small. It turns round once more, and then it is gone.
> 29 | Walk on along the ridge.

== 119
# The lantern shows old steps beside the waterfall; Pip goes ahead, the reader holds on to the rock; up in the fog.
The lantern makes a small golden ball of light in the fog. In the light you see old steps beside the waterfall. Someone cut them into the rock long ago.

Pip goes first, and you hold on to the rock. Step by step you climb up.

At the top Pip licks your hand, as if to say: well done.
> 33 | Follow the stream on uphill.

== 120
# Helping Cleo bring the goats into the long stable: the latches of the stable and of the garden gate are old (setting up the goat night); a trusting Pip helps; the brown goat with the crooked horn slips out again and two small ones follow her (so she can be in the vegetable garden in 65, and goats still roam the square in 64).
The goats don't want to go into the stable. They want to go everywhere except inside. Cleo pushes, you coax, and a brown goat with a crooked horn jumps onto a crate.

? pip >= 2 | Pip runs once round the herd. Then in they go, one after another. Only the brown one slips out again, and two little ones run after her.
? pip <= 1 | Pip would rather sit and watch. It takes a while, but in the end nearly all of them are in. Only the brown one slips out again, and two little ones run after her.

Cleo shuts the door with a piece of wire. "The latch is old," she says. "And the one on the garden gate is completely broken."
> 64 | Go down to the village square with Cleo.

# ---------------------------------------------------------------------------------------------------------------
# Chapter 3: Highmeadow, the village and the grafting.

== 64 chapter 3
# Highmeadow: the dead orchard and twelve young stems waiting; Dan on his bench; goats roam the square; dry moss shows; the reader wets the moss at the well (goats!), goes straight to Dan, or follows Pip. The time is raised to 11 (afternoon) if it is lower, and never lowered; chapter 2 caps it at 12.
? time <= 10 ! time =11
The village square of Highmeadow is paved with round stones. In the middle a well splashes. Behind it lies the old orchard, grey and bare.

Between the old trees stand twelve young stems in a row, as thin as broom handles. The cuttings will go on them.

Goats wander freely over the square. An old man sits on a bench. "That's Dan," says Cleo. "He knows everything about trees."
? moss == 1 | The tin feels warm. The moss is nearly dry.
? moss <= 0 | The tin is warm and light. The moss is quite dry.
? pip >= 2 | Pip lifts his nose and pulls towards the thickest of the grey trees.
> 65 | First wet the moss at the well, where the goats are wandering about.
> 68 ? time <= 11 | Take the tin straight to Dan.
> 69 ? time >= 12 | Take the tin straight to Dan.
> 67 ? pip >= 2 | Follow Pip and see what he has found at the old tree.
> 112 | First say hello to the people on the square, who are already waving.

== 65
# At the well the moss gets wet again, but a white goat comes for the green cuttings while Cleo needs help in the vegetable garden. Every way helps Cleo: shut the tin in the pack first (121), set Pip to guard it, lure the goat with Gran's bell, or leave the tin open on the well (the warned risk, 66).
! moss =3
You open the tin and hold the moss in the cold well water. It drinks until it drips.

Then you hear a bleat. A white goat trots up. Her eyes are fixed on the green cuttings. You remember Cleo's words: goats eat anything green.

At that very moment Cleo calls from the other side of the square: "Help! The brown one is in the vegetable garden!"
? pip >= 2 | Pip stands between you and the goat and looks at you. He is waiting for a word.
sign: eat anything green
> 121 | Close the tin, put it in your backpack and help Cleo.
> 70 ? pip >= 2 ! pip +1 | Tell Pip to guard the tin, and run to Cleo.
> 113 ? flag bell | Ring Gran's bell and lure the goat away from the well.
> 66 | Leave the tin open on the well, because you'll be right back.

== 66 end bad: The Goat Was Quicker
# Bad ending (gentle): the reader left the tin open on the well; while they help Cleo the white goat eats the cuttings; Dan laughs a little; home over the pass, Gran plans to bring new cuttings together.
You leave the open tin on the well and run. Together you chase the brown goat out of the vegetable garden. When you turn round, the white goat is standing at the well. She is chewing. A green twig hangs out of her mouth. The tin is empty.

Pip barks at her. The goat calmly goes on chewing.

Dan comes over and sighs. Then he laughs a little after all. "That one even eats hats," he says. "She ate my best one too."

The next day you walk home over the pass with Pip. Gran listens to it all. Then she says: "In winter we'll take new cuttings. And then we'll take them there together. My knee, you and me."

== 67
# Pip digs at the foot of the oldest dead tree and finds a thin green shoot from its living root; Dan kneels: the oldest tree in the village will get a cutting too. Reached from 64, 70, 112, 113 and 121 (Pip's trust 2 or more); the well is offered only while the moss is not yet wet (3).
! flag root
Pip runs to the thickest of the grey trees. He sniffs round the trunk and starts to dig. Earth flies.

"Pip, no!" you call. Then you see it too. Down at the root, half under old leaves, grows a thin green shoot.

Cleo fetches Dan. The old man kneels down slowly and strokes the shoot. "The root is still alive," he whispers. "This is the oldest tree in the village. We'll put a cutting on here too."

Pip sits beside it and looks very important.
> 68 ? time <= 11 | Go with Dan to his bench and show him the tin.
> 69 ? time >= 12 | Go with Dan to his bench and show him the tin.
> 65 ? moss <= 2 | First run to the well and wet the moss, even though there are goats.

== 70
# Pip guards the tin and the white goat thinks better of it, while the reader helps Cleo in the vegetable garden; then on to Dan, or after Pip to the old tree (67) if the root is not yet found.
Pip sits down in front of the tin. The white goat comes closer. Pip growls very softly, just once. The goat stops and thinks better of it.

Together you chase the brown goat out of the vegetable garden. Cleo laughs and wipes her hands on her trousers. "Thanks," she says.

The tin is still on the edge of the well. The moss in it is wet, and the cuttings are green.
> 68 ? time <= 11 | Take the tin to Dan.
> 69 ? time >= 12 | Take the tin to Dan.
> 67 ? no root | Follow Pip, who is sniffing at the thickest old tree.

== 68
# Dan, the old grafter with shaking hands, judges the cuttings by the moss (dry means brown under the bark, most are lost) and teaches the one rule with its reason: the green layer under the bark is where the tree grows, green to green; a cutting that got too dry has no green left (the sign stands in that plain line); by daylight the village children may help.
Dan has a white beard like wool. His hands shake a little as he opens the tin.
? moss >= 3 | "Green and fresh," he says. "As if they were cut today."
? moss == 2 | "Good," he says. "A bit tired, but good."
? moss == 1 | "These are thirsty," he says. "A few are limp."
? moss <= 0 | He shakes his head. "Too dry," he says softly. "They are brown under the bark. Most of them are lost."

Then he shows you how it is done. Cut the stem at a slant, and the cutting too. Lay the cuts together and tie them tight. "Under the bark is a thin green layer," he says. "That's where the tree grows. Green to green, only then do they grow together. A cutting that got too dry has no green left."
sign: Too dry
> 72 ? moss <= 0 | Try anyway with Dan, cutting by cutting.
> 73 ? moss >= 1 | Start with just Dan, slowly, while he explains every cut.
> 74 ? moss >= 1 | Fetch the village children to help: quicker, but wilder.
> 71 ? moss >= 1 | First show Dan the note stuck under the lid.

== 69
# Arriving at dusk: Dan judges the moss (dry means brown under the bark) and teaches green to green as the light goes; the children are at supper; the grafting must be done tonight by lamp or lantern light. Under the capped clock no reader comes here with moss 2, so there is no moss 2 line. The sign stands in Dan's plain lesson, as in 68.
Dan has a white beard like wool. Dusk is falling already, and his hands shake a little as he opens the tin.
? moss >= 3 | "Green and fresh," he says. "As if they were cut today."
? moss == 1 | "These are thirsty," he says. "A few are limp."
? moss <= 0 | He shakes his head. "Too dry," he says softly. "They are brown under the bark. Most of them are lost."

Then he shows you how it is done: cut at a slant, lay the cuts together, tie them tight. "Under the bark is a green layer," he says. "That's where the tree grows. Green to green, only then do they grow together. A cutting that got too dry has no green left."

"The children are at supper," says Cleo. "And tomorrow is too late for the cuttings."
sign: Too dry
> 72 ? moss <= 0 | Try anyway with Dan, cutting by cutting.
> 79 ? moss >= 1 | Start with Dan at once, in the last light.
> 71 ? moss >= 1 | First show Dan the note stuck under the lid.

== 72 end mixed: Too Dry
# Mixed ending: the cuttings dried on the way; Dan grafts them all anyway; in early summer Cleo writes that three of twelve have leaves; Dan already puts moss in the well; Gran fetches a new tin. (The English carries the German "schon mal" twice as "just in case".)
You work into the night. Dan cuts, and you hold and tie. But most of the cuttings are brown under the bark instead of green. Dan sets them all anyway.

In early summer Cleo writes you a letter. Three stems have got leaves. Three out of twelve.

"Three is better than none," she writes. "Dan says next year you'll bring the others. He has already put some moss to soak in the well, just in case."

Gran reads the letter twice. Then she takes a new tin down from the shelf, just in case.

== 73
# Grafting with Dan by daylight: he cuts with shaking hands and the first cut lies a little off; the reader must remember green to green and fix each one (slow), or tie fast.
Dan fetches a small knife, soft raffia for tying and a pot of tree wax. "The knife stays with me," he says. "You hold, and you tie."

He cuts the first stem at a slant, then the first cutting. His hands shake. You lay the cuts together. They look good. But they don't fit exactly.

Dan hands you the raffia and waits.
> 75 ! flag green | Slide the cutting to and fro until green lies on green, even if it takes a while.
> 76 | Tie it tight at once, because Dan has done this a thousand times.

== 74
# Cleo whistles up the village children and everyone wants to tie; Dan keeps the knife; a boy ties his cutting upside down: teach green to green first (slow) or let everyone start.
! flag kids
Cleo puts two fingers in her mouth and whistles. At once children come running from every lane, five, six, seven. They all want to help.

Dan laughs. "All right," he says. "I cut, you tie. The knife stays with me."

He cuts faster than you would think. Soon every child is holding a stem, a cutting and a roll of raffia. One boy ties his cutting on upside down, with the buds pointing down. The others giggle.
> 77 ! flag green, time +1 | Show every child how green lies on green, even if they all get impatient.
> 78 | Let everyone start tying at once, because fun and speed are what matter.

== 75
# Every cutting set green to green; Dan seals them with wax and tells that Gran grew up in Highmeadow: her trees came from these trees, and now they come back. Done by late afternoon (time 11).
You slide each cutting until the green edges lie exactly on each other. Then you tie them tight, as tight as a shoelace. Dan brushes wax over them, so no rain can get in.

At the seventh stem Dan nods. "You do it like your gran," he says.

You stare at him. "Gran lived here?"

"She grew up here," says Dan. "As children we picked apples here together. Her trees came from ours. And now ours come from hers."

By late afternoon the row is finished: twelve stems with white raffia and shiny wax.
> 80 ? flag root | Go with Dan to the old tree before it gets dark.
> 111 ? no root | Go to supper with Cleo, because the row is finished.

== 76
# Tying fast: the row is done quickly, by late afternoon (time 11); once Dan holds a stem to the light and grumbles that his eyes are old; some joints may not take.
You tie quickly and tightly. Dan cuts, you tie, Dan brushes on wax. It goes along nicely.

Only once does Dan hold a stem up to the light and mutter something into his beard. Then he shakes his head and carries on. "My eyes are old," he says. "I can't see it so clearly any more."

By late afternoon the row is finished: twelve stems with white raffia. Pip sniffs at every single one, as if he were counting them.
> 80 ? flag root | Go with Dan to the old tree before it gets dark.
> 111 ? no root | Go to supper with Cleo, because the row is finished.

== 77
# The children learn green to green as a chant (a new English rhyme of the same warmth); the boy ties his cutting again the right way up; done by evening (time 12). The chalked kind names come only from Gran's note in 71.
You take the first child by the hand and show them. The green layer, very thin under the bark. "Green to green," you say.

Soon everyone is saying it. Then they sing it: "Green to green, or no leaves are seen!" Dan laughs so hard that his beard wobbles.

The boy ties his cutting again, the right way up this time.

By evening twelve stems with raffia and wax stand in the row. And nobody can get the song out of their head.
> 80 ? flag root | Go with everyone to the old tree before it gets dark.
> 111 ? no root | Go to supper with Cleo, because the row is finished.

== 78
# Everyone ties as they like: fast and funny, Pip gets wrapped in raffia like a parcel; some cuttings sit crooked and Dan sighs once; the reader can still teach green to green and have all tie again (time).
Everyone starts tying. Raffia flies, wax drips, everyone talks at once. A girl wraps Pip in a long strip of raffia, like a parcel. Pip lets her, but he looks offended.

Some cuttings sit crooked. A few knots are loose. But everyone is laughing, and after an hour the row is finished.

Dan walks along the row and says nothing. Only at one stem does he sigh softly.
> 80 ? flag root | Go with everyone to the old tree before it gets dark.
> 111 ? no root | Go to supper with Cleo, because the row is finished.
> 77 ! flag green, time +1 | Show the children green to green now, and everyone ties again.

== 79
# Grafting at dusk: Cleo holds Dan's old flickering lamp; the cuts are hard to see; the lantern shows green to green, without it the reader feels the edges (slow), or ties fast before it is dark.
Dan fetches the knife, raffia and wax. Cleo brings his old oil lamp. It flickers and makes more shadow than light. "The knife stays with me," says Dan. "You hold, and you tie."

He cuts the first stem at a slant, then the first cutting. You lay the cuts together. In this light you can hardly see whether green lies on green.
> 81 ? has lantern ! flag green | Hold your lantern close and slide until green lies on green.
> 81 ? lacks lantern ! flag green, time +1 | Feel with your fingers until the edges match exactly, even if it takes a while.
> 82 | Tie quickly, before it is completely dark.

== 81
# Done green to green by the light at hand; Dan is pleased and tells that Gran grew up in Highmeadow.
Cutting by cutting, you slide them until the edges lie exactly on each other. Then you tie them tight, and Dan brushes wax over them.

"You do it like your gran," Dan says softly. "She grew up here, you know. As children we picked apples here together. Her trees came from ours."

When the last stem is finished, the stars are already out.
> 80 ? flag root | Go with Dan and Cleo to the old tree.
> 111 ? no root | Go to supper with Cleo, because the row is finished.

== 82
# Tied fast in the dark: done before night, but nobody could see the green; Dan says nothing.
You tie as fast as you can. Dan cuts and brushes on wax. Cleo holds the lamp until her arms ache.

When the last stem is finished, it is completely dark. Nobody can see any more whether everything sits right. Dan says nothing. He just wipes his knife.

Pip yawns so loudly that Cleo has to laugh.
> 80 ? flag root | Go with Dan and Cleo to the old tree.
> 111 ? no root | Go to supper with Cleo, because the row is finished.

== 80
# At the oldest tree: Dan grafts a spare piece left over from the twelve cuttings onto the shoot Pip found. In the dark (from 81 or 82: time 12 or 13, never with the children) Cleo holds the lamp up; from 77 (time 12, children, still light) and from 75, 76, 78 (time 11) there is no lamp line.
? time >= 12 and no kids | Cleo holds the lamp up high.

Dan still has a leftover piece of cutting. He sets it on the green shoot at the old tree. You hold, and you tie. Pip watches as if he were on duty.

"There," says Dan, and pats the old bark. "Now you've got something to do again, old friend."

He means the tree. But Pip wags anyway.
> 111 | Go to supper with Dan and Cleo.

== 83
# Night falls clear and still, and it gets icy cold: Dan warns that frost comes tonight and fresh cuts cannot stand it; blanket, straw, a lantern watch, or sleep and hope (the warned risk). Reached only from 111, so the time is already 12 or 13.
It has got dark. The sky is clear, and the stars are twinkling. Not a breath of wind stirs, and it is getting icy cold.

Dan lifts his nose like Pip. "Clear night, cold night," he says. "Tonight the frost comes, just like a week ago. Fresh cuts can't stand it."

Cleo rubs her arms. "There's straw in the barn," she says. "But it's a lot to carry."
? pip >= 2 | Pip leans against your leg. He is tired, but he stays with you.
? pip <= 1 | Pip yawns and trots over to the warm kitchen.
sign: Tonight the frost comes
> 84 ? has blanket | Lay your blanket over the fresh cuts.
> 85 | Carry straw from the barn with Cleo, even though it takes a while.
> 86 ? has lantern | Keep watch with your lantern and wake everyone if it freezes.
> 87 | Go to bed and hope that Dan is wrong.

== 84
# The blanket covers half the row and Cleo brings old sacks for the rest; the grafts are safe from frost.
You spread your blanket over the row. It covers half of it. Cleo brings old potato sacks for the rest. Together you pin everything down with sticks, so nothing slips.

Now the row looks like a long caterpillar, fast asleep.

Then Cleo points at the garden gate.
> 88 | Go to the garden gate with Cleo.

== 85
# Carrying straw takes an hour (time +1, at most to 13, night), but every stem gets a thick straw hat; safe from frost.
? time <= 12 ! time +1
You carry straw, one armful after another. The barn is far away, and the straw scratches. After an hour every stem wears a thick straw hat.

Cleo laughs. "They look like twelve little scarecrows."
? pip >= 2 | Pip carries a tuft of straw in his mouth too. He drops it somewhere, but he is helping.

Then Cleo points at the garden gate.
> 88 | Go to the garden gate with Cleo.

== 86
# The lantern watch: at midnight the grass turns white with frost; the big bell at the well calls the village.
! time =13
You sit down with your lantern at the edge of the garden. Dan brings you a second jacket. The stars twinkle, and it gets colder and colder.
? pip >= 2 | Pip curls up on your feet. That keeps them warm.

At midnight the grass suddenly glitters white. Tiny needles of ice cover every blade. The frost is here!

A big bell hangs at the well. People ring it to call the village when there is a fire or hail.
> 89 | Ring the bell at the well, and the whole village will wake up.

== 87 end mixed: Frost in the Night
# Mixed ending: the reader sleeps; the frost turns the fresh cuts dark; in early summer four of twelve have leaves; Gran: four more than before.
You sleep deeply in Cleo's house, under a thick quilt. Outside it grows still and cold.

In the morning all the grass is white. The fresh cuts on the stems have turned dark. Dan walks along the row and says nothing for a long time.

In early summer Cleo writes you a letter. Four stems have got leaves. Four out of twelve.

"Dan says frost is the worst guest a garden can have," she writes. "Next year we'll cover them. Will you come back?"

Gran folds up the letter and smiles. "Four old trees live again," she says. "Four more than before."

== 88
# The garden gate has no latch and goats sometimes get out at night (young bark is like cake to them): rope, the heavy cart (time), Pip on guard (trust), or nothing.
The garden gate hangs crooked. Its latch has broken off. Over in the stable the goats are bleating.

"Sometimes they get out at night anyway," says Cleo. "And to a goat, young bark is like cake."
? pip >= 2 | Pip sits down in front of the gate, as if he knows what this is about.
> 90 ? has rope | Tie the gate shut with your rope.
> 90 ! time +1 | Push the heavy handcart in front of the gate with Cleo, even though it takes a while.
> 91 ? pip >= 2 | Ask Pip to guard the gate all night.
> 92 | Leave the gate as it is, because the goats are in the stable.

== 89
# The bell wakes Highmeadow: everyone brings blankets, sacks and tablecloths; small smoky fires beside the row; Dan tells stories till dawn.
Clang, clang, clang! Windows open, doors bang. Soon the whole village is standing in the orchard, in nightclothes with coats on top.

"Frost!" you call, and point at the white grass. You don't need to say more.

Everyone brings what they have: blankets, sacks, tablecloths. A man with flour in his beard covers a stem with his apron. Beside the row they light small fires that smoke more than they burn. The smoke lies over the garden like a warm blanket.

Dan tells stories until it gets light.
> 110 | Stay awake till morning and listen to Dan.

== 90
# Morning after the frost with the gate shut: the row is safe under its covers and two goats stand outside looking offended.
! time =14
In the morning the grass is white with frost. But under their covers all the stems are unharmed. The gate is still shut. Outside stand two goats, looking offended.
? flag kids | All the children come running to look.

Dan walks along the row, stem by stem. Then he pats you on the shoulder. "Now all we have to do is wait," he says.
> 107 | Help Dan take the covers off the stems.

== 91
# Pip guards the gate all night in a straw nest, and the reader sleeps right beside him under Dan's old coat (the blanket may be on the row, so the coat serves every way); Dan looks in on them twice in the night; one bleat, one deep bark; at dawn two goats stand outside, offended. Time 13 here raises 12 or keeps 13 (88 is never later than 13).
! time =13
Pip lies down across the gate. Cleo brings straw, and you build him a warm nest. Dan brings an old coat for you both. Then you sleep right beside Pip in the straw. Dan looks in on you twice in the night.

Once in the night a bleat wakes you, then a short, deep bark. After that, all is quiet.

In the morning Pip is still lying in front of the gate, his head on his paws. Outside stand two goats, looking offended. In the garden every stem is unharmed.

Dan scratches Pip behind the ears. "We haven't had a guard like that for a long time," he says.
> 108 | Say goodbye to Cleo and Dan, because Pip has earned a reward.

== 92
# With the gate open two goats get in at night and nibble three stems before the reader and Cleo chase them out; Dan waxes the bitten ones again.
! time =13
! flag goats
In the middle of the night a bleat wakes you. You run outside. Two goats are standing in the garden, nibbling the stems. You and Cleo chase them out.

In the morning Dan counts. Three stems are missing a piece of bark, just below the cutting. He brushes wax over them again. "Maybe they'll make it anyway," he says.

Then all he says is: "Goats." And he shakes his head.
> 109 | Help Dan mend the gate, then say goodbye.

== 93 end good: Twelve out of Twelve
# Good ending (the best craft): fresh moss (2 or more), every cutting green to green, the row covered and the gate shut, without the children: all twelve grow, and Dan says why in the letter (moss, green to green, a cover on the frost night: blanket and sacks or straw, both called "covers" in 90 and 107, and the shut gate); Pip's root (if found) takes too; Gran wants to go and see.
In early summer a letter comes from Highmeadow. Cleo has painted a picture: twelve stems, and on each one a green leaf.

"All twelve are growing!" she writes. "Dan says: fresh moss, green to green, a cover on the frost night and a gate that stays shut. He hasn't seen that in fifty years."
? flag root | "And your cutting on the old tree is growing too!"

Gran reads the letter twice. Then she blows her nose, for quite a long time. "In autumn we'll go there," she says. "Knee or no knee. I want to see my old kinds growing again, where I picked apples as a child."

Pip lies under the table and wags so hard that his tail thumps on the floor.

== 94 end good: The Old Tree
# Good ending (what Pip did): the shoot Pip found on the oldest tree has taken: the old tree lives on with a cutting from Gran's tree; Gran sat under it as a child. Reached with the root when the row was not perfect: green to green but tired moss (1), or not green to green.
In early summer a letter comes from Highmeadow, and inside lies a small green leaf.

"This is from the old tree," writes Cleo. "The shoot Pip found has grown together with its cutting. The oldest tree in the village lives on, with a cutting from your gran."
? flag green | "Not all of the row is growing," she writes. "A few were probably too tired from the long journey."
? no green | "Not all of the row is growing, but most of it is," she writes.

Gran holds the leaf up to the light. "I sat under this tree as a child," she says softly.

That evening Pip gets a double helping. He knows exactly why.

== 95 end good: A Garden Full of Children
# Good ending (who helped): the children grafted green to green; with fresh moss (2 or more) eleven of twelve grow, with tired moss (1) nine; each child waters a tree and they still sing the song; Pip's root named if found.
In early summer a fat letter comes from Highmeadow. Inside are seven notes from seven children.

"My tree has three leaves!" says the first. "Mine has four!" says the second. On the last one is a picture: a stem, tied on the right way up.
? moss >= 2 | Cleo writes: "Eleven out of twelve are growing!"
? moss <= 1 | Cleo writes: "Nine out of twelve are growing. A few were probably too tired from the long journey."

"Every child waters their own tree now," she writes. "And they all still sing the song. Dan puts his hands over his ears, but he laughs."
? flag root | "And your cutting on the old tree is growing too!"

Gran pins the notes to the kitchen cupboard. They stay there all summer.

== 96 end good: The Night of Lanterns
# Good ending (helping the whole village): since the frost night a lantern hangs at the well and someone keeps watch on every clear night; how many grafts grow reads green and the moss (eleven of twelve, with Dan's dry reason that one just would not, only with green and moss 2 or more; else nine); Pip's root named if found.
In early summer a letter comes from Highmeadow.

"Ever since the frost night, a lantern has hung at our well," writes Cleo. "On every clear night somebody keeps watch. Everybody does it now, even Dan."
? flag green and moss >= 2 | "And the trees? Eleven out of twelve are growing! One just didn't want to, says Dan. That happens."
? flag green and moss <= 1 | "And the trees? Nine out of twelve are growing. A few were probably too tired from the long journey."
? no green | "And the trees? Nine out of twelve are growing. Dan says next time green to green, and then all of them will."
? flag root | "And at the old tree, where Pip dug, the cutting is growing too!"

Gran nods slowly. "We used to do that too," she says. "And Dan fell asleep every single time."

== 97 end good: Nine out of Twelve
# Good ending (a good start): nine of twelve grow; the cause shows (goats, then Dan's new latch from 109 keeps them out; green not quite to green; or tired cuttings); Pip's root named if found (only on the goat way, 116); Gran thinks of apple sauce.
In early summer a letter comes from Highmeadow. "Nine out of twelve are growing!" writes Cleo. "Nine trees with the old kinds. Dan says that's a good start."
? flag goats | "The goats had nibbled three," she writes. "Dan says no goat will ever get past his new latch."
? no goats and no green | "On a few, the green didn't lie quite on the green," she writes. "Dan says everybody has to learn that some time."
? no goats and flag green | "A few were probably too tired from the long journey," she writes.
? flag root | "But at the old tree, where Pip dug, the cutting is growing!"

Gran reads the letter and smiles. "Nine," she says. "Do you know how much apple sauce that will make one day?"

Pip licks his lips. He always listens carefully when someone says apple sauce.

== 98 end good: Pip's Night Watch
# Good ending (what Pip did): the children now call it Pip's Gate and the goats still keep away; how many grafts grow reads green and the moss (eleven of twelve, one just would not, only with green and moss 2 or more; else nine); Pip's root named if found.
In early summer a letter comes from Highmeadow. Inside is a drawing: an old dog in front of a gate, and behind the gate lots of little trees.

"The children call it Pip's Gate now," writes Cleo. "And the goats still keep well away from it."
? flag green and moss >= 2 | "Eleven out of twelve are growing. One just didn't want to. Dan is still very proud of you two."
? flag green and moss <= 1 | "Nine trees are growing. A few were probably too tired from the long journey."
? no green | "Nine trees are growing. Dan says next time green to green, and then all of them will."
? flag root | "And on the old tree Pip found, the cutting is growing too!"

Gran shows Pip the drawing. Pip sniffs it and yawns. He knows what he looks like.

== 71
# Gran's note under the lid names the old kinds (invented names) and asks Dan to put one by the well where it stood; Dan reads it out and smiles; Cleo chalks the names. Sets note: Gran asks after the tree at the well in 114 to 117.
! flag note
A note is stuck under the lid. On it, in Gran's scratchy writing, it says: "For Dan." Below that are names. Bee Corner. Winter Lantern. Little Sourpot. And nine more.

"These are the old kinds," says Dan. "One for each cutting." He reads on and smiles. "It says here: please put the Bee Corner by the well. That's where it used to stand."

Dan shakes his head. "Your gran forgets nothing."

Cleo fetches chalk and writes a name on every stem.
> 73 ? time <= 11 | Start with just Dan, slowly, while he explains every cut.
> 74 ? time <= 11 | Fetch the village children to help: quicker, but wilder.
> 79 ? time >= 12 | Start with Dan at once, in the last light.

== 111
# Supper at Cleo's house in the evening (time raised to 12 if it was 11): soup, Dan comes too, Pip under the table; if the reader mended the channel (103), Cleo tells Dan and he is glad; Cleo's father looks at the very clear sky and says it was just as clear a week ago (the frost warning before the night).
? time <= 11 ! time =12
At Cleo's house there is potato soup with bacon. Dan comes too and sits by the window. Pip lies under the table, where somehow bits of bread keep falling down.
? flag channel | Cleo tells Dan about the wooden channel. "You pushed the board back?" he asks. "Then the garden will get water again at last."

Cleo's father looks out of the window. The stars are already out over the Horn. There is not a cloud to be seen. "It was this clear a week ago too," he says quietly.

Dan puts down his spoon. All at once everyone is quiet.
> 83 | After supper, go out into the garden with Dan once more.

== 112
# The people on the square greet the reader; the baker Anna gives pretzels to the reader and Pip and shows the big bell at the well, rung for fire, hail or frost; Pip's root (67) is offered here too.
People come closer. A woman in a white apron presses a warm pretzel into your hand. "I'm Anna, the baker," she says. "And one for the dog." Pip swallows his pretzel almost whole.

Anna points at the well. A big bell hangs there on a wooden frame. "We ring it when there's a fire or hail," she says. "Or when frost comes. But a week ago nobody noticed the frost."

A few goats circle round you and sniff at your backpack.
> 68 ? time <= 11 | Take the tin straight to Dan.
> 69 ? time >= 12 | Take the tin straight to Dan.
> 65 | First wet the moss at the well, where the goats are wandering about.
> 67 ? pip >= 2 | Follow Pip, who is sniffing at the thickest old tree.

== 113
# Gran's bell: the white goat trots after the sound, away from the tin, while the reader helps Cleo in the vegetable garden; then on to Dan, or after Pip to the old tree (67) if his trust is 2 or more and the root is not yet found.
You take Gran's bell out of your pocket and ring it. Ding, ding, ding. The white goat lifts her head. Then she trots after the sound, away from the well.

You keep ringing and walk slowly to the vegetable garden. Now the brown goat comes too, and both of them follow you like chicks. Cleo laughs so much that she has to sit down.

"I need a bell like that too," she says.

The tin is still on the edge of the well. The moss in it is wet, and the cuttings are green.
> 68 ? time <= 11 | Take the tin to Dan.
> 69 ? time >= 12 | Take the tin to Dan.
> 67 ? pip >= 2 and no root | Follow Pip, who is sniffing at the thickest old tree.

== 121
# The careful way at the well: the reader shuts the tin, puts it in the pack and helps Cleo in the vegetable garden; the white goat gets nothing; then on to Dan, or after Pip to the old tree (67) if his trust is 2 or more and the root is not yet found.
You press the lid shut and put the tin in your backpack. The white goat is too late. She sniffs at the backpack straps and bleats, disappointed.

Then you run to Cleo with the backpack. Together you chase the brown goat out of the vegetable garden. Cleo laughs and wipes her hands on her trousers. "Thanks," she says.

In the backpack the moss is wet, and the cuttings are green.
> 68 ? time <= 11 | Take the tin to Dan.
> 69 ? time >= 12 | Take the tin to Dan.
> 67 ? pip >= 2 and no root | Follow Pip, who is sniffing at the thickest old tree.

== 107
# Farewell in the morning with the gate shut: Dan gives a little wooden apple he carved; give Cleo Gran's bell, or promise to come back in autumn.
You and Dan take the covers off the stems. Underneath, the wax shines in the sun.

Then it is time to say goodbye. Dan gives you a small wooden apple that he carved himself. "For your gran," he says.

Cleo walks with you to the edge of the village. She scuffs her foot and looks at her shoes.
> 114 ? flag bell | Give Cleo Gran's bell, so she can call her goats.
> 114 | Promise Cleo that you will come back in autumn.

== 108
# Farewell after Pip's night watch: the children all want to stroke the hero; Dan gives Pip a sausage; Pip is tired and proud on the way up.
! time =14
When the children hear what Pip did, they all want to stroke him. Pip lets them scratch him until he rolls over with all four legs in the air.

Dan brings a sausage and holds it out to Pip. "For the guard," he says solemnly. Pip takes it very carefully, as if he knew it was an honour.

Cleo walks with you to the edge of the village. On the way up Pip keeps stopping. He is very tired and very proud.
> 115 | Go home over the pass with Pip.

== 109
# Mending the gate with Dan after the goat night; Dan is not cross, he has wanted to mend it for ten years; Cleo promises to watch the bitten stems.
! time =14
Dan fetches a hammer, nails and a new board. You hold, and Dan hammers. Soon the gate has a new latch, as thick as an arm.

"I've wanted to mend this gate for ten years," says Dan. "Now at last I've got a reason."

Cleo promises to look at the nibbled stems every day. Then she walks with you to the edge of the village.
> 116 | Go home over the pass with Pip.

== 110
# The morning after the lantern night: the frost melts in the sun, every graft is safe under the village's blankets; breakfast in the orchard; Dan hangs the reader's lantern at the well, to stay there for the next frost night.
! time =14
! drop lantern
When the sun comes up, the whole garden glitters. Then the frost melts, and under the blankets and tablecloths every stem is unharmed.

Anna the baker brings a basket of pretzels. Everyone has breakfast right in the middle of the orchard, tired and happy. Pip goes from one person to the next, collecting bits of pretzel.

Dan takes your lantern and hangs it at the well. "It stays here now, for the next frost night," he says. "If you want it back, you'll have to come and fetch it."
> 117 | Say goodbye to everyone and go home with Pip.

== 114
# Home in Gran's kitchen: the reader tells all (green to green, the children's song or the children's raffia, the old tree, Gran's note, each if it happened); then a few weeks of waiting. The router: children and green to green go to 95; without the children, green to green with fresh moss (2 or more) goes to 93, with or without the root; otherwise the root goes to 94 and the rest to 97. The sheet's time is set to 15, "Home again" (the way home takes more than a day, so the word names no day).
! time =15
Gran is waiting at the garden gate. In the kitchen you tell her all about the pass, Cleo and Dan. Gran holds the wooden apple in both hands.
? flag green | With two twigs you show her how green lies on green. "Exactly like that," says Gran.
? flag kids and flag green | You sing her the children's song. The second time, Gran sings along.
? flag kids and no green | You tell her how a girl wrapped Pip in raffia like a parcel. Gran laughs and laughs.
? flag root | You tell her about the old tree and what Pip found. Gran goes very quiet.
? flag note | "And the Bee Corner?" asks Gran. "Dan is planting it by the well," you say. She smiles, content.

Then comes the waiting, for a few weeks.
> 95 ? flag kids and flag green | Wait for Cleo's letter.
> 94 ? flag kids and no green and flag root | Wait for Cleo's letter.
> 97 ? flag kids and no green and no root | Wait for Cleo's letter.
> 93 ? no kids and flag green and moss >= 2 | Wait for Cleo's letter.
> 94 ? no kids and flag green and moss <= 1 and flag root | Wait for Cleo's letter.
> 97 ? no kids and flag green and moss <= 1 and no root | Wait for Cleo's letter.
> 94 ? no kids and no green and flag root | Wait for Cleo's letter.
> 97 ? no kids and no green and no root | Wait for Cleo's letter.

== 115
# Home in Gran's kitchen: the reader tells of Pip's night watch; Gran asks after the tree at the well if the note was read; Gran gives Pip the best place by the stove; a few weeks of waiting. Time 15, "Home again".
! time =15
Gran is waiting at the garden gate. Pip runs to her and presses his head against her knee.

In the kitchen you tell her everything. When you tell her about Pip's night watch, Gran looks at him for a long time. "You old guard," she says. "You learned that with the sheep."
? flag note | "And the Bee Corner?" asks Gran. "Dan is planting it by the well," you say. She smiles, content.

Pip gets the best place by the stove. Then comes the waiting, for a few weeks.
> 98 | Wait for Cleo's letter.

== 116
# Home in Gran's kitchen: the reader tells of the goat night; Gran laughs and tells of a goat that once ate her washing; she asks after the tree at the well if the note was read; a few weeks of waiting. Time 15, "Home again".
! time =15
Gran is waiting at the garden gate. In the kitchen you tell her everything, and about the goats in the night too.

Gran laughs. "Goats!" she says. "When I was your age, a goat ate all my washing off the line. The socks too."
? flag note | "And the Bee Corner?" asks Gran. "Dan is planting it by the well," you say. She smiles, content.

Then she is serious again. "Three nibbled. We'll see if they make it." Now comes the waiting, for a few weeks.
> 97 | Wait for Cleo's letter.

== 117
# Home in Gran's kitchen: the reader tells of the bell and the night of the whole village; Gran remembers ringing that bell as a girl; she asks after the tree at the well if the note was read; a few weeks of waiting. Time 15, "Home again".
! time =15
Gran is waiting at the garden gate. In the kitchen you tell her about the bell at the well. And about the night when the whole village kept watch.

Gran lays her hand on yours. "That bell," she says. "I rang it once too, as a girl. For hail." She smiles. "And now your lantern hangs there."
? flag note | "And the Bee Corner?" asks Gran. "Dan is planting it by the well," you say. "Right next to your lantern." She smiles, content.

Then comes the waiting, for a few weeks.
> 96 | Wait for Cleo's letter.
