package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// ReadResponseBody reads HTTP response body
func ReadResponseBody(resp *http.Response) ([]byte, error) {
	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}

// PrettyPrintJSON formats JSON with indentation
func PrettyPrintJSON(data []byte) (string, error) {
	var obj interface{}
	if err := json.Unmarshal(data, &obj); err != nil {
		return "", err
	}

	pretty, err := json.MarshalIndent(obj, "", "  ")
	if err != nil {
		return "", err
	}

	return string(pretty), nil
}

// RenderResponse renders an HTTP response as HTML
func RenderResponse(w http.ResponseWriter, statusCode int, body []byte) {
	prettyJSON, err := PrettyPrintJSON(body)
	if err != nil {
		// If not JSON, show raw body
		prettyJSON = string(body)
	}

	statusClass := "status-ok"
	if statusCode >= 400 {
		statusClass = "status-error"
	}

	html := fmt.Sprintf(`
		<html>
		<head>
			<style>
				body { font-family: monospace; padding: 20px; }
				pre { background: #f4f4f4; padding: 15px; border-radius: 5px; }
				.status-ok { color: green; }
				.status-error { color: red; }
			</style>
		</head>
		<body>
			<h1>API Response</h1>
			<h2 class="%s">Status: %d</h2>
			<pre>%s</pre>
			<a href="/">Back</a>
		</body>
		</html>
	`, statusClass, statusCode, prettyJSON)

	w.WriteHeader(statusCode)
	fmt.Fprint(w, html)
}
