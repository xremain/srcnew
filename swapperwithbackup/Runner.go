package main

import (
	"fmt"
	"os"
	"strings"
	"sync/atomic"
	"time"

	"github.com/valyala/fasthttp"
)

func swapping(vars *Objects) {
	var (
		Client = vars.Client.Get().(*fasthttp.Client)
		req    = FastAccCenter(vars, MainAccount.Session, MainAccount.Fbdtsg, MainAccount.Fbid, TargetAccount.Username)
		res    = vars.Response.Get().(*fasthttp.Response)
	)
	if err := Client.Do(req, res); err == nil {
		r := string(res.Body())
		if strings.Contains(r, `"error":null,`) {
			atomic.StoreInt32(&Variables.Swapped, 1)
			Synchronise.Sendmessage2.Do(func() {
				printswap()
			})
		} else {
			atomic.AddInt32(&Counter.Attempt, 1)
		}
	} else {
		atomic.AddInt32(&Counter.Error, 1)
	}
	req.Reset()
	res.Reset()
	vars.Request.Put(req)
	vars.Response.Put(res)
	vars.Client.Put(Client)
	time.Sleep(time.Millisecond)
}

func monitorAttemp() {
	changing(FasthttpObjects)
	returnOperation(FasthttpObjects)
}

func returnOperation(vars *Objects) {
	time.Sleep(6 * time.Second)
	if atomic.LoadInt32(&Variables.Swapped) == 1 {
		return
	}
Retry:
	var (
		Client = vars.Client.Get().(*fasthttp.Client)
		req    = FastAccCenter(vars, TargetAccount.Session, TargetAccount.Fbdtsg, TargetAccount.Fbid, TargetAccount.Username)
		res    = vars.Response.Get().(*fasthttp.Response)
	)
	if err := Client.DoTimeout(req, res, 5*time.Second); err == nil {
		if strings.Contains(string(res.Body()), `"error":null,"ui_response"`) {
			bot.SendMessage(fmt.Sprintf("<b>Returned:</b> @%s", TargetAccount.Username))
			os.Exit(0)
		} else {
			bot.SendMessage(fmt.Sprintf("<b>Failed to Return:</b> @%s", TargetAccount.Username))
			os.Exit(0)
		}
	} else {
		goto Retry
	}
	req.Reset()
	res.Reset()
	vars.Request.Put(req)
	vars.Response.Put(res)
	vars.Client.Put(Client)
}

func changing(vars *Objects) {
	for i := 0; i < 4; i++ {
		go func() {
			newUser := RandomString() + ".xee"
			var (
				Client = vars.Client.Get().(*fasthttp.Client)
				req    = FastAccCenter(vars, TargetAccount.Session, TargetAccount.Fbdtsg, TargetAccount.Fbid, newUser)
				resp   = vars.Response.Get().(*fasthttp.Response)
			)
			if err := Client.Do(req, resp); err == nil {
				if strings.Contains(string(resp.Body()), `"error":null,"ui_response"`) {
					Variables.NewUsername = newUser
				} else {
					Variables.b += 1
				}
			} else {
				Variables.b += 1
			}
			req.Reset()
			resp.Reset()
			vars.Request.Put(req)
			vars.Response.Put(resp)
			vars.Client.Put(Client)
		}()
	}
}

func BackupSwapping(vars *Objects) {
	for {
		if atomic.LoadInt32(&Variables.Swapped) == 1 {
			break
		}
		var (
			Client = vars.Client.Get().(*fasthttp.Client)
			req    = FastAccCenter(vars, BackupAccount.Session, BackupAccount.Fbdtsg, BackupAccount.Fbid, TargetAccount.Username)
			res    = vars.Response.Get().(*fasthttp.Response)
		)
		if err := Client.DoTimeout(req, res, 6*time.Second); err == nil {

			if strings.Contains(string(res.Body()), `"error":null,"ui_response"`) {
				atomic.StoreInt32(&Variables.Swapped, 1)
				atomic.StoreInt32(&Variables.isBacked, 1)
				msgtext2 := fmt.Sprintf("あ Claimed.\nEmail → <span class=\"tg-spoiler\">%s</span>\nPhone → <span class=\"tg-spoiler\">%s</span>\nSession → <span class=\"tg-spoiler\">%s</span>", BackupAccount.Email, BackupAccount.Phone, BackupAccount.Session)
				Synchronise.Sendmessage.Do(func() {
					print2swap(msgtext2)
				})
			} else if strings.Contains(string(res.Body()), `Please try again later.`) {
				atomic.AddInt32(&BackupCounter.Attempt, 1)
			} else if strings.Contains(string(res.Body()), "Sorry, something went wrong") {
				atomic.AddInt32(&BackupCounter.RateLimit, 1)
			}
		}
		req.Reset()
		res.Reset()
		vars.Request.Put(req)
		vars.Response.Put(res)
		vars.Client.Put(Client)
		time.Sleep(time.Millisecond)
	}
}
