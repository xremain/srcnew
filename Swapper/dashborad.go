package main

import (
	"fmt"
	"regexp"
	"sync/atomic"
	"time"
)

func swapcounter() {
	s := bot.SendMessage("<b> Att: 0 R/S: 0 RL: 0 Error: 0</b>")
	bot.Msgid[1] = regexp.MustCompile("{\"message_id\":(.*?),").FindStringSubmatch(string(s))[1]
	for {
		if atomic.LoadInt32(&Variables.Swapped) == 1 {
			break
		}
		before := Counter.Attempt
		time.Sleep(1 * time.Second)
		Counter.RequestPerSec = Counter.Attempt - before
		counterMsg := fmt.Sprintf("<b> Att: %d  R/S: %d  RL: %d  Error: %d</b>", Counter.Attempt, Counter.RequestPerSec, Counter.RateLimit, Counter.Error)
		bot.EditMessage(counterMsg, bot.Msgid[1])
	}
	m := fmt.Sprintf("<b> ∞ Swapped Successfully : <a href=\"https://instagram.com/%s\">@%s</a></b>", TargetAccount.Username, TargetAccount.Username)
	bot.EditMessage(m, bot.Msgid[1])
	if Variables.NewUsername == "" {
		time.Sleep(1 * time.Second)
	}
	logFileContent := fmt.Sprintf(" Relased To : @%s", Variables.NewUsername)
	bot.SendMessage(logFileContent)
	Synchronise.WG.Done()
}
