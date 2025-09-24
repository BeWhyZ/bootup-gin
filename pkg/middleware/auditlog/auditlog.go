package auditlog

import (
	"bytes"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"io"
	"net/http"
	"time"
	ginutil "example.com/cc/pkg/api/gin"
	"example.com/cc/pkg/api/log"
	"example.com/cc/pkg/httputil"
)

func Auditlog(logPayload bool, payloadSize int) gin.HandlerFunc {
	return func(c *gin.Context) {
		var (
			start     = time.Now()
			err       error
			reqBody   []byte
			reqLength int64 = c.Request.ContentLength
			buf       *bytes.Buffer
		)

		if logPayload {
			reqBody, err = readRequestBody(c.Request, payloadSize)
			if err != nil {
				logrus.WithError(err).Warningf("auditlog.readRequestBody(req, %d) with error occurred", payloadSize)
			}
			buf = new(bytes.Buffer)
			c.Writer = ginutil.NewGinResponseWriter(c.Writer, buf)
		}

		c.Next()

		// auditlog
		status := c.Writer.Status()
		fields := logrus.Fields{
			"http.proto":       c.Request.Proto,
			"http.status_code": status,
			"http.method":      c.Request.Method,
			"http.url":         c.Request.URL.String(),
			"http.ip":          c.ClientIP(),
			"http.latency_ms":  float64(time.Now().Sub(start)) / 1e6,
			"http.user_agent":  c.Request.UserAgent(),
		}
		if logPayload {
			size := buf.Len()
			if payloadSize > 0 && payloadSize < size {
				size = payloadSize
			}
			fields["http.req.len"] = reqLength
			fields["http.req.body"] = string(reqBody)
			fields["http.resp.len"] = buf.Len()
			fields["http.resp.body"] = string(buf.Next(size))
		}
		entry := log.Extract(c.Request.Context()).WithFields(fields)
		if len(c.Errors) > 0 {
			// 打印第一个错误
			entry.Errorf("%+v", c.Errors[0].Err)
			// 打印最后一个错误
			if len(c.Errors) > 1 {
				entry.Errorf("%+v", c.Errors[len(c.Errors)-1].Err)
			}
		} else {
			if status >= 500 {
				entry.Error()
			} else if status >= 400 {
				entry.Warn()
			} else {
				entry.Info()
			}
		}
	}
}

func readRequestBody(req *http.Request, size int) ([]byte, error) {
	var (
		copy io.ReadCloser
		err  error
	)
	copy, req.Body, err = httputil.DrainBody(req.Body)
	if err != nil {
		return nil, err
	}
	defer copy.Close()
	readLength := size
	// size: 0 means read all
	// ContentLength could be -1 indicates that the length is unknown.
	if cl := int(req.ContentLength); size == 0 || (cl >= 0 && cl < size) {
		readLength = cl
	}
	var reqBody = make([]byte, readLength)
	if _, err := copy.Read(reqBody); err != nil {
		// empty body
		if err == io.EOF {
			return nil, nil
		}
		return nil, err
	}
	return reqBody, nil
}
