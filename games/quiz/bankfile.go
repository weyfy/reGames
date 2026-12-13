package quiz

import (
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"fmt"
)

// BankFile is the bank of questions, made by stage 2 (bank/, tools/quiz-bank.sh) from the snapshot in source/.
//
//go:embed bank.tsv
var BankFile string

// Stamp is a short hash of a bank and the kinds' prompts. A view names its question by the id, and CheckView holds
// it to the own bank's texts and prompts; so the two tablets of a quiz send theirs before a round starts (meet),
// and Page.qml holds this build's (tools/quiz-bank.sh write sets it).
func Stamp(bankFile string) string {
	h := sha256.New()
	h.Write([]byte(bankFile))
	for _, k := range Kinds {
		fmt.Fprintf(h, "\x00%s\t%s\t%s", k.ID, k.Prompt[0], k.Prompt[1])
	}
	return hex.EncodeToString(h.Sum(nil))[:12]
}

// bankStamp is the stamp of this build's bank.
var bankStamp = Stamp(BankFile)
