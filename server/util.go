package server

import (
	"fmt"
	"net/http"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nathan-osman/certy/storage"
)

const (
	durDay  = 24 * time.Hour
	durYear = 365 * durDay
)

// When capturing the stack, we need to skip five frames:
// - runtime.Callers() itself
// - captureStack()
// - errorHandler()
// - Gin's internal recovery function
// - the call to panic()

func captureStack() string {
	var (
		pcs    = make([]uintptr, 64)
		n      = runtime.Callers(5, pcs)
		frames = runtime.CallersFrames(pcs[:n])
		lines  []string
	)
	for {
		f, more := frames.Next()
		lines = append(
			lines,
			fmt.Sprintf(
				"%s:%d\n\t%s",
				f.File,
				f.Line,
				f.Function,
			),
		)
		if !more {
			break
		}
	}
	return strings.Join(lines, "\n")
}

func ifPresent(v []string) string {
	if len(v) > 0 {
		return v[0]
	}
	return ""
}

func downloadCert(
	c *gin.Context,
	mime string,
	b []byte,
	cert *storage.Certificate,
	suffix, extension string,
) {
	v := strings.ReplaceAll(
		cert.X509.Subject.CommonName,
		" ",
		"_",
	)
	c.Header(
		"Content-Disposition",
		fmt.Sprintf(
			`attachment; filename="%s%s.%s"`,
			v,
			suffix,
			extension,
		),
	)
	c.Header("Content-Length", strconv.Itoa(len(b)))
	c.Data(http.StatusOK, mime, b)
}
