# Over the Pass. Trial for the G28 draft: chapter 1 and the start of chapter 2.
# Format: see ../format.md. Written anew from the German file, not translated line by line.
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
count time 1..12 start 1 shown Time: Day 1, dawn | Day 1, morning | Day 1, noon | Day 1, afternoon | Day 1, evening | Day 1, late evening | Day 1, night | Day 2, dawn | Day 2, morning | Day 2, noon | Day 2, afternoon | Day 2, evening
count moss 0..3 start 3 clamp shown Moss: dry | nearly dry | damp | wet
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
chapter 1: The Valley
chapter 2: The Pass

== 1 chapter 1
There was frost in the night. In the morning a messenger from Highmeadow stands in Gran's kitchen. “The frost got our apple trees,” he says. “The old kinds are gone.”

Gran takes a tin box down from the shelf. Inside lie thin twigs packed in wet moss. “Cuttings from our old trees,” she says. “In Highmeadow they can graft them onto young trees. Then the old apples live on. The cuttings last three days, if the moss stays wet.”

The messenger has twisted his ankle, and Gran's knee is too bad for the pass. She looks at you. “You know the way to the hut. And Pip knows you.”

Under the table Pip lifts his head. He is Gran's old dog, and his tail is already wagging.
> 2 | Ask Gran about the ways over the mountain.
> 3 | Say you know the way, and go and pack.

== 2
Gran spreads her old map on the table. “There are three ways up to the Saddle Hut,” she says.

“The river road is long but friendly. You meet people, and Ama takes you over the river on her ferry.

The gorge path is short. But it rained last night. The boards of the bridge will be wet, and one of them is rotten.

The old mine tunnel goes right through the mountain. It is the shortest way, but it is pitch dark in there. Don't go in without a light. And remember: fresh air always comes from the way out.”

She folds the map. “Be at the hut by evening. Tamo runs it, and she is waiting for you.”
> 3 | Go and pack.
> 3 ! flag advice | Ask Gran which way she would take.

== 3
Four things lie on your bed: a rope, a lantern, a loaf of bread and a warm blanket. The tin with the cuttings goes on top.

You try them every way you can. Three things fit in the backpack. The fourth does not.

? flag advice | You still hear Gran's answer: “Me? I'd take the river road. Long isn't bad.”

Outside, Pip barks. He wants to go. Which thing stays at home?
> 4 ! take lantern, take bread, take blanket | The rope stays here.
> 4 ! take rope, take bread, take blanket | The lantern stays here.
> 4 ! take rope, take lantern, take blanket | The bread stays here.
> 4 ! take rope, take lantern, take bread | The blanket stays here.

== 4
? time <= 1 | Gran walks you to the garden gate and hugs you hard. “Keep the moss wet,” she says.
? time >= 2 | You are back at the signpost. The sun is higher than before.

At the end of the village stands the old signpost. One arm points to the river, one to the gorge, one to the tunnel in the mountain. The pass lies beyond all three. At the very top the Horn sticks up into the sky, as pointed as a nose.

? flag advice | You think of Gran's words: long isn't bad.

Pip sits down next to you and waits.
> 5 | Take the river road.
> 12 | Take the gorge path.
> 19 ? has lantern | Go to the old tunnel.

== 5
The river road runs through meadows. The river is brown and fast after the rain. Pip sniffs every fence post.

Round a bend you hear a lamb crying. It is stuck in a bramble bush down on the bank, and the water is already lapping at its legs.

Up on the road stands an old shepherd with a crook. He has to keep the rest of the flock together. “Will you help me?” he calls. “I'm Jorin. With my old knees I can't get down there.”
> 6 | Help him.
> 8 | Wave to him and walk on.

== 6
The bank is steep and slippery. The lamb kicks in the thorns. Pip lies flat in the grass and whines softly.

Jorin points his crook at a thick root. “You can hold on to that,” he says. “But those thorns are nasty.”

You pull your jacket tight. How do you get down?
> 7 ? has rope | Tie the rope to the root and let yourself down on it.
> 7 ! time +1, moss -1 | Climb down without a rope, very slowly.

== 7
! flag jorin
Together you pull the lamb out of the thorns. It bleats crossly and runs to its mother. Jorin laughs.

“Thank you,” he says. “I've nothing to give you. But I'll teach you something.” He puts two fingers in his mouth and whistles: long, short, long. Pip's ears shoot up. “That's how we call dogs round here. Every dog in the valley knows it.”

