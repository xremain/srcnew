package main

import (
	"bufio"
	"crypto/tls"
	"fmt"
	"math/rand"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/valyala/fasthttp"
	"github.com/valyala/fasthttp/fasthttpproxy"
)

func Sortfile(filename string) []string {
	var array []string
	file, err := os.ReadFile(filename)
	if err != nil {
		os.Create(filename)
	}

	scanner := bufio.NewScanner(strings.NewReader(string(file)))
	for scanner.Scan() {
		if scanner.Text() != "" {
			array = append(array, scanner.Text())
		}
	}

	return array

}

func RandomString() string {
	Random := rand.New(rand.NewSource(time.Now().UTC().UnixNano()))
	Letters := []rune("abcdefghijklmnopqrstuwxyz123456789_")
	B := make([]rune, 9)
	for i := range B {
		B[i] = Letters[Random.Intn(len(Letters))]
	}
	return string(B)
}

func Startqswap() bool {
	if len(MainAccount.Username) <= 4 {
		bot.SendMessage("MainSession = الاصفار and TargetSession = رباعي")
		return false
	}
	if MainAccount.Fbdtsg == "" || TargetAccount.Fbdtsg == "" {
		bot.SendMessage("Missing required Facebook tokens.")
		return false
	}
	if TargetAccount.Username == TargetAccount.Trusted {
		bot.SendMessage(" Please Bypass the Username First.")
		return false
	}
	return true
}

func LoadSettings() {
	var x []string
	bot.Token = Sortfile("files\\token.txt")[0]
	bot.ID = Sortfile("files\\id.txt")[0]
	Settings.Name = Sortfile("files\\name.txt")[0]

	x = Sortfile(dirs["setting"]["swaps"])
	if len(x) > 0 {
		Settings.TeleChannelUser = x[0]
	} else {
		Settings.TeleChannelUser = "0"
	}
	x = Sortfile(dirs["setting"]["proxy"])
	if len(x) > 0 {
		Settings.Proxy = x[0]
	} else {
		bot.SendMessage(" Proxy is not found, Set it in Settings")
		os.Exit(0)
	}
	x = Sortfile(dirs["swapper"]["swapper_threads"])
	if len(x) > 0 {
		Settings.Routines, _ = strconv.Atoi(x[0])
		if Settings.Routines < 1 {
			bot.SendMessage(" Threads is less than 1")
			os.Exit(0)
		}
	} else {
		bot.SendMessage(" Threads is Empty, Set it")
		os.Exit(0)
	}

	x = Sortfile(dirs["swapper"]["main_session"])
	if len(x) > 0 {
		InfoAccount := x[0]
		split := strings.Split(InfoAccount, "|")
		MainAccount.Session = split[0]
		MainAccount.Fbid = split[1]
		MainAccount.Email = split[2]
		MainAccount.Phone = split[3]
		MainAccount.Username = split[4]
		MainAccount.Trusted = split[5]
		MainAccount.Fbdtsg = split[6]
	} else {
		bot.SendMessage(" Main Sesion is empty or not found")
		os.Exit(0)
	}
	x = Sortfile(dirs["swapper"]["target_session"])
	if len(x) > 0 {
		InfoTargetAccount := x[0]
		split := strings.Split(InfoTargetAccount, "|")
		TargetAccount.Session = split[0]
		TargetAccount.Fbid = split[1]
		TargetAccount.Email = split[2]
		TargetAccount.Phone = split[3]
		TargetAccount.Username = split[4]
		TargetAccount.Trusted = split[5]
		TargetAccount.Fbdtsg = split[6]
	} else {
		bot.SendMessage(" Target Session is Empty or not found")
		os.Exit(0)
	}

	x = Sortfile(dirs["swapper"]["backup_session"])
	if len(x) > 0 {
		InfoBackup := x[0]
		if InfoBackup != "" {
			split := strings.Split(InfoBackup, "|")
			BackupAccount.Session = split[0]
			BackupAccount.Fbid = split[1]
			BackupAccount.Email = split[2]
			BackupAccount.Phone = split[3]
			BackupAccount.Username = split[4]
			BackupAccount.Fbdtsg = split[6]
		}
	}
	webhookFile := Sortfile(dirs["setting"]["webhook"])
	if len(webhookFile) > 0 {
		Settings.WebHook = webhookFile[0]
	}
	bioFile := Sortfile(dirs["setting"]["bio"])
	if len(bioFile) > 0 {
		Settings.Biography = bioFile[0]
	} else {
		Settings.Biography = "Xee Swapper Tool t.me/XeeRider"
	}
	x = Sortfile(dirs["setting"]["Dis-Swap Description"])
	if len(x) > 0 {
		Settings.Discord_describ = x[0]
	} else {
		Settings.Discord_describ = " Swapped Successfully"
	}
	x = Sortfile(dirs["setting"]["Dis-Swap Gif"])
	if len(x) > 0 {
		Settings.Discord_gif = x[0]
	} else {
		Settings.Discord_gif = "https://i.giphy.com/media/mWeDPFbZvTc2303gHC/giphy.gif"
	}
	x = Sortfile(dirs["swapper"]["check_block"])
	if len(x) > 0 {
		Settings.Check_Block = x[0]
	} else {
		Settings.Check_Block = "on"
	}
}

