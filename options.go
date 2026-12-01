package gotiktoklive

import "net/http"

type TikTokLiveOption func(t *TikTok) error

// SigningApiKey sets the singer API key.
func SigningApiKey(apiKey string) TikTokLiveOption {
	return func(t *TikTok) error {
		t.apiKey = apiKey
		return nil
	}
}

// SigningUrl defines the signer. The default is https://tiktok.eulerstream.com. Supports any signer that supports the
// signing api as defined by https://www.eulerstream.com/docs/openapi
func SigningUrl(url string) TikTokLiveOption {
	return func(t *TikTok) error {
		t.signerUrl = url
		return nil
	}
}

// DisableSigningLimitsValidation will disable querying the signer for limits and using those as the reasonable limits
// for signing requests per second. Instead, this library will be limited to signing only 5 signing requests per minute
// and may limit functionality compared to the request limit the signer provides.
func DisableSigningLimitsValidation(t *TikTok) error {
	t.getLimits = false
	return nil
}

// EnableExperimentalEvents enables experimental events that have not been figured out yet and the API for them is not
// stable. It may also induce additional logging that might be undesirable.
func EnableExperimentalEvents(t *TikTok) error {
	t.enableExperimentalEvents = true
	return nil
}

// EnableExtraWebCastDebug an unreasonable amount of debug for library development and troubleshooting. This option
// makes no guarantee of ever having the same output and is only for development and triage purposes.
func EnableExtraWebCastDebug(t *TikTok) error {
	t.enableExtraDebug = true
	t.c.Transport = &loggingTransport{Transport: http.DefaultTransport}
	return nil
}

// EnableWSTrace will put traces for all websocket messages into the given file. The file will be overwritten so
// if you want multiple traces make sure handle giving a unique filename each startup.
func EnableWSTrace(file string) TikTokLiveOption {
	return func(t *TikTok) error {
		t.enableWSTrace = true
		t.wsTraceFile = file
		t.wsTraceChan = make(chan struct{ direction, hex string }, 50)
		return nil
	}
}

// Proxy will set a proxy for both the http client and the websocket. You can
// manually set a proxy with option or by using the HTTPS_PROXY environment variable.
// ALL_PROXY can be used to set a proxy only for the websocket.
func Proxy(url string, insecure bool) TikTokLiveOption {
	if url == "" {
		return func(t *TikTok) error {
			return nil
		}
	}
	return func(t *TikTok) error {
		return t.setProxy(url, insecure)
	}
}

// DisableInterruptHandler disables the default OS signal handler (SIGINT/SIGTERM)
// that terminates the process with os.Exit(0). Recommended when embedding
// gotiktoklive in an application or service that manages its own shutdown via Close().
func DisableInterruptHandler(t *TikTok) error {
	t.disableInterruptHandler = true
	return nil
}