Then he points up at the Horn. “One more thing. When the Horn wears a hat of cloud, keep off the ridge. A storm is coming.”
> 8 | Walk on to the ferry.
> 8 ! moss =3 | First wet the moss in the stream.

== 8
! time +1
The ferry lies at the river: a wide raft on a thick rope. But it is on the far bank. A bell hangs on a post, and you ring it.

A woman with a grey plait comes out of a little house. She pulls the ferry across, hand over hand. “I'm Ama,” she says. “If you want to cross, you pay. I don't want money. I take bread, or a song.”

She winks at you. Pip has already jumped onto the raft.
> 9 ? has bread ! drop bread, flag ama | Give her your bread.
> 9 | Sing her a song.
> 9 ! flag ama | Offer to pull the ferry yourself. It is hard work.

== 9
The ferry rocks, and the water gurgles under the boards. Ama tells you about her sister Tamo, who keeps the Saddle Hut up above.

? flag ama | “Say hello to Tamo from me,” says Ama. “Tell her: the heron is back. Then she'll know you come from me.”
? flag jorin | When you tell her about Jorin's lamb, Ama laughs. “Old Jorin! When he whistles, the cows look up in the next valley.”

On the far bank the larch wood begins. A steep path goes straight up. Next to it a gentle track winds up in many bends. Pip is old, and the steep path is hard for him.
> 10 | Take the steep path.
> 10 ! time +1, moss -1, pip +1 | Take the gentle track with the bends.

== 10
It is quiet in the larch wood. Only a woodpecker knocks somewhere. Suddenly a hare jumps across the path. Pip barks once and is gone, deep into the bushes.

You call. Nothing. Far off, twigs snap.

Pip is old. But when he sees a hare, he forgets that.
> 11 ? flag jorin | Whistle Jorin's call: long, short, long.
> 11 ! time +1, moss -1 | Call him and wait.
> 11 ! pip -1 | Walk on. He'll find you.

== 11
The wood ends. In front of you lies a steep alpine meadow. Up above, in a dip between two peaks, stands the Saddle Hut. Smoke rises from the chimney.

Pip is back with you. He is panting and looks very pleased with himself.

Beside the path a spring bubbles out of the rock. The water is icy and clear.
> 25 | Go straight up to the hut.
> 25 ! moss =3, time +1, pip +1 | Rest at the spring. Pip drinks, and the moss gets wet.

== 12
! moss =3
The gorge path is narrow. On one side the rock drops away, and far below the stream thunders. Fine spray blows in your face. It even makes the moss in the tin wet again.

Then comes the bridge. It is only a few boards wide, with a rope for a rail. The boards shine with wet. In the middle, one has a long split.

You hear Gran's voice in your head: “Never run on wet wood.”

Pip stops and looks at you.
sign: Never run on wet wood
> 14 ? has rope | Tie yourself to the rail with the rope and cross.
> 15 | Crawl across on your hands and knees.
> 13 | Run across fast, before you get scared.
> 4 ? time <= 1 ! time +1 | Go back to the signpost.

== 13 end bad: Into the Water
You run. On the third step something snaps. The split board breaks, and you slip down between the ropes.

Splash! Under the bridge lies a deep, calm pool. The water is cold, but nothing hurts. You paddle to the bank and climb back up to Pip.

Then you see the tin. It floats away, slowly at first, then faster, down the stream.

That evening you sit quietly in Gran's kitchen. Gran wraps you in a blanket. “The tin doesn't matter,” she says. “You matter. Next spring we'll cut new cuttings.”

== 14
You knot the rope round your middle and round the rail. You pick Pip up. He is heavy and warm and keeps very still.

Step by step you cross. You take a big step over the split board. The rope would hold you if you slipped. You don't slip.

On the other side you put Pip down. He shakes himself as if he had walked it himself. The rope still hangs on the rail.
> 16 | Untie the rope and take it with you.
> 16 ! drop rope, flag kind | Leave the rope there. It will help the next person.

== 15
! time +1
You kneel down. The wood is cold and slimy. Hand by hand you crawl. You feel your way along the very edge of the split board. It creaks, but it holds.

On the other side you turn round. Pip is still on the far side. He whines and trots back and forth. He won't come on his own.
> 16 ! time +1 | Crawl back and carry him over.
> 16 ? has bread ! pip +1 | Tempt him across with a piece of bread.

== 16
Past the bridge a waterfall crashes into the gorge. In the spray a small dark bird hops from stone to stone. It even dives under and comes up dry. Pip stares as hard as you do.

