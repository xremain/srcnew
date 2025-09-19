package main

import (
	"fmt"
	"os"
	"regexp"
	"sync/atomic"
	"time"
)

func main() {
	LoadSettings()
	bot.SendMessage(fmt.Sprintf(" Target: @%s", TargetAccount.Username))
	bot.SendMessage(fmt.Sprintf(" Main: @%s", MainAccount.Username))
	if !Startqswap() {
		os.Exit(0)
	}
	if Settings.Check_Block != "off" {
		if !Checkband() {
			os.Exit(0)
		}
	}
	FasthttpObjects.create_pool()
	// ! Start Swapping
	Synchronise.WG.Add(3)
	go swapcounter()
	if BackupAccount.Session != "" {
		x := bot.SendMessage("Backup Mode On.")
		bot.Msgid[1] = regexp.MustCompile("{\"message_id\":(.*?),").FindStringSubmatch(string(x))[1]
		Synchronise.WG.Add(2)
		go Backupcounter()
		go func() {
			BackupSwapping(FasthttpObjects)
			Synchronise.WG.Done()
		}()
	}
	go func() {
		for {
			time.Sleep(500 * time.Millisecond)
			if Variables.b >= 4 {
				bot.SendMessage("<b> Target is Blocked, Swapper Stopped</b>")
				os.Exit(0)
			}
		}
	}()
	go monitorAttemp()
	Workerpool(Settings.Routines, FasthttpObjects)
	select {}
}
func Workerpool(numWorkers int, vars *Objects) {
	jobQueue := make(chan int, numWorkers)

	for i := 0; i < numWorkers; i++ {
		Synchronise.WG.Add(1)
		go worker(jobQueue, vars)
	}

	go func() {
		jobID := 0
		for {
			if atomic.LoadInt32(&Variables.Swapped) == 1 {
				close(jobQueue) // Close the queue to stop workers
				return
			}
			select {
			case jobQueue <- jobID:
				jobID++
			default:
				time.Sleep(time.Millisecond)
			}
		}
	}()

	Synchronise.WG.Wait()
}

func worker(jobQueue <-chan int, vars *Objects) {
	for jobID := range jobQueue {
		swapping(vars)
		_ = jobID
	}
	Synchronise.WG.Done()
}
