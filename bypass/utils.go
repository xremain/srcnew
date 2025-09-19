package main

import (
	"bufio"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"time"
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

func Sort_Accounts() AccountsInfo {
	if len(AutoSessions) <= Couunter_Sessions {
		Couunter_Sessions = 1
	} else {
		Couunter_Sessions++
	}
	return AutoSessions[Couunter_Sessions-1]
}

func createinfo() {
	var a []string = Sortfile("setting\\auto_sessions.txt")
	if len(a) != 0 {
		for _, v := range a {
			var acc AccountsInfo
			acc.Session = strings.Split(v, "|")[0]
			acc.Fbdtsg = strings.Split(v, "|")[1]
			acc.Email = strings.Split(v, "|")[2]
			acc.Fbid = strings.Split(v, "|")[3]
			acc.Phone = strings.Split(v, "|")[4]
			AutoSessions = append(AutoSessions, acc)
		}
	} else {
		bot.SendMessage("あ Set Auto Sessions is not found .")
		os.Exit(0)
	}
	Variables.scount = len(AutoSessions)
}

func RandomString() string {
	Random := rand.New(rand.NewSource(time.Now().UTC().UnixNano()))
	Letters := []rune("abcdefghijklmnopqrstuwxyz123456789_")
	B := make([]rune, 10)
	for i := range B {
		B[i] = Letters[Random.Intn(len(Letters))]
	}
	return string(B)
}

func Startq() bool {
	if len(BypassAccount.Username) <= 4 && BypassAccount.Username != BypassAccount.Trusted {
		bot.SendMessage("<b>あ It's already bypassed</b>")
		return false
	}
	return true
}

func LoadSettings() {
	var x []string
	bot.Token = Sortfile("files\\token.txt")[0]
	bot.ID = Sortfile("files\\id.txt")[0]
	Settings.Name = Sortfile("files\\name.txt")[0]
	x = Sortfile("setting\\proxy.txt")
	if len(x) > 0 {
		Settings.Proxy = x[0]
	} else {
		bot.SendMessage("あ Set Proxy is Empty , in Settings ")
		os.Exit(0)
	}

	x = Sortfile("bypass\\bypass_threads.txt")
	if len(x) > 0 {
		Settings.Routines, _ = strconv.Atoi(x[0])
		if Settings.Routines < 1 {
			bot.SendMessage("あ Threads is less than 1")
			os.Exit(0)
		}
	} else {
		bot.SendMessage("あ Threads is Empty, Set it")
		os.Exit(0)
	}

	x = Sortfile("bypass\\bypass_session.txt")
	if len(x) > 0 {
		InfoAccount := x[0]
		split := strings.Split(InfoAccount, "|")
		BypassAccount.Session = split[0]
		BypassAccount.Fbid = split[1]
		BypassAccount.Email = split[2]
		BypassAccount.Phone = split[3]
		BypassAccount.Username = split[4]
		BypassAccount.Trusted = split[5]
		BypassAccount.Fbdtsg = split[6]
	} else {
		bot.SendMessage("あ BypassSession is empty or not found")
		os.Exit(0)
	}
	x = Sortfile("bypass\\RsForBypass.txt")
	if len(x) > 0 {
		Settings.RsForBypass, _ = strconv.Atoi(x[0])
		if Settings.RsForBypass == 0 {
			Settings.RsForBypass = 1
		}
	}
	webhookFile := Sortfile("setting\\webhook.txt")
	if len(webhookFile) > 0 {
		Settings.WebHook = webhookFile[0]
	}
}