Beside the waterfall, old steps lead up into the rock. They are steep but dry. Up above, the sun is shining.
> 17 | Climb the steps.
> 17 ! time +1, moss -1, pip +1 | Rest in the sun with Pip.

== 17
At the top is a meadow full of crocuses, white and purple. The noise of the gorge is suddenly far away. From here you can already see the Saddle Hut.

At the edge of the meadow stands an old stone shelter. Its door hangs crooked. Inside it is dark.
> 25 | Walk on to the hut.
> 18 | Look inside the shelter.

== 18
! flag stick
The shelter smells of hay and cold smoke. On the wall hangs a board with a thin fir twig on it. Next to it someone has written in chalk: Twig up, fine weather. Twig down, rain on the way.

Gran has a weather twig like that too. It feels how damp the air is. Today it points up.

An old notebook lies on a shelf. It is full of walkers' names, and some are older than Gran.
> 25 | Leave everything as it is and go to the hut.
> 25 | Write your name and Pip's name in the book, then go to the hut.

== 19
The tunnel is a black hole in the mountain. Old rails run into it. A cold breath comes out of the dark, smelling of stone and wet iron.

Pip presses against your leg. He doesn't like it here.

A year is cut into the rock above the entrance. It is so old that not even Gran was born back then.
> 20 | Light the lantern and go in.
> 20 ! flag echo | First shout into the tunnel.
> 4 ? time <= 1 ! time +1 | Better go back to the signpost.

== 20
? flag echo | “Hello!” you shout. “Hello ... ello ... lo ...,” the mountain answers. Pip barks back, and the mountain barks too. Then you both laugh, you and the echo.

In the lantern light the walls shine wet. Somewhere water drips, always in the same beat. Pip walks so close to you that he brushes your leg at every step.

After a while the tunnel splits. One way is narrow and low. A faint, fresh draught comes from it and makes the flame shiver. In the other, the rails go on, sloping down into the deep.
> 21 | Follow the draught.
> 23 | Follow the rails down.

== 21
The narrow tunnel climbs, and the draught grows stronger. Then you stand at the foot of a shaft. An iron ladder leads up. Right at the top you see a small patch of sky.

Pip sits down and looks at the ladder. Then he looks at you. A dog can't climb a ladder.

Beside the ladder a narrow passage goes on. Pip sniffs at it and wags his tail.
> 22 ? has blanket | Tie Pip into the blanket and carry him up on your back.
> 22 ! time +1 | Follow Pip into the narrow passage.

== 22
You come out into the light and have to blink. You are high up the slope, much higher than you thought. Below you, very close, lies the Saddle Hut.

Pip rolls in the grass and sneezes. He is very glad the mountain is over.

Next to the way out a big flat rock lies in the sun.
> 25 | Go down to the hut.
> 24 | Climb onto the rock and look around.

== 23
! flag crystal, time +1
The rails end in a hall. Black water stands here, as still as a mirror. When you lift the lantern, the wall sparkles. Small clear crystals sit in the stone everywhere, like ice that never melts.

One lies on the floor, as big as your thumb. It has fallen from the wall. You put it in your pocket.

You can go no further here. The water is too deep.
> 21 | Go back and take the tunnel with the draught.
> 21 ! pip +1 | Sit by the water with Pip for a moment, then go back.

== 24
! flag seen
From the rock you can see the whole pass. Tomorrow two ways lead over it. The ridge is a narrow back of rock right under the Horn. It is short, but there is no shelter up there. The other way goes through the Stone Valley. It is longer and winds between huge boulders, but it is sheltered.

The sky is blue. Only over the Horn hangs one tiny cloud.

Pip lays his head on your knee.
> 25 | Go down to the hut.
> 25 ? has bread ! pip +1 | Share your bread with Pip, then go down.

== 25
must: time <= 7
? time <= 3 ! flag early
The Saddle Hut is made of dark wood and has red shutters. A water trough stands by the door. A small, strong woman comes out. “You're the child with the cuttings,” she says. “I'm Tamo.”

? time <= 3 | The sun is still high. You were quick.
? time >= 4 | The sun has gone behind the ridge already. A light is on in the parlour.
? flag ama | You say, “The heron is back.” Tamo beams. “Then you come from Ama. That means a double helping.”
? flag crystal | You show her the crystal. “Rock crystal,” says Tamo. “Keep that safe.”
? moss <= 1 | Tamo lifts the lid of the tin. “That moss is nearly dry,” she says, and points at the trough.
? pip <= 0 | Pip lies down by the door, far away from you. He seems to be sulking still.

