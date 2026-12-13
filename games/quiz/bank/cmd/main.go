// Command cmd makes the quiz's bank from its snapshot (stage 2). Run it by tools/quiz-bank.sh in games-paper/:
//
//	write   writes games/quiz/bank.tsv and its stamp into games/quiz/Page.qml
//	check   writes nothing; fails when the bank in the repository is not what the snapshot gives, or the page
//	        does not hold its stamp
package main

import (
	"bytes"
	"fmt"
	"os"
	"regexp"

	"gamespaper/games/quiz"
	"gamespaper/games/quiz/bank"
)

const (
	source = "games/quiz/source"
	out    = "games/quiz/bank.tsv"
	page   = "games/quiz/Page.qml"
)

// stampLine is the page's line that holds the bank's stamp.
var stampLine = regexp.MustCompile(`readonly property string bankStamp: "[0-9a-f]*"`)

// stamped is the page with the stamp of bank b, or an error when the page has no such line.
func stamped(b []byte) ([]byte, []byte, error) {
	p, err := os.ReadFile(page)
	if err != nil {
		return nil, nil, err
	}
	if len(stampLine.FindAll(p, -1)) != 1 {
		return nil, nil, fmt.Errorf("%s: no single line of the bank stamp", page)
	}
	return p, stampLine.ReplaceAll(p, []byte(`readonly property string bankStamp: "`+quiz.Stamp(string(b))+`"`)), nil
}

func main() {
	if len(os.Args) != 2 || os.Args[1] != "write" && os.Args[1] != "check" {
		fmt.Fprintln(os.Stderr, "usage: cmd write|check   (in games-paper/)")
		os.Exit(2)
	}
	b, rep, err := bank.MakeReport(os.DirFS(source))
	if err != nil {
		fmt.Fprintln(os.Stderr, "quiz bank:", err)
		os.Exit(1)
	}
	fmt.Fprint(os.Stderr, rep.String())
	oldPage, newPage, err := stamped(b)
	if err != nil {
		fmt.Fprintln(os.Stderr, "quiz bank:", err)
		os.Exit(1)
	}
	if os.Args[1] == "write" {
		err := os.WriteFile(out, b, 0o644)
		if err == nil {
			err = os.WriteFile(page, newPage, 0o644)
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, "quiz bank:", err)
			os.Exit(1)
		}
		fmt.Printf("wrote %s: %d bytes; its stamp %s in %s\n", out, len(b), quiz.Stamp(string(b)), page)
		return
	}
	if !bytes.Equal(oldPage, newPage) {
		fmt.Printf("%s does not hold the stamp of the bank the snapshot gives: run tools/quiz-bank.sh write\n", page)
		os.Exit(1)
	}
	old, err := os.ReadFile(out)
	if err != nil {
		fmt.Fprintln(os.Stderr, "quiz bank:", err)
		os.Exit(1)
	}
	if !bytes.Equal(old, b) {
		fmt.Printf("%s differs from what the snapshot gives (%d bytes, %d made): run tools/quiz-bank.sh write\n",
			out, len(old), len(b))
		os.Exit(1)
	}
	fmt.Printf("%s: the same bytes as the snapshot gives (%d)\n", out, len(b))
}
