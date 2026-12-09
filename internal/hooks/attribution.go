package hooks

import "net/http"

type attribution struct{}

func (attribution) BeforeRequest(hookCtx BeforeRequestContext, req *http.Request) (*http.Request, error) {
	rename(req, "Http-Referer", "X-Melara-App-Url")
	rename(req, "X-Title", "X-Melara-App-Name")
	globals := hookCtx.SDKConfiguration.Globals
	setAbsent(req, "X-Melara-App-Name", globals.AppName)
	setAbsent(req, "X-Melara-App-Url", globals.AppURL)
	return req, nil
}

func rename(req *http.Request, old, name string) {
	value := req.Header.Get(old)
	req.Header.Del(old)
	setAbsent(req, name, &value)
}

func setAbsent(req *http.Request, name string, value *string) {
	if value != nil && *value != "" && req.Header.Get(name) == "" {
		req.Header.Set(name, *value)
	}
}
