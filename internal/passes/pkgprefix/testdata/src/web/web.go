package http

type HTTPClient struct { // want `http\.HTTPClient repeats the package name`
	HTTPHeader string
}

func (client *HTTPClient) HTTPRequest() { // Method selectors use a receiver, not the package.
	const HTTPLocal = 1
	_ = HTTPLocal
}

func HttpRequest() {} // want `http\.HttpRequest repeats the package name`

const HTTPPort = 80 // want `http\.HTTPPort repeats the package name`

var (
	HTTP_Status int // want `http\.HTTP_Status repeats the package name`
	status      int
)

type HttpAlias = HTTPClient // want `http\.HttpAlias repeats the package name`

const (
	HTTP  = "http"
	HTTP2 = "h2"
)

func Httpish()     {}
func Client()      {}
func httpRequest() {}
func WebRequest()  {} // The package name is http, not the directory name web.
