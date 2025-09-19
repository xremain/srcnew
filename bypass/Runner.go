package main

import (
	"fmt"
	"regexp"
	"strings"
	"sync/atomic"
	"time"

	"github.com/valyala/fasthttp"
)

func MonitorRs(vars *Objects) {
	bot.EditMessage(fmt.Sprintf("あ Wait for [%d] Rate to Release.", Settings.RsForBypass), bot.Msgid[0])
	for {
		if atomic.LoadInt32(&Counter.RequestPerSec) >= int32(Settings.RsForBypass) {
			go counter()
			go releaseUser(vars)
			for i := 0; i < 7; i++ {
				if i < 3 {
					go catchUser(vars)
				}
				go checkBypassed(vars)
				time.Sleep(time.Millisecond)
			}
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func releaseUser(vars *Objects) {
	for Variables.nchanged < 2 {
		if Variables.bypassed {
			break
		}
		var (
			Client = vars.Client.Get().(*fasthttp.Client)
			req    = FastAccCenter(vars)
			res    = vars.Response.Get().(*fasthttp.Response)
		)

		req.Header.Set("Cookie", "sessionid="+BypassAccount.Session)
		newUser := RandomString()
		requestBody := "fb_dtsg=" + BypassAccount.Fbdtsg +
			"&variables=%7B%22client_mutation_id%22%3A%220a528653-8d8d-4f8d-b17d-e4ed9837e351%22%2C%22family_device_id%22%3A%22device_id_fetch_ig_did%22%2C%22identity_ids%22%3A%5B%22" +
			BypassAccount.Fbid + "%22%5D%2C%22target_fx_identifier%22%3A%22FXACINFRAOBIDPERVIEWERAVPtUBICmBiZf5G0POEi_EUi2YhS-zqGG4gjQRxEIy2f4s3DwkVFYL5T577JIQiFcvahwL3fAuBZkLwpZ9qkzrWW6jaC%22%2C%22username%22%3A%22" +
			newUser + "%22%2C%22interface%22%3A%22IG_WEB%22%7D&doc_id=7081659258589245"
		req.SetBodyString(requestBody)

		if err := Client.Do(req, res); err == nil {
			if strings.Contains(string(res.Body()), `"error":null,"ui_response"`) {
				atomic.AddInt32(&Counter.ByAttempt, 1)
				Variables.nchanged++
			}
		}
		req.Reset()
		res.Reset()
		vars.Client.Put(Client)
		vars.Request.Put(req)
		vars.Response.Put(res)
	}
	Synchronise.WG.Done()
}

func checkBypassed(vars *Objects) {
	for {
		if Variables.bypassed {
			break
		}
		var (
			Client = vars.Client.Get().(*fasthttp.Client)
			req    = fastInfo(vars)
			res    = vars.Response.Get().(*fasthttp.Response)
		)

		req.Header.Add("Cookie", fmt.Sprintf("sessionid=%s", BypassAccount.Session))

		if err := Client.Do(req, res); err == nil {
			r := string(res.Body())
			if strings.Contains(r, "trusted_username") {
				tmpTrusted := regexp.MustCompile(`"trusted_username":"(.*?)"`).FindStringSubmatch(r)[1]
				user := regexp.MustCompile(`"username":"(.*?)"`).FindStringSubmatch(r)[1]
				if (tmpTrusted != BypassAccount.Trusted && user == BypassAccount.Trusted) || Variables.fullbypassed {
					Variables.bypassed = true
					if !Variables.fullbypassed {
						Synchronise.bypassOnce.Do(func() {
							printbypass()
						})
					}
				}
			} else if strings.Contains(r, `"error_title":"あ You've Been Logged Out"`) {
				Synchronise.mess.Do(func() {
					bot.SendMessage("あ Session has been logged out")
				})
				if Variables.fullbypassed {
					Synchronise.mutex.Lock()
					Variables.bypassed = true
					Synchronise.mutex.Unlock()
				}
			}
		}
		req.Reset()
		res.Reset()
		vars.Client.Put(Client)
		vars.Request.Put(req)
		vars.Response.Put(res)
	}
	Synchronise.WG.Done()
}

func catchUser(vars *Objects) {
	time.Sleep(100 * time.Millisecond)
	for {
		if Variables.bypassed {
			break
		}
		var (
			Client = vars.Client.Get().(*fasthttp.Client)
			req    = FastAccCenter(vars)
			res    = vars.Response.Get().(*fasthttp.Response)
		)
		req.Header.Set("Cookie", "sessionid="+BypassAccount.Session)
		requestBody := "fb_dtsg=" + BypassAccount.Fbdtsg +
			"&variables=%7B%22client_mutation_id%22%3A%220a528653-8d8d-4f8d-b17d-e4ed9837e351%22%2C%22family_device_id%22%3A%22device_id_fetch_ig_did%22%2C%22identity_ids%22%3A%5B%22" +
			BypassAccount.Fbid + "%22%5D%2C%22target_fx_identifier%22%3A%22FXACINFRAOBIDPERVIEWERAVPtUBICmBiZf5G0POEi_EUi2YhS-zqGG4gjQRxEIy2f4s3DwkVFYL5T577JIQiFcvahwL3fAuBZkLwpZ9qkzrWW6jaC%22%2C%22username%22%3A%22" +
			BypassAccount.Trusted + "%22%2C%22interface%22%3A%22IG_WEB%22%7D&doc_id=7081659258589245"
		req.SetBodyString(requestBody)

		if err := Client.Do(req, res); err == nil {
			if strings.Contains(string(res.Body()), `"error":null,"ui_response"`) {
				atomic.AddInt32(&Counter.ByAttempt, 1)
			}
		}
		req.Reset()
		res.Reset()
		vars.Client.Put(Client)
		vars.Request.Put(req)
		vars.Response.Put(res)
		time.Sleep(50 * time.Microsecond)
	}
	Synchronise.WG.Done()
}

func Autoclaimer(vars *Objects) {
	var (
		Client = vars.Client.Get().(*fasthttp.Client)
		req    = EditAccount(vars)
		res    = vars.Response.Get().(*fasthttp.Response)
		Acc    = Sort_Accounts()
	)

	req.Header.Set("Cookie", "sessionid="+Acc.Session)

	requestBody := fmt.Sprintf("email=%s&phone_number=%s&username=%s", Acc.Email, Acc.Phone, BypassAccount.Trusted)
	req.SetBodyString(requestBody)

	if err := Client.Do(req, res); err == nil {
		if strings.Contains(string(res.Body()), `"status":"ok"`) {
			Variables.fullbypassed = true
			msgtext := fmt.Sprintf("%s Claimed.\n\nEmail → <span class=\"tg-spoiler\">%s</span>\nPhone → <span class=\"tg-spoiler\">%s</span>\nSession → <span class=\"tg-spoiler\">%s</span>", BypassAccount.Trusted, Acc.Email, Acc.Phone, Acc.Session)
			Synchronise.autoOnce.Do(func() {
				print2bypass(msgtext)
			})
		} else if strings.Contains(string(res.Body()), `This username isn't available`) || strings.Contains(string(res.Body()), `A user with that username already exists`) {
			atomic.AddInt32(&Counter.Attempt, 1)
		} else if strings.Contains(string(res.Body()), `Please wait a few minutes before you try again`) {
			atomic.AddInt32(&Counter.RateLimit, 1)
		}
	} else {
		atomic.AddInt32(&Counter.Error, 1)
	}
	req.Reset()
	res.Reset()
	vars.Client.Put(Client)
	vars.Request.Put(req)
	vars.Response.Put(res)
}
