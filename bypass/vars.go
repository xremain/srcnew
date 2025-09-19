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
	Attempt, RateLimit, RequestPerSec, Error, ByAttempt int32
}

type ConfigerSettings struct {
	Proxy, WebHook, Name  string
	Routines, RsForBypass int
}

type synchronization struct {
	WG         sync.WaitGroup
	mutex      sync.Mutex
	bypassOnce sync.Once
	autoOnce   sync.Once
	mess       sync.Once
}

type Global_Variable struct {
	Swapped      bool
	scount       int
	bypassed     bool
	nchanged     int
	fullbypassed bool
}

var (
	Variables         = &Global_Variable{}
	FasthttpObjects   = &Objects{}
	BypassAccount     = &AccountsInfo{}
	Counter           = &Counters{}
	Settings          = &ConfigerSettings{}
	Synchronise       = &synchronization{}
	AutoSessions      []AccountsInfo
	bot               Bot
	Couunter_Sessions int = 1
)