Inside it smells of soup.
> 26 ? moss <= 2 | Wet the moss in the trough.
> 27 | Eat Tamo's soup and go to bed.
> 27 ? has bread ! pip +1 | Share your bread with Pip, then eat and go to bed.

== 26
! moss =3
The water in the trough is so cold your fingers tingle. You hold the moss under until no more bubbles come up. The cuttings look fresh, green under the bark.

Tamo watches you. “Tomorrow there are two ways over the pass,” she says. “The ridge and the Stone Valley. The ridge is fast. But first thing tomorrow, look at the Horn.”
> 27 | Eat Tamo's soup and go to bed.
> 27 ? has bread ! pip +1 | Share your bread with Pip, then eat and go to bed.

== 27 chapter 2
? flag early ! time =8
? no early ! time =9
? flag early | Tamo wakes you while it is still grey outside. “Early in, early out,” she says. The Horn stands sharp and clear against the pale sky.
? no early | When you wake, the sun is already shining into the room. You slept late. Outside, the Horn wears a round grey cloud on its tip, like a hat.
? flag kind | At breakfast Tamo says, “A shepherd came by last night. Someone left a rope on the gorge bridge. He says thank you.”
? flag stick and flag early | The air is dry. The weather twig in the shelter will be pointing up today.
? flag stick and no early | The air is damp and heavy. The weather twig in the shelter will be pointing down by now.
? flag seen | You remember how the ways looked from the rock: the ridge short and open, the Stone Valley long and sheltered.

Tamo packs you a piece of cheese. Pip is already at the door.
> 28 | Take the way over the ridge.
> 31 | Take the way through the Stone Valley.
> 31 ? pip >= 2 ! flag pipway | Let Pip choose the way.

== 28
The ridge is a narrow back of rock and grass. On both sides it drops steeply, but the path is wide enough. The wind tugs at your jacket. Pip holds his nose into the wind.

? no early | Over the Horn the cloud hat grows thicker and darker. Far off, thunder rumbles. The air smells of rain.
? no early and flag jorin | You remember Jorin's words: when the Horn wears a hat, keep off the ridge.
? flag early | The sun comes up over the mountains. Below you the valley still lies in shadow. Tiny and far away you see the river and the ferry.

A path leads down from the ridge into the Stone Valley.
sign: cloud hat
> 29 ? flag early | Walk on along the ridge.
> 30 ? no early | Walk on along the ridge.
> 31 | Climb down into the Stone Valley.

== 29 end open: At the Top of the Pass
At noon you stand at the very top of the pass, right under the Horn. The wind is warm. On the far side, deep below, you see roofs and gardens: Highmeadow.

Pip barks once, as if he knows it too.

The trial ends here. The finished book goes on.

== 30 end mixed: Turned Back by the Storm
You walk on. Soon the Horn has vanished into the cloud. The first drops are fat and cold. Then the thunder is so loud that Pip presses against your legs.

You crouch behind a rock until the rain eases. A ridge in a storm is no place for a child and an old dog. When it clears, the day is nearly over.

Wet to the skin, you go back to the hut. Tamo makes tea and sends a shepherd off with the tin. He knows every stone. But by the time he arrives, the cuttings are no longer quite fresh.

Next spring word comes from Highmeadow: two cuttings have taken.

== 31
? flag pipway | Pip trots to the path into the Stone Valley without a moment's doubt, and you follow him.
In the Stone Valley lie boulders as big as houses. The path winds between them. Someone has built little cairns, towers of flat stones, so that people can find the way.

It is still here, with no wind. But mist creeps slowly down into the valley from above. Soon you can only see the next cairn.
> 32 | Go from cairn to cairn.
> 32 ! time +1 | Sit on a stone and wait for the mist to lift.
> 32 ? flag jorin ! flag pipway | Whistle Jorin's call and let Pip lead.

== 32
? flag pipway | Pip trots ahead of you. You can hardly see him, but you hear him panting.
The mist is so thick you can hardly see your feet. Then you stand in front of a heap of stones. The cairn here has fallen down.

Somewhere ahead a stream gurgles. The path is hard to see under the loose stones.
> 33 | Follow the gurgle of the stream uphill.
> 33 ! time +1, flag cairn | Build the cairn up again, then go on.

== 33 end open: Through the Mist
? flag cairn | Behind you the cairn stands again. Whoever comes after you will find the way.
Slowly the mist thins. The stones get their colours back, then there is grass, then sky. You are standing at the top of the pass. On the far side Highmeadow lies in the sun.

The trial ends here. The finished book goes on.
