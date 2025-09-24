package http

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/google/wire"
	"github.com/pkg/errors"
	"golang.org/x/net/context"
	"golang.org/x/net/context/ctxhttp"
	"example.com/platform/bootup/pkg/tracex"
)

type HTTPClientInterface interface {
	Post(ctx context.Context, url string, params interface{}, headerFunc ...SetHeader) (*http.Response, error)
	PostTextPlain(ctx context.Context, url string, textPlain string, headerFunc ...SetHeader) (*http.Response, error)
	SendJson(ctx context.Context, method, requestURL string, query interface{}, params interface{}, headerFunc ...SetHeader) (resp *http.Response, err error)
	PostFile(ctx context.Context, url string, params interface{}, fileField, path string, headerFunc ...SetHeader) (*http.Response, error)
	Get(ctx context.Context, requestURL string, params interface{}) (resp *http.Response, err error)
	GetWithJson(ctx context.Context, requestURL string, params interface{}) (resp *http.Response, err error)
}

var Provider = wire.NewSet(New)

type HTTPClient struct {
	Client *http.Client
}

func New(timeout time.Duration) HTTPClientInterface {
	return &HTTPClient{
		Client: &http.Client{
			Transport: http.DefaultTransport,
			Timeout:   timeout,
		},
	}
}

// PostForm do a HTTP POST with content-type as "application/x-www-form-urlencoded"
func (c *HTTPClient) PostForm(ctx context.Context, url string, params interface{}) (resp *http.Response, err error) {
	values, err := StructToURLValues(params)
	if err != nil {
		return nil, errors.Wrapf(err, "fail to convert params to url.Values, params: %+v", params)
	}
	return ctxhttp.PostForm(ctx, AnnotateClient(c.Client, url), url, values)
}

type SetHeader func(*http.Request)

func (c *HTTPClient) Post(ctx context.Context, url string, params interface{}, headerFunc ...SetHeader) (*http.Response, error) {
	body, err := json.Marshal(params)
	if err != nil {
		return nil, errors.Wrapf(err, "fail to convert params to json, params: %+v", params)
	}
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(body))
	if err != nil {
		return nil, errors.Wrap(err, "fail to new request")
	}
	if len(headerFunc) > 0 {
		headerFunc[0](req)
	}
	return ctxhttp.Do(ctx, AnnotateClient(c.Client, url), req)
}

func (c *HTTPClient) PostTextPlain(ctx context.Context, url string, textPlain string, headerFunc ...SetHeader) (*http.Response, error) {
	req, err := http.NewRequest(http.MethodPost, url, strings.NewReader(textPlain))
	if err != nil {
		return nil, errors.Wrap(err, "fail to new request")
	}

	if len(headerFunc) > 0 {
		headerFunc[0](req)
	}

	req.Header.Set("Content-Type", "text/plain")

	return ctxhttp.Do(ctx, AnnotateClient(c.Client, url), req)
}

// SendJson do a HTTP request with content-type as "application/json"
func (c *HTTPClient) SendJson(ctx context.Context, method, requestURL string, query interface{}, params interface{}, headerFunc ...SetHeader) (resp *http.Response, err error) {
	trace := tracex.Extract(ctx)
	requestURL, err = GetURLWithQuery(requestURL, query)
	trace.Infof("request url: %s", requestURL)
	if err != nil {
		return nil, errors.Wrap(err, "fail to get url")
	}
	var body []byte
	switch params.(type) {
	case []byte:
		body = params.([]byte)
	default:
		body, err = json.Marshal(params)
		if err != nil {
			return nil, errors.Wrapf(err, "fail to convert params to json, params: %+v", params)
		}
	}
	req, err := http.NewRequest(method, requestURL, bytes.NewBuffer(body))
	if err != nil {
		return nil, errors.Wrap(err, "fail to new request")
	}
	if len(headerFunc) > 0 {
		headerFunc[0](req)
	}
	req.Header.Set("Content-Type", "application/json")
	return ctxhttp.Do(ctx, AnnotateClient(c.Client, requestURL), req)
}

// Creates a new file upload http request with optional extra params
func (c *HTTPClient) PostFile(ctx context.Context, url string, params interface{}, fileField, path string, headerFunc ...SetHeader) (*http.Response, error) {
	body := new(bytes.Buffer)
	writer := multipart.NewWriter(body)
	if len(path) > 0 {
		file, err := os.Open(path)
		if err != nil {
			return nil, err
		}

		part, err := writer.CreateFormFile(fileField, path)
		if err != nil {
			return nil, err
		}
		_, err = io.Copy(part, file)
		if err != nil {
			return nil, err
		}
	}

	values, err := StructToURLValues(params)
	for key, val := range values {
		_ = writer.WriteField(key, val[0])
	}
	err = writer.Close()
	if err != nil {
		return nil, err
	}

	contentType := writer.FormDataContentType()
	req, err := http.NewRequest("POST", url, body)
	if err != nil {
		return nil, err
	}
	if len(headerFunc) > 0 {
		headerFunc[0](req)
	}
	req.Header.Set("Content-Type", contentType)
	return ctxhttp.Do(ctx, AnnotateClient(c.Client, url), req)
}

// Get attach params to base url to get the final URL
func (c *HTTPClient) Get(ctx context.Context, requestURL string, params interface{}) (resp *http.Response, err error) {
	requestURL, err = GetURLWithQuery(requestURL, params)
	if err != nil {
		return nil, err
	}
	trace := tracex.Extract(ctx).WithField("method", "HttpGet")
	trace.Debugf("requestURL + %s", requestURL)
	return ctxhttp.Get(ctx, AnnotateClient(c.Client, requestURL), requestURL)
}

// Get attach params to base url to get the final URL
func (c *HTTPClient) GetWithJson(ctx context.Context, requestURL string, params interface{}) (resp *http.Response, err error) {
	requestURL, err = GetURLWithQuery(requestURL, params, true)
	if err != nil {
		return nil, err
	}
	return c.Client.Get(requestURL)
}

func (c *HTTPClient) Do(ctx context.Context, req *http.Request) (resp *http.Response, err error) {
	return ctxhttp.Do(ctx, AnnotateClient(c.Client, req.URL.String()), req)
}

func (c *HTTPClient) GetWithHeader(ctx context.Context, url string, params interface{}, headerFunc SetHeader) (resp *http.Response, err error) {
	requestURL, err := GetURLWithQuery(url, params)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequest("GET", requestURL, nil)
	if err != nil {
		return nil, err
	}
	if headerFunc != nil {
		headerFunc(req)
	}
	return c.Do(ctx, req)
}
