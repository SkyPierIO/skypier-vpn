// Package httpapi holds what the desktop HTTP API needs in both binaries.
package httpapi

import (
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// The names under which the UI reaches the API on this machine.
var localNames = []string{"127.0.0.1", "localhost", "skypier.localhost"}

// Protect restricts the router to the UI served on the given port, so that
// websites the user visits cannot control the VPN. It must be called before
// any route or other middleware is added.
func Protect(router *gin.Engine, port int) {
	var hosts, origins []string
	for _, name := range localNames {
		host := name + ":" + strconv.Itoa(port)
		hosts = append(hosts, host)
		origins = append(origins, "http://"+host)
	}

	config := cors.DefaultConfig()
	config.AllowOrigins = origins

	router.Use(rejectForeignRequests(hosts), cors.New(config))
}

func rejectForeignRequests(hosts []string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// A DNS rebinding site is same-origin to the browser, but it still
		// sends its own name in Host.
		if !slices.Contains(hosts, c.Request.Host) {
			c.AbortWithStatus(http.StatusForbidden)
			return
		}

		// Image tags and no-cors fetches send no Origin for CORS to check,
		// only Sec-Fetch-Site. Pages stay open to links from other sites.
		if c.GetHeader("Origin") == "" && strings.HasPrefix(c.Request.URL.Path, "/api/") {
			switch c.GetHeader("Sec-Fetch-Site") {
			case "cross-site", "same-site":
				c.AbortWithStatus(http.StatusForbidden)
				return
			}
		}

		c.Next()
	}
}
