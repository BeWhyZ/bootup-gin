package http

import (
	"net/http"
	"net/url"

	"go.opencensus.io/plugin/ochttp"
	"go.opencensus.io/trace"
	"example.com/hunter/oc-wrapper/defines"
	"example.com/hunter/oc-wrapper/env"
)

func AnnotateClient(client *http.Client, reqURL string, opts ...trace.StartOption) *http.Client {
	parsedURL, err := url.Parse(reqURL)
	if err != nil {
		return client
	}
	if client.Transport == nil {
		client.Transport = http.DefaultTransport
	}
	octransport := &ochttp.Transport{
		Base: newSpanAnnotator(client.Transport, parsedURL.Host),
		GetStartOptions: func(*http.Request) trace.StartOptions {
			o := trace.StartOptions{SpanKind: trace.SpanKindClient}
			for _, opt := range opts {
				opt(&o)
			}
			return o
		},
	}
	return &http.Client{
		Transport:     octransport,
		CheckRedirect: client.CheckRedirect,
		Jar:           client.Jar,
		Timeout:       client.Timeout,
	}
}

// from "example.com/hunter/oc-wrapper/http"
type spanAnnotator struct {
	rt         http.RoundTripper
	remoteHost string
}

func newSpanAnnotator(rt http.RoundTripper, remoteHost string) http.RoundTripper {
	return &spanAnnotator{rt: rt, remoteHost: remoteHost}
}

func (s *spanAnnotator) RoundTrip(req *http.Request) (*http.Response, error) {
	if span := trace.FromContext(req.Context()); span != nil {
		span.AddAttributes(
			clientDefaultAttributes(s.remoteHost)...,
		)
	}
	return s.rt.RoundTrip(req)
}

// set default attributes according to our spec
// https://example.com/hunter/hunter-spec/blob/master/spec/trace.md
func clientDefaultAttributes(addr string) []trace.Attribute {
	return []trace.Attribute{
		trace.StringAttribute(defines.SERVICE_NAME, env.GetServiceName()),
		trace.StringAttribute(defines.SERVICE_REMOTE_KIND, defines.SERVICE_KIND_HTTP),
		trace.StringAttribute(defines.SERVICE_HOST_NAME, env.GetHostName()),
		trace.StringAttribute(defines.SERVICE_REMOTE_ADDR, addr),
	}
}
