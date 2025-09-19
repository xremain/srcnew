package main

import (
	"crypto/tls"
	"sync"
	"time"

	"github.com/valyala/fasthttp"
	"github.com/valyala/fasthttp/fasthttpproxy"
)

func (vars *Objects) create_pool() {
	vars.Client = &sync.Pool{
		New: func() interface{} {
			return &fasthttp.Client{
				Dial:          fasthttpproxy.FasthttpHTTPDialer(Settings.Proxy),
				DialDualStack: true,
				TLSConfig: &tls.Config{
					InsecureSkipVerify: true,
				},
				MaxConnsPerHost:     1000,
				MaxIdleConnDuration: 10 * time.Second,
				ReadBufferSize:      8192,
			}
		},
	}

	vars.Request = &sync.Pool{
		New: func() interface{} {
			return fasthttp.AcquireRequest()
		},
	}

	vars.Response = &sync.Pool{
		New: func() interface{} {
			return fasthttp.AcquireResponse()
		},
	}
}

func FastAccCenter(vars *Objects) *fasthttp.Request {
	Req := vars.Request.Get().(*fasthttp.Request)
	Req.SetRequestURI("https://accountscenter.instagram.com/api/graphql/")
	Req.Header.SetMethod("POST")
	Req.Header.SetContentType("application/x-www-form-urlencoded")
	Req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:125.0) Gecko/20100101 Firefox/125.0")
	Req.Header.Set("X-Csrftoken", "mfr")
	Req.Header.Set("Sec-Fetch-Site", "same-origin")
	return Req
}

func fastInfo(vars *Objects) *fasthttp.Request {
	req := vars.Request.Get().(*fasthttp.Request)
	req.Header.SetMethod("GET")
	req.SetRequestURI("https://i.instagram.com/api/v1/accounts/current_user/?edit=true")
	req.Header.Set("User-Agent", "Instagram 275.0.0.27.98 Android")
	req.Header.Add("content-type", "application/x-www-form-urlencoded; charset=UTF-8")
	return req
}

func EditAccount(vars *Objects) *fasthttp.Request {
	Req := vars.Request.Get().(*fasthttp.Request)
	Req.SetRequestURI("https://www.instagram.com/api/v1/web/accounts/edit/")
	Req.Header.SetMethod("POST")
	Req.Header.SetContentType("application/x-www-form-urlencoded")
	Req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:125.0) Gecko/20100101 Firefox/125.0")
	Req.Header.Set("X-Csrftoken", "mfr")
	Req.Header.Set("Sec-Fetch-Site", "same-origin")
	return Req
}
