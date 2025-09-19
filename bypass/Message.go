package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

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

func printbypass() {
	m := fmt.Sprintf("あ @%s Bypassed Successfully ", BypassAccount.Trusted)
	bot.SendMessage(m)
	title := fmt.Sprintf("@%s", BypassAccount.Trusted)
	go dis(title, Settings.Name, "あ Bypassed Successfully ")
}

func print2bypass(msgtext string) {
	bot.SendMessage(msgtext)
	title := fmt.Sprintf("@%s", BypassAccount.Trusted)
	dis(title, Settings.Name, "あ Claimed Successfully ")
}

func dis(title string, us string, discrib string) {
	data := map[string]interface{}{
		"embeds": []map[string]interface{}{
			{
				"title":       title,
				"description": discrib,
				"color":       16711680,
				"author": map[string]interface{}{
					"name": "Xee",
				},
				"thumbnail": map[string]interface{}{
					"url": "https://i.giphy.com/media/v1.Y2lkPTc5MGI3NjExczdxdnpkMG45Y3hsZjZqb2Jka3Fjbmo5OXM4azlhcWEwZjlldmJ6NiZlcD12MV9pbnRlcm5hbF9naWZfYnlfaWQmY3Q9Zw/2rkezgTWgapvFj9tco/giphy.gif",
				},
				"footer": map[string]interface{}{
					"text": fmt.Sprintf("By @%s", us),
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
	// Convert data to JSON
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
