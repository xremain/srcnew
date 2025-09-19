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

func FastAccCenter(vars *Objects, Session string, Fbdtsg string, Fbid string, Username string) *fasthttp.Request {
	Req := vars.Request.Get().(*fasthttp.Request)
	Req.SetRequestURI("https://accountscenter.instagram.com/api/graphql/")
	Req.Header.SetMethod("POST")
	Req.Header.SetContentType("application/x-www-form-urlencoded")
	Req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:125.0) Gecko/20100101 Firefox/125.0")
	Req.Header.Set("X-Csrftoken", "mfr")
	Req.Header.Set("Sec-Fetch-Site", "same-origin")
	Req.Header.Set("Cookie", "sessionid="+Session)
	requestBody := "fb_dtsg=" + Fbdtsg +
		"&variables=%7B%22client_mutation_id%22%3A%220a528653-8d8d-4f8d-b17d-e4ed9837e351%22%2C%22family_device_id%22%3A%22device_id_fetch_ig_did%22%2C%22identity_ids%22%3A%5B%22" +
		Fbid + "%22%5D%2C%22target_fx_identifier%22%3A%22FXACINFRAOBIDPERVIEWERAVPtUBICmBiZf5G0POEi_EUi2YhS-zqGG4gjQRxEIy2f4s3DwkVFYL5T577JIQiFcvahwL3fAuBZkLwpZ9qkzrWW6jaC%22%2C%22username%22%3A%22" +
		Username + "%22%2C%22interface%22%3A%22IG_WEB%22%7D&doc_id=7081659258589245"
	Req.SetBodyString(requestBody)
	return Req
}
