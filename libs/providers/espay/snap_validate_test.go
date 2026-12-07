package espay

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"jaxpay-go-backend/libs/providers"
)

var extSeq atomic.Int64

func setSNAPHeaders(r *http.Request) {
	r.Header.Set("X-PARTNER-ID", "SGWJAXERTEKNOINDO")
	r.Header.Set("X-EXTERNAL-ID", fmt.Sprint(extSeq.Add(1)))
	r.Header.Set("CHANNEL-ID", "ESPAY")
}

func TestSNAPInquiryValidation(t *testing.T) {
	k, _ := rsa.GenerateKey(rand.Reader, 2048)
	c := &Client{privKey: k, espayPubKey: &k.PublicKey}
	path := "/api/webhooks/espay/v1.0/transfer-va/inquiry"
	req := func(body string, mod func(*http.Request)) (int, string) {
		ts := timestamp()
		sig, _ := c.sign("POST", path, []byte(body), ts)
		r := httptest.NewRequest("POST", path, strings.NewReader(body))
		r.Header.Set("X-TIMESTAMP", ts)
		r.Header.Set("X-SIGNATURE", sig)
		setSNAPHeaders(r)
		if mod != nil {
			mod(r)
		}
		ev, e := c.ParseCallback(r, []byte(body))
		if e == nil {
			ev.Bill = &providers.Bill{}
		}
		code, v := c.CallbackResponse(ev, e)
		b, _ := json.Marshal(v)
		return code, string(b)
	}
	ok := `{"partnerServiceId":" Espay","customerNo":"SGW","virtualAccountNo":"JXP1","inquiryRequestId":"req-1"}`

	cases := []struct {
		name, body string
		mod        func(*http.Request)
		code       int
		want       string
	}{
		{"missing header", ok, func(r *http.Request) { r.Header.Del("X-EXTERNAL-ID") }, 400, `{"responseCode":"4002402","responseMessage":"Missing Mandatory Field {X-EXTERNAL-ID}"}`},
		{"missing body field", `{"partnerServiceId":" Espay","customerNo":"SGW","inquiryRequestId":"req-1"}`, nil, 400, `{"responseCode":"4002402","responseMessage":"Missing Mandatory Field {virtualAccountNo}"}`},
		{"invalid format", `{"partnerServiceId":" Espay","customerNo":"SGW","virtualAccountNo":"JXP#1","inquiryRequestId":"req-1"}`, nil, 400, `{"responseCode":"4002401","responseMessage":"Invalid Field Format {virtualAccountNo}"}`},
		{"conflict", ok, func(r *http.Request) { r.Header.Set("X-EXTERNAL-ID", "dup") }, 0, ""},
		{"conflict again", ok, func(r *http.Request) { r.Header.Set("X-EXTERNAL-ID", "dup") }, 409, `{"responseCode":"4092400","responseMessage":"Conflict"}`},
	}
	for _, tc := range cases {
		code, got := req(tc.body, tc.mod)
		if tc.code != 0 && (code != tc.code || got != tc.want) {
			t.Errorf("%s: %d %s", tc.name, code, got)
		}
	}
	if !errors.Is(providers.MissingField("x"), providers.ErrMissingField) {
		t.Fatal("unwrap")
	}
}
