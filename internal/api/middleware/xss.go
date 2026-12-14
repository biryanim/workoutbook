package middleware

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/microcosm-cc/bluemonday"
)

func sanitizeJSONData(data interface{}, p *bluemonday.Policy) interface{} {
	switch v := data.(type) {
	case map[string]interface{}:
		for key, val := range v {
			v[key] = sanitizeJSONData(val, p)
		}
		return v
	case []interface{}:
		for i, val := range v {
			v[i] = sanitizeJSONData(val, p)
		}
		return v
	case string:
		return p.Sanitize(v)
	default:
		return v
	}
}

func XSSJSONMiddleware() gin.HandlerFunc {
	p := bluemonday.UGCPolicy()

	return func(c *gin.Context) {
		if c.Request.Method == http.MethodPost || c.Request.Method == http.MethodPut || c.Request.Method == http.MethodPatch {
			bodyBytes, err := io.ReadAll(c.Request.Body)
			if err != nil || len(bodyBytes) == 0 {
				c.Next()
				return
			}

			var jsonData interface{}
			if err := json.Unmarshal(bodyBytes, &jsonData); err != nil {
				c.Next()
				return
			}

			sanitizedData := sanitizeJSONData(jsonData, p)

			sanitizedBytes, err := json.Marshal(sanitizedData)
			if err != nil {
				c.Next()
				return
			}

			c.Request.Body = io.NopCloser(bytes.NewBuffer(sanitizedBytes))
			c.Request.ContentLength = int64(len(sanitizedBytes))
		}

		c.Next()
	}
}
