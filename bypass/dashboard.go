package main

import (
	"fmt"
	"time"
)

func counter() {
	for {
		if Variables.bypassed {
			break
		}
		m := fmt.Sprintf("∞ Bypassing {@%s} : [ %d ] ", BypassAccount.Trusted, Counter.ByAttempt)
		bot.EditMessage(m, bot.Msgid[0])
		time.Sleep(1 * time.Second)
	}
	Synchronise.WG.Done()
}

func AutoCounter() {
	var msgText string
	for {
		if Variables.fullbypassed {
			break
		}
		before := Counter.Attempt
		time.Sleep(1 * time.Second)
		Counter.RequestPerSec = Counter.Attempt - before
		msgText = fmt.Sprintf("∞ AutoClaimer - Att: %d, R/s: %d, R/L: %d, E: %d", Counter.Attempt, Counter.RequestPerSec, Counter.RateLimit, Counter.Error)
		bot.EditMessage(msgText, bot.Msgid[1])
	}
	Synchronise.WG.Done()
}
