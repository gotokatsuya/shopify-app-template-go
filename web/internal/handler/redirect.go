package handler

import (
	"fmt"
	"html/template"
	"net/http"
)

// IsEmbeddedRequest returns true if this looks like an embedded app request.
func IsEmbeddedRequest(r *http.Request) bool {
	// Basic check based on query param.
	return r.URL.Query().Get("embedded") == "1"
}

// WriteTopLevelRedirect writes an HTML page that redirects the top window to the given URL.
func WriteTopLevelRedirect(w http.ResponseWriter, r *http.Request, redirectURL string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	const page = `<!doctype html>
<html>
  <head>
    <meta charset="utf-8">
    <script type="text/javascript">
      (function() {
        var redirectUrl = {{.RedirectURL}};
        if (window.top === window.self) {
          // Not in an iframe, just redirect.
          window.location.href = redirectUrl;
        } else {
          // In an iframe (embedded app).
          window.top.location.href = redirectUrl;
        }
      })();
    </script>
  </head>
  <body>
  </body>
</html>`
	tmpl := template.Must(template.New("redirect").Parse(page))
	_ = tmpl.Execute(w, map[string]any{
		"RedirectURL": template.JS(fmt.Sprintf("%q", redirectURL)),
	})
}

// IsXHRRequest returns true if the request looks like an XHR/fetch call.
func IsXHRRequest(r *http.Request) bool {
	if r.Header.Get("X-Requested-With") == "XMLHttpRequest" {
		return true
	}
	accept := r.Header.Get("Accept")
	if accept != "" && (accept == "application/json" || accept == "*/*") {
		return true
	}
	return false
}

// WriteReauthorizeHeaders writes the Shopify reauth headers and a 401 status.
func WriteReauthorizeHeaders(w http.ResponseWriter, reauthURL string) {
	w.Header().Set("X-Shopify-API-Request-Failure-Reauthorize", "1")
	w.Header().Set("X-Shopify-API-Request-Failure-Reauthorize-Url", reauthURL)
	w.WriteHeader(http.StatusUnauthorized)
}