func Checkband() bool {
	id := bot.SendMessage(fmt.Sprintf(" Checking Block: @%s", MainAccount.Username))
	bot.Msgid[2] = regexp.MustCompile("{\"message_id\":(.*?),").FindStringSubmatch(string(id))[1]
Retry:
	url := "https://accountscenter.instagram.com/api/graphql/"
	req := fasthttp.AcquireRequest()
	defer fasthttp.ReleaseRequest(req)
	req.SetRequestURI(url)
	req.Header.SetMethod("POST")
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:125.0) Gecko/20100101 Firefox/125.0")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded; charset=UTF-8")
	req.Header.Set("X-Csrftoken", "misindsdg")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	req.Header.Set("Cookie", "sessionid="+MainAccount.Session)
	resp := fasthttp.AcquireResponse()
	defer fasthttp.ReleaseResponse(resp)
	Client := &fasthttp.Client{
		Dial:          fasthttpproxy.FasthttpHTTPDialer(Settings.Proxy),
		DialDualStack: true,
		TLSConfig: &tls.Config{
			InsecureSkipVerify: true,
		},
		MaxConnsPerHost:     1000,
		MaxIdleConnDuration: 10 * time.Second,
		ReadBufferSize:      8192,
	}
	newUser := RandomString() + ".xeee"
	requestBody := "fb_dtsg=" + MainAccount.Fbdtsg +
		"&variables=%7B%22client_mutation_id%22%3A%220a528653-8d8d-4f8d-b17d-e4ed9837e351%22%2C%22family_device_id%22%3A%22device_id_fetch_ig_did%22%2C%22identity_ids%22%3A%5B%22" +
		MainAccount.Fbid + "%22%5D%2C%22target_fx_identifier%22%3A%22FXACINFRAOBIDPERVIEWERAVPtUBICmBiZf5G0POEi_EUi2YhS-zqGG4gjQRxEIy2f4s3DwkVFYL5T577JIQiFcvahwL3fAuBZkLwpZ9qkzrWW6jaC%22%2C%22username%22%3A%22" +
		newUser + "%22%2C%22interface%22%3A%22IG_WEB%22%7D&doc_id=7081659258589245"
	req.SetBodyString(requestBody)
	if err := Client.DoTimeout(req, resp, 5*time.Second); err == nil {
		if strings.Contains(string(resp.Body()), `"error":null,"ui_response"`) {
			bot.EditMessage(fmt.Sprintf(" CheckBlock Good: @%s", newUser), bot.Msgid[2])
			return true
		} else {
			bot.EditMessage(" MainSession is Blocked .", bot.Msgid[2])
			return false
		}
	} else {
		if strings.Contains(err.Error(), "407") {
			bot.SendMessage(" Check Your Proxy")
			return false
		} else {
			goto Retry
		}
	}
}
