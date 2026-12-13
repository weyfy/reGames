import QtQuick
import QtTest
import "../../shell"
import "views_quiz.js" as Views

import "../../games/quiz" as Game

// The Quiz page over the views of views_quiz.js (written by TestQmlViews, games/quiz/views_test.go): each mode and
// phase, and the five longest subjects and the five longest choices of each language. Each scene, upright and on
// its side: four answers on the page, each at least two fingers high (2 * Theme.touch); no text of the question,
// the answers or the key cut and none in a third line; upright the answers under the subject, on its side the
// question in the left half and the answers in the right; every button word whole; the end card only at the end.
// Then the marks and the words: a tap picks, a pick is framed, the key puts a check sign on the right answer and a
// cross on a wrong pick, "Not this one. It is ...", "Ben: ...", "Ben has answered.", "Waiting for Ben's answer.",
// "Waiting for Ben to tap Next.", Next,
// "Go on without Ben" only while Ben's tablet is away (while asking, and under the key before Ben's Next; not
// once Ben has tapped Next), the end
// cards with the line on the last question (at the end of two tablets also while Ben is away; two on one tablet
// the player's name first), each line of the end card whole and no line of the page cut at its edge, Again, the
// New sheet. The app's notice line: a plain notice (an old save) goes at the next tap, an error stays. Two tablets meet: the page sends its bank's stamp once, not while the app is busy, and "Waiting for
// Ben."; a room or a tablet of another bank: "Both tablets need the same version of Games for the quiz.", no
// question and nothing sent. A warning of the quiz page fails the test.
// Run: GAMESPAPER_QMLTEST_SHOTS=dir tools/qml-test.sh tools/qmltest/tst_quiz.qml
Item {
    id: root
    width: 1620; height: 2160

    FakeApp { id: fake; gameId: "quiz" }
    Game.Page { id: page; app: fake; anchors.fill: parent }
    // The app's notice line (shell/Notice.qml); main.qml ends it on each act and New as this does on each act.
    Notice { id: line }
    Connections { target: fake; function onActsChanged() { line.acted() } }

    function all(item, pred, out) {
        if (!item || !item.visible) return out
        if (pred(item)) out.push(item)
        for (let i = 0; i < item.children.length; i++) all(item.children[i], pred, out)
        return out
    }
    function find(item, pred) { const r = all(item, pred, []); return r.length ? r[0] : null }
    function named(n) { return find(page, o => o.objectName === n) }
    function answers() { return [0, 1, 2, 3].map(i => named("answer" + i)) }
    function cutButtons() {
        return all(page, o => o.strong !== undefined && o.clicked !== undefined && o.visible && o.width > 0, [])
            .filter(b => { const t = find(b, x => x.truncated !== undefined); return t !== null && t.truncated }).map(b => b.text)
    }
    function button(text) { return find(page, o => o.text === String(text) && o.strong !== undefined && o.clicked !== undefined) }
    function endCard() { return find(page, o => o.winWord !== undefined && o.lossWord !== undefined) }
    // The New sheet and its rows, shown or not.
    function anyOf(item, pred) {
        if (!item) return null
        if (pred(item)) return item
        for (let i = 0; i < item.children.length; i++) { const r = anyOf(item.children[i], pred); if (r) return r }
        return null
    }
    function sheet() { return anyOf(page, o => o.linkOpts !== undefined && o.start !== undefined) }
    function texts() { return all(page, o => o.font !== undefined && o.text !== undefined && o.truncated !== undefined, []).map(o => String(o.text)) }
    function at(o) { return o.mapToItem(root, 0, 0) }
    function onPage(o) {
        const p = at(o)
        return p.x >= -0.5 && p.y >= -0.5 && p.x + o.width <= root.width + 0.5 && p.y + o.height <= root.height + 0.5
    }
    function lastAct() { return fake.acts.length ? JSON.parse(fake.acts[fake.acts.length - 1]) : null }

    TestCase {
        name: "QuizPage"
        when: windowShown

        // A warning of the quiz page (a binding on a view that is not there yet) fails the test it comes in.
        function init() { failOnWarning(/games\/quiz\//) }

        // A text of the question, an answer or the key: whole and in at most two lines.
        function whole(o, where) {
            verify(!o.truncated, where + ": \"" + o.text + "\" is cut")
            verify(o.lineCount <= 2, where + ": \"" + o.text + "\" takes " + o.lineCount + " lines")
            verify(onPage(o), where + ": \"" + o.text + "\" lies off the page")
        }
        function shoot(name) {
            wait(150)
            try { grabImage(root).save("/shots/" + name + ".png") } catch (e) { }
        }
        function turn(land) {
            fake.landscape = land; root.width = land ? 2160 : 1620; root.height = land ? 1620 : 2160
        }
        // A scene; on two tablets the room adds the link part: Ben at the other tablet, there or away.
        function show(name, state) {
            const v = JSON.parse(JSON.stringify(Views.views[name]))
            if (v.mode === "linked") v.link = { together: true, with: "Ben", state: state || "play", text: "", note: "", code: "", address: "",
                pending: false, trying: false }
            fake.view = v
            wait(60)
        }

        // The end card: each of its lines whole, on the page and inside the card; no line of the page meets the
        // card's edge (one that runs under the card and out again is cut).
        function cardWhole(where) {
            const card = endCard()
            const box = find(card, o => o.radius !== undefined && o.border !== undefined && o.color !== undefined)
            const b = at(box)
            const inBox = o => { const p = at(o); return p.x >= b.x - 0.5 && p.y >= b.y - 0.5
                && p.x + o.width <= b.x + box.width + 0.5 && p.y + o.height <= b.y + box.height + 0.5 }
            const meets = o => { const p = at(o); return p.x < b.x + box.width && p.x + o.width > b.x
                && p.y < b.y + box.height && p.y + o.height > b.y }
            const isText = o => o.font !== undefined && o.text !== undefined && o.truncated !== undefined && String(o.text) !== ""
            const own = all(box, isText, [])
            verify(own.length >= 3, where + ": the end card has its lines: " + own.map(o => o.text))
            for (const o of own) {
                verify(!o.truncated, where + ": the end card's \"" + o.text + "\" is cut")
                verify(inBox(o), where + ": the end card's \"" + o.text + "\" runs over the card's edge")
                verify(onPage(o), where + ": the end card's \"" + o.text + "\" lies off the page")
            }
            for (const o of all(page, isText, []))
                if (!own.includes(o) && !all(card, x => x === o, []).length)
                    verify(!meets(o), where + ": \"" + o.text + "\" of the page is cut at the end card's edge")
        }

        function test_scenes() {
            const names = Object.keys(Views.views)
            verify(names.filter(n => /^long-(en|de)-(subject|choice)-[1-5]$/.test(n)).length === 20, "five long subjects and five long choices per language")
            verify(names.filter(n => /^long-(en|de)-(subject|choice)-[a-z]+$/.test(n)).length === 24, "the longest subject and choice of each kind of the second pack per language")
            let widest = { subject: 0, choice: 0 }
            for (const land of [false, true]) {
                turn(land)
                for (const name of names) {
                    show(name)
                    const v = fake.view, where = "quiz " + name + ", " + (land ? "on its side" : "upright")
                    const shot = "quiz-" + name + (land ? "-side" : "")
                    if (v.phase === "end") tryVerify(() => endCard() !== null, 3000, where + ": the end card comes")
                    const card = endCard()
                    verify((card !== null && card.result !== "") === (v.phase === "end"), where + ": the end card only at the end")
                    if (card !== null) {
                        cardWhole(where)
                        compare(cutButtons(), [], where + ": every button word of the end card whole")
                        shoot(shot)
                        card.looked = true // Look at the board: the last key
                        wait(60)
                    }
                    if (v.mode === "linked" && (v.phase === "meet" || v.phase === "apart" || v.bank !== page.bankStamp)) {
                        // Two tablets before the round, or of two banks: the one line, no question.
                        verify(named("meet") !== null, where + ": the meeting line")
                        whole(named("meet"), where + ": the meeting line")
                        verify(answers().every(a => a === null) && named("prompt") === null, where + ": no question")
                        compare(cutButtons(), [], where + ": every button word whole")
                        shoot(shot)
                        continue
                    }
                    verify(named("meet") === null, where + ": no meeting line")
                    const boxes = answers()
                    boxes.forEach((a, i) => {
                        verify(a !== null, where + ": answer " + i + " drawn")
                        verify(onPage(a), where + ": answer " + i + " lies on the page")
                        verify(a.height >= 2 * Theme.touch, where + ": answer " + i + " is " + a.height + " px high")
                        compare(a.label.text, v.question.choices[i], where + ": answer " + i + " says its choice")
                        whole(a.label, where + ": answer " + i)
                        widest.choice = Math.max(widest.choice, a.label.lineCount)
                    })
                    for (const n of ["top", "score", "prompt", "subject", "key", "other", "next"]) {
                        const o = named(n)
                        if (o !== null) whole(o, where + ": the " + n)
                    }
                    const s = named("subject")
                    compare(s !== null ? s.text : "", v.question.subject, where + ": the subject")
                    if (s !== null) widest.subject = Math.max(widest.subject, s.lineCount)
                    compare(named("prompt").text, v.question.prompt, where + ": the prompt")
                    const top = s !== null ? s : named("prompt")
                    if (land) {
                        verify(at(top).x + top.width <= root.width / 2, where + ": the question in the left half")
                        boxes.forEach((a, i) => verify(at(a).x >= root.width / 2 - 40, where + ": answer " + i + " in the right half"))
                    } else {
                        verify(at(boxes[0]).y >= at(top).y + top.height, where + ": the answers under the question")
                    }
                    for (let i = 1; i < 4; i++) verify(at(boxes[i]).y >= at(boxes[i - 1]).y + boxes[i - 1].height, where + ": answer " + i + " under answer " + (i - 1))
                    compare(cutButtons(), [], where + ": every button word whole")
                    if (card !== null) {
                        shoot(shot + "-board")
                        card.looked = false
                    } else if (name.startsWith("long-") || ["alone", "key", "key-they-next", "two"].includes(name))
                        shoot(shot)
                }
            }
            console.log("quiz: the most lines of a subject " + widest.subject + ", of an answer " + widest.choice)
            turn(false)
        }

        // An answer that needs two lines, on its side: shown whole in its two lines (the bank's answers all fit one).
        function test_twoLineAnswer() {
            turn(true)
            show("long-de-choice-1")
            const v = JSON.parse(JSON.stringify(fake.view))
            v.question.choices[0] = "Föderierte Staaten von Mikronesien und Zentralafrikanische Republik"
            fake.view = v
            wait(60)
            const a = answers()[0]
            compare(a.label.text, v.question.choices[0], "the long answer")
            compare(a.label.lineCount, 2, "the long answer takes two lines on its side")
            whole(a.label, "the two-line answer on its side")
            verify(a.label.contentHeight <= a.height, "the box holds both lines")
            shoot("quiz-two-line-answer-side")
            turn(false)
        }

        // Two tablets meet: each page sends its bank's stamp once; the room starts the round when both match
        // (quiz.go, meet). A room or a tablet of another bank: the one sentence, and nothing sent.
        function test_meet() {
            turn(false)
            let n = fake.acts.length
            show("meet")
            compare(fake.view.phase, "meet")
            verify(fake.view.stamped, "this seat's stamp is in")
            compare(named("meet").text, "Waiting for Ben.", "the wait for the other tablet")
            compare(fake.acts.length, n, "nothing sent once the stamp is in")
            const v = JSON.parse(JSON.stringify(fake.view))
            v.stamped = false
            fake.busy = true
            fake.view = v
            wait(60)
            compare(fake.acts.length, n, "nothing sent while the app is busy")
            fake.busy = false
            wait(60)
            compare(fake.acts.length, n + 1, "the stamp sent once")
            compare(lastAct(), { bank: page.bankStamp }, "the page sends its bank's stamp")
            verify(/^[0-9a-f]{12}$/.test(page.bankStamp), "the stamp: " + page.bankStamp)
            for (const name of ["apart", "other-bank"]) {
                show(name)
                n = fake.acts.length
                const w = JSON.parse(JSON.stringify(fake.view))
                w.stamped = false
                fake.view = w
                wait(60)
                compare(named("meet").text, "Both tablets need the same version of Games for the quiz.", name + ": the sentence")
                compare(fake.acts.length, n, name + ": nothing sent")
                verify(answers().every(a => a === null), name + ": no answers")
                verify(button("Go on without Ben") === null, name + ": no Go on")
            }
        }

        // The end of a round that came from a tablet or a room of another bank, or of a build that sends no
        // stamp: the sentence, no end card, and no end told to the helper (Records would note a round this
        // tablet never played).
        function test_apart_end() {
            turn(false)
            fake.view = null
            wait(60)
            let n = fake.endeds.length
            show("end-linked")
            tryVerify(() => endCard() !== null, 3000, "the end card of the same bank")
            compare(fake.endeds.length, n + 1, "the end of the same bank told once")
            compare(JSON.parse(fake.endeds[n]).result, "win", "its result")
            for (const bank of ["0123456789ab", ""]) {
                const where = bank === "" ? "no stamp" : "another bank"
                fake.view = null
                wait(60)
                n = fake.endeds.length
                const v = JSON.parse(JSON.stringify(Views.views["end-linked"]))
                v.link = { together: true, with: "Ben", state: "play", text: "", note: "", code: "", address: "", pending: false, trying: false }
                if (bank === "") delete v.bank; else v.bank = bank
                v.result = "loss"; v.scores = [0, 7]
                fake.view = v
                wait(900)
                compare(named("meet").text, "Both tablets need the same version of Games for the quiz.", where + ": the sentence")
                verify(endCard() === null, where + ": no end card")
                compare(fake.endeds.slice(n), [], where + ": no end told to the helper")
            }
        }

        // An old save (pack T8): the helper sends the quiz's words as a plain notice (message 105, error false) with
        // the new round. The line shows them, not as an error; the next tap on an answer ends it. An error notice
        // stays its six seconds after an action.
        function test_oldSaveNotice() {
            turn(false)
            show("alone")
            const words = "This quiz was made with older questions. A new one starts."
            line.say(words, false)
            compare(line.text, words, "the quiz's words, as the helper sends them")
            verify(!line.error, "a plain notice, not an error")
            verify(line.timer.running, "the notice has its time")
            mouseClick(answers()[1])
            compare(lastAct(), { pick: 1 }, "the tap picks")
            compare(line.text, "", "the next action ends the notice")
            const kept = "The saved game did not load. It is kept as quiz.json.bad."
            line.say(kept, true)
            verify(line.error, "the helper's error notice")
            mouseClick(answers()[2])
            compare(lastAct(), { pick: 2 }, "the tap picks")
            compare(line.text, kept, "an error notice stays after an action")
            line.text = ""
        }

        function test_marks() {
            turn(false)
            show("alone")
            let v = fake.view
            compare(named("subject").text, v.question.subject)
            verify(texts().includes("Question 3 of 10"), "the top line")
            verify(texts().includes("Right: " + v.scores[0]), "the score alone")
            verify(answers().every(a => a.border.width === Theme.line), "no frame before a pick")
            mouseClick(answers()[2])
            compare(lastAct(), { pick: 2 }, "a tap on an answer picks it")
            verify(button("Next") === null, "no Next before the key")

            // Two tablets: my pick in, Ben's not.
            show("waiting")
            v = fake.view
            const n = fake.acts.length
            const mine = answers()[v.mine]
            verify(mine.border.width > Theme.outline, "a thick frame on my pick")
            mouseClick(answers()[(v.mine + 1) % 4])
            compare(fake.acts.length, n, "a second tap sends nothing")
            verify(named("other") !== null, "the other line while Ben has not answered")
            compare(named("other").text, "Waiting for Ben's answer.")
            verify(button("Go on without Ben") === null, "no Go on while Ben is there")
            verify(!texts().some(t => t.indexOf("Right.") >= 0 || t.indexOf("Not this one") >= 0), "no key before both picked")
            show("waiting", "away")
            verify(button("Go on without Ben") !== null, "Go on without Ben while Ben's tablet is away")
            button("Go on without Ben").clicked()
            compare(lastAct(), { goon: true }, "Go on")

            // Ben has picked, I have not.
            show("answered")
            verify(named("other") !== null, "the other line once Ben has answered")
            compare(named("other").text, "Ben has answered.")
            show("answered", "away")
            verify(button("Go on without Ben") === null, "no Go on once Ben has answered")

            // The key: my pick wrong.
            show("key")
            v = fake.view
            verify(v.mine !== v.right && v.mine >= 0)
            const boxes = answers()
            compare(boxes[v.right].children[0].text, "✓", "a check sign on the right answer")
            verify(boxes[v.right].border.width > Theme.outline, "a bold frame on the right answer")
            compare(boxes[v.mine].children[0].text, "✗", "a cross on my wrong pick")
            boxes.forEach((a, i) => { if (i !== v.right && i !== v.mine) compare(a.children[0].text, "", "no sign on answer " + i) })
            compare(named("key").text, "Not this one. It is " + v.question.choices[v.right] + ".")
            verify(named("other") !== null, "the other line, by its name")
            compare(named("other").text, "Ben: " + v.question.choices[v.other])
            verify(texts().includes("You: " + v.scores[v.seat] + " · Ben: " + v.scores[1 - v.seat]), "the scores on two tablets")
            button("Next").clicked()
            compare(lastAct(), { next: true }, "Next")
            verify(button("Go on without Ben") === null, "no Go on under the key while Ben is there")
            show("key", "away")
            verify(button("Go on without Ben") !== null, "Go on under the key while Ben's tablet is away, before my Next")
            show("key-next")
            verify(!button("Next").enabled, "my Next is in")
            verify(named("next") !== null, "the wait line under the key")
            compare(named("next").text, "Waiting for Ben to tap Next.", "under the key: the wait for Ben's Next")
            verify(button("Go on without Ben") === null, "no Go on after my Next while Ben is there")
            show("key-next", "away")
            verify(button("Go on without Ben") !== null, "Go on after my Next while Ben's tablet is away")
            button("Go on without Ben").clicked()
            compare(lastAct(), { goon: true }, "Go on under the key")
            // Ben has tapped Next, I have not: Ben's tablet then goes away; Ben is ready, so no Go on.
            show("key-they-next")
            v = fake.view
            verify(v.theyNext && !v.next, "Ben's Next is in, mine is not")
            compare(named("next").text, "Ben is ready.", "under the key: Ben is ready")
            verify(button("Next").enabled, "my Next still to tap")
            show("key-they-next", "away")
            verify(button("Go on without Ben") === null, "no Go on after Ben's Next while Ben's tablet is away")
            verify(button("Next").enabled, "Next while Ben is away after Ben's Next")
            show("long-en-subject-1")
            v = fake.view
            verify(named("other") !== null, "the other line, by its name")
            compare(named("other").text, "Ben: " + v.question.choices[v.other], "the other's pick in full")

            // Against the tablet.
            show("tablet")
            v = fake.view
            verify(named("other") !== null, "the other line, by its name")
            compare(named("other").text, "Tablet: " + (v.other >= 0 ? v.question.choices[v.other] : "no answer"))
            compare(named("key").text, v.mine === v.right ? "Right." : "Not this one. It is " + v.question.choices[v.right] + ".")
            verify(texts().includes("You: " + v.scores[0] + " · Tablet: " + v.scores[1]), "the scores against the tablet")

            // Two on one tablet: the turn's player.
            show("two")
            v = fake.view
            verify(texts().includes("Question 4 of 20 · Player 2"), "the turn's player in the top line")
            verify(texts().includes("Player 1: " + v.scores[0] + " · Player 2: " + v.scores[1]), "both scores")
            // The evening's names, as Cross tiles takes them.
            fake.records = { evenings: [], pair: ["Anna", "Ben"] }
            wait(60)
            verify(texts().includes("Question 4 of 20 · Ben"), "the evening's name in the top line")
            verify(texts().includes("Anna: " + v.scores[0] + " · Ben: " + v.scores[1]), "both scores with the evening's names")

            // Two on one tablet, the key of Player 2's question: a right pick.
            show("two-key-right")
            v = fake.view
            compare(v.seat, 1, "Player 2's question")
            verify(texts().includes("Question 4 of 20 · Ben"), "the key's top line names Ben, the second of the evening's pair")
            compare(named("key").text, "Right.", "a right pick")
            compare(answers()[v.right].children[0].text, "✓", "a check sign on the right answer, which was picked")
            verify(answers().every((a, i) => i === v.right || a.children[0].text === ""), "no cross on a right pick")
            verify(named("other") === null, "no other's pick at one tablet")
            verify(button("Next") !== null && button("Next").enabled, "Next under the key")
            button("Next").clicked()
            compare(lastAct(), { next: true }, "Next at one tablet")

            // The ends.
            show("end-alone")
            tryVerify(() => endCard() !== null, 3000)
            v = fake.view
            compare(endCard().result, "win")
            compare(endCard().winWord, "Round done")
            compare(endCard().text, v.scores[0] + " of 10 right.")
            verify(named("last") !== null, "a line on the last question on the end card")
            compare(named("last").text, "Last question: right.", "the last answer on the card, right")
            endCard().again()
            compare(lastAct(), { again: true }, "Again alone: another round")
            show("end-tablet")
            tryVerify(() => endCard() !== null, 3000)
            v = fake.view
            compare(endCard().result, v.result)
            compare(endCard().lossWord, "The tablet wins")
            compare(endCard().text, "You: " + v.scores[0] + ", the tablet: " + v.scores[1] + ".")
            compare(named("last").text, "Last question: it was " + v.question.choices[v.right] + ".", "the last answer on the card, wrong")
            endCard().again()
            compare(lastAct(), { again: true }, "Again against the tablet: another round")
            show("end-two")
            tryVerify(() => endCard() !== null, 3000)
            v = fake.view
            compare(endCard().result, v.scores[0] === v.scores[1] ? "draw" : "win")
            if (v.scores[0] !== v.scores[1]) compare(endCard().winWord, (v.scores[0] > v.scores[1] ? "Anna" : "Ben") + " wins")
            compare(endCard().text, "Anna: " + v.scores[0] + ", Ben: " + v.scores[1] + ".")
            // the last question was Ben's (question 20, the second player's): the line names Ben first
            compare(v.seat, 1, "question 20 is the second player's")
            const it = v.mine === v.right ? "right." : "it was " + v.question.choices[v.right] + "."
            compare(named("last").text, "Ben, last question: " + it, "the last line names whose question it was, in German")
            fake.records = { evenings: [], pair: ["", ""] }
            wait(60)
            compare(named("last").text, "Player 2, last question: " + it, "the last line with no evening's names")
            if (v.scores[0] !== v.scores[1]) compare(endCard().winWord, (v.scores[0] > v.scores[1] ? "Player 1" : "Player 2") + " wins")
            compare(endCard().text, "Player 1: " + v.scores[0] + ", Player 2: " + v.scores[1] + ".")
            // Two on one tablet, a draw.
            fake.records = { evenings: [], pair: ["", ""] }
            show("end-two-draw")
            tryVerify(() => endCard() !== null, 3000)
            v = fake.view
            compare(v.scores[0], v.scores[1], "equal points")
            compare(endCard().result, "draw", "a draw at one tablet")
            compare(endCard().text, "Player 1: " + v.scores[0] + ", Player 2: " + v.scores[1] + ".")
            compare(v.lang, "en")
            compare(named("last").text, "Player 2, last question: " + (v.mine === v.right ? "right." : "it was " + v.question.choices[v.right] + "."),
                "the last line names whose question it was, in English")
            // Two tablets, Ben's tablet gone after the last question: the end card comes all the same, with
            // Another game, and New stays on the bar.
            show("end-linked", "away")
            tryVerify(() => endCard() !== null, 3000, "the end card while Ben is away")
            v = fake.view
            verify(endCard().text.startsWith("You: " + v.scores[v.seat] + ", Ben: " + v.scores[1 - v.seat] + "."), "the end text on two tablets: " + endCard().text)
            compare(named("last").text, v.mine === v.right ? "Last question: right." : "Last question: it was " + v.question.choices[v.right] + ".", "my last answer")
            // The other seat sees its own pick: Ben's view of the same end.
            const ben = JSON.parse(JSON.stringify(Views.views["end-linked"]))
            ben.seat = 1; ben.mine = (ben.right + 1) % 4; ben.other = v.mine; ben.scores = [v.scores[1], v.scores[0]]
            ben.link = fake.view.link
            fake.view = ben
            wait(60)
            compare(named("last").text, "Last question: it was " + v.question.choices[v.right] + ".", "Ben's own last answer")
            verify(button("Another game") !== null, "Another game while Ben is away")
            verify(find(page, o => o.text === "New" && o.clicked !== undefined) !== null, "New on the bar while Ben is away")

            // New: the rows and what each way sends. Before any game the language row starts on German, which
            // it lists first.
            fake.view = null
            wait(60)
            let s = sheet()
            const row = t => anyOf(s, o => o.title === t && o.options !== undefined)
            compare(row("Language").options.map(o => o[1]), ["German", "English"], "the language row lists German first")
            compare(row("Language").value, "de", "the language row starts on German")
            show("alone")
            s = sheet()
            s.start("two")
            compare(fake.lastNew, { mode: "two", lang: "de", level: 2 }, "two on one tablet")
            row("Level").value = 0
            s.start("tablet")
            compare(fake.lastNew, { mode: "alone", vs: 0, lang: "de", level: 2 }, "Alone")
            row("Level").value = 2; row("Questions").value = 1; row("Language").value = "en"
            s.start("tablet")
            compare(fake.lastNew, { mode: "tablet", vs: 2, lang: "en", level: 1 }, "against the tablet")
            compare(s.linkOpts, { mode: "linked", lang: "en", level: 1 }, "two tablets")
        }
    }
}
