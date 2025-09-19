package main

import (
	"sync"
)

type Bot struct {
	Token string
	ID    string
	Msgid [3]string
}

type Objects struct {
	Client, Request, Response *sync.Pool
}

type AccountsInfo struct {
	Session, Username, Trusted, Fbid, Fbdtsg, Email, Phone string
}

type Counters struct {
	Attempt, RateLimit, RequestPerSec, Error int32
}

type ConfigerSettings struct {
	Proxy, Biography, WebHook, Name, TeleChannelUser, Discord_describ, Discord_gif, Check_Block string
	Routines                                                                                    int
}

type synchronization struct {
	Swappedmutex sync.Mutex
	Sendmessage2 sync.Once
	Sendmessage  sync.Once
	WG           sync.WaitGroup
}

type Global_Variable struct {
	b           int
	Swapped     int32
	NewUsername string
	isBacked    int32
}

var (
	Variables       = &Global_Variable{}
	Counter         = &Counters{}
	BackupCounter   = &Counters{}
	MainAccount     = &AccountsInfo{}
	TargetAccount   = &AccountsInfo{}
	BackupAccount   = &AccountsInfo{}
	Settings        = &ConfigerSettings{}
	FasthttpObjects = &Objects{}
	Synchronise     = &synchronization{}
	bot             Bot
)

var (
	dirs = map[string]map[string]string{
		"swapper": {
			"backup_session":  "swapper/Backup_Session.txt",
			"main_session":    "swapper/Main_Session.txt",
			"swapper_threads": "swapper/Swapper_threads.txt",
			"target_session":  "swapper/Target_Session.txt",
			"check_block":     "swapper/Check_Block.txt",
		},
		"setting": {
			"proxy":                "setting/proxy.txt",
			"webhook":              "setting/webhook.txt",
			"auto_sessions":        "setting/auto_sessions.txt",
			"bio":                  "setting/bio.txt",
			"swaps":                "setting/swaps_tele_channel.txt",
			"Dis-Swap Description": "setting/Dis-Swap Description.txt",
			"Dis-Swap Gif":         "setting/Dis-Swap Gif.txt",
		},
	}
)
