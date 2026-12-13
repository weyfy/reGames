//go:build !diary

package main

// A build without the tag `diary` (the released one): no diary. Every hook does nothing, diaryAdd says
// errNoDiary, nothing is read or written and message 107 is never sent, so Settings show no diary line.

import (
	"encoding/json"
	"time"

	"gamespaper/kit"
)

const diaryBuilt = false

type diary struct{}

func newDiary(string, []kit.Def, store) *diary { return nil }

func (s *server) diaryAdd(dKind, ...dField) error                             { return errNoDiary }
func (s *server) diaryOut(out func(uint32, any)) func(uint32, any)            { return out }
func (s *server) diaryReady()                                                 {}
func (s *server) diaryMsg(string)                                             {}
func (s *server) diaryHint(string)                                            {}
func (s *server) diaryBegin(string, *entry)                                   {}
func (s *server) diaryStart(string, *entry, json.RawMessage)                  {}
func (s *server) diaryAct(string, json.RawMessage, error)                     {}
func (s *server) diaryReply(string, time.Duration)                            {}
func (s *server) diaryLeave(string, bool)                                     {}
func (s *server) diaryEnd(string, map[string]any, played, string, bool, bool) {}
func (s *server) diaryRoom(string)                                            {}
func (s *server) diaryClose()                                                 {}
