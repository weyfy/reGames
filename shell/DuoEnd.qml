import QtQuick

// The end card of a board game for two played on two devices (kit/duo): the result of this game, the games
// won so far, and Again, which asks the other player for another game with the sides swapped.
// Put it next to the game's own EndCard; it shows only for a linked game. After Again the card stays up and
// says that it waits for the other player. `line` is the bar's text for a linked game.
// At a table of two tablets (lk.together) it names the other person ("Anna wins") and Again goes through the
// lobby (EndCard, together): the room starts the next round, so the duo's own Again stays unused.
// The look is the EndCard's: the rosette for a win, kind words for a loss; at a table of two tablets the round
// goes on tonight's sheet by itself and the card says the evening's tally.
// `resigned`: the game ended because a player resigned (a game sets it from its view). A player resigns only on
// their own turn, so the loser resigned: the card and the bar say why, on both tablets, from here ("Ben resigned."
// on the winner's tablet, "You resigned." on the other).
// bar(own, may): the bar's whole line. The game's own line (own: "White to move.") follows `line` only while this
// seat may act (may; leave it out for duo.mine) and the table still runs: after the room ended the table early
// ("End it", lk.state "ended") the game's old turn line goes, and with a code the turn sentence of `line` too
// ("Your turn."): the bar is empty until a new game.
EndCard {
    id: de
    property var duo: null     // the view's "duo" part, or null
    property var lk: null      // the view's "link" part
    property bool resigned: false
    together: !!lk && !!lk.together
    readonly property string other: together && lk.with ? lk.with : ""
    otherName: other
    readonly property bool away: !!lk && lk.state === "away"
    readonly property bool ended: !!lk && lk.state === "ended"
    readonly property string waiting: !duo || !duo.over ? ""
        : away ? (together ? lk.text : "The other player is away.")
        : together ? ""
        : duo.again && !duo.theyAgain ? "Waiting for the other player."
        : duo.theyAgain && !duo.again ? "The other player wants another game: tap Again." : ""
    // Why the game ended, where the result word alone does not say it.
    readonly property string reason: !duo || !duo.over || !resigned ? ""
        : duo.result === "loss" ? "You resigned."
        : duo.result === "win" ? (other !== "" ? other + " resigned." : "The other player resigned.") : ""
    readonly property string line: !duo ? ""
        : together ? (duo.over ? (duo.result === "win" ? "You win." : duo.result === "loss" ? other + " wins." : "Draw.")
            + (reason !== "" ? " " + reason : "") : "")
        : (ended && !duo.over ? "" : duo.status) + (reason !== "" ? " " + reason : "") + (waiting !== "" ? " " + waiting : "")
    function bar(own, may) {
        const go = may === undefined ? !!duo && duo.mine : may
        return line + (go && !ended && own !== "" ? (line !== "" ? " " : "") + own : "")
    }
    result: !duo || ended ? "" : duo.result
    winWord: "You win"; lossWord: together ? other + " wins" : "They win"; drawWord: "Draw"
    againWaits: !!duo && !together && (away || (duo.again && !duo.theyAgain))
    text: !duo ? "" : together ? reason + (reason !== "" && waiting !== "" ? " " : "") + waiting
        : (reason !== "" ? reason + " " : "")
        + "Games: you " + duo.me + ", they " + duo.they + (duo.draws > 0 ? ", draws " + duo.draws : "") + "."
        + (waiting !== "" ? " " + waiting : "")
    onAgain: { app.act({ again: true }); looked = false }
}
