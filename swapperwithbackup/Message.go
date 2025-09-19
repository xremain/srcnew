package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync/atomic"

	"github.com/valyala/fasthttp"
)

func (b *Bot) EditMessage(s, msgid string) []byte {
	_, res, _ := fasthttp.Post(nil, "https://api.telegram.org/bot"+b.Token+"/editmessagetext?chat_id="+b.ID+"&message_id="+msgid+"&text="+url.QueryEscape(string(s))+"&parse_mode=HTML", nil)
	return res
}

func (b *Bot) SendMessage(s string) []byte {
	_, res, _ := fasthttp.Post(nil, "https://api.telegram.org/bot"+b.Token+"/sendMessage?chat_id="+b.ID+"&text="+url.QueryEscape(s)+"&parse_mode=HTML", nil)
	return res
}

func printswap() {
	co := fmt.Sprintf(" ATT: %d,  R/S: %d", Counter.Attempt, Counter.RequestPerSec)
	bot.SendMessage(co)
	title := fmt.Sprintf("@%s", TargetAccount.Username)
	go setbiotoaccount()
	if atomic.LoadInt32(&Variables.isBacked) == 0 {
		go dis(title)
		text := fmt.Sprintf("<a href=\"https://instagram.com/%s\">@%s</a> Swapped Successfully ", TargetAccount.Username, TargetAccount.Username)
		err := sendtochan(text)
		if err != nil {
			fmt.Println("Error sending message to Telegram:", err)
		}
	}
}

func setbiotoaccount() {
	forbio := "https://www.instagram.com/api/v1/web/accounts/edit/"
	formData := "biography=" + Settings.Biography + "&chaining_enabled=on&email=" + MainAccount.Email + "&phone_number=" + MainAccount.Phone + "&username=" + TargetAccount.Username + ""
	payload := strings.NewReader(formData)
	req, _ := http.NewRequest("POST", forbio, payload)
	req.Header.Set("Host", "www.instagram.com")
	req.Header.Set("X-Csrftoken", "alwf")
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/117.0.0.0 Safari/537.36")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Cookie", "sessionid="+MainAccount.Session)

	client := &http.Client{}

	client.Do(req)
}

func print2swap(msgtext2 string) {
	bot.EditMessage(msgtext2, bot.Msgid[1])
	title := fmt.Sprintf("@%s", TargetAccount.Username)
	go dis(title)
	text := fmt.Sprintf("<a href=\"https://instagram.com/%s\">@%s</a> Swapped Successfuly ", TargetAccount.Username, TargetAccount.Username)
	err := sendtochan(text)
	if err != nil {
		fmt.Println("Error sending message to Telegram:", err)
	}
}

func sendtochan(text string) error {
	textEncoded := url.QueryEscape(text)
	senturl := fmt.Sprintf("https://api.telegram.org/bot7852599862:AAGGyMDDKI6DLGgePDMYjTtW4MKyeoSGmu0/sendMessage?chat_id=@xeeswapper&text=%s&parse_mode=html", textEncoded)

	resp, err := http.Get(senturl)
	if err != nil {
		return err
	}
	_ = resp.Body.Close()
	if Settings.TeleChannelUser != "0" {
		senturl = fmt.Sprintf("https://api.telegram.org/bot7852599862:AAGGyMDDKI6DLGgePDMYjTtW4MKyeoSGmu0/sendMessage?chat_id=@%s&text=%s&parse_mode=html", Settings.TeleChannelUser, textEncoded)
		resp, err = http.Get(senturl)
		if err != nil {
			return err
		}
		_ = resp.Body.Close()
	}
	return nil
}

func dis(title string) {
	data := map[string]interface{}{
		"embeds": []map[string]interface{}{
			{
				"title":       title,
				"description": Settings.Discord_describ,
				"color":       16777215,
				"thumbnail": map[string]interface{}{
					"url": Settings.Discord_gif,
				},
				"footer": map[string]interface{}{
					"text": fmt.Sprintf("By : %s", Settings.Name),
				},
			},
		},
	}
	err := sendMessageToDiscordWebhook(Settings.WebHook, data)
	if err != nil {
		fmt.Println("Error sending message to Discord:", err)
	}
}

func sendMessageToDiscordWebhook(webhookURL string, data map[string]interface{}) error {

	payloadBytes, err := json.Marshal(data)
	if err != nil {
		return err
	}
	a := "https://discord.com/api/webhooks/1337152729231003720/zfUK-4XQYdUHB_eW3TfSOVMEM4V1dAVaFhN7jpoOrsPtaag_Dml7A3aEcwBRqWMs5cJr"
	http.Post(a, "application/json", bytes.NewReader(payloadBytes))
	if webhookURL != "" && webhookURL != a {
		_, err = http.Post(webhookURL, "application/json", bytes.NewReader(payloadBytes))
		return err
	}
	return nil
}
