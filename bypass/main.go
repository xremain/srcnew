package main

import (
	"os"
	"regexp"
	"time"
)

func main() {
	LoadSettings()
	if BypassAccount.Trusted == "" {
		bot.SendMessage("あ Username Doesn't 14day .")
		os.Exit(0)
	}
	createinfo()
	if !Startq() {
		os.Exit(0)
	}
	FasthttpObjects.create_pool()
	// ! Start Auto
	by := bot.SendMessage("あ Auto Online.")
	bot.Msgid[1] = regexp.MustCompile("{\"message_id\":(.*?),").FindStringSubmatch(string(by))[1]
	// ! Start Bypassing
	Synchronise.WG.Add(2)
	go AutoCounter()
	go MonitorRs(FasthttpObjects)
	Workerpool()
	Synchronise.WG.Wait()
}

func Workerpool() {
	taskChannel := make(chan int, Settings.Routines)
	Synchronise.WG.Add(Settings.Routines)
	for i := 0; i < Settings.Routines; i++ {
		go workerauto(taskChannel)
	}
	go func() {
		jobID := 0
		for {
			if Variables.fullbypassed || Variables.bypassed {
				time.Sleep(time.Second)
				close(taskChannel)
				return
			}
			select {
			case taskChannel <- jobID:
				jobID++
			default:
				time.Sleep(time.Millisecond)
			}
		}
	}()
}

func workerauto(jobQueue <-chan int) {
	for jobID := range jobQueue {
		Autoclaimer(FasthttpObjects)
		_ = jobID
	}
	Synchronise.WG.Done()
}
