package settingsui

import (
	"embed"
	"io/fs"
	"net/http"
	"sync"
)

//go:embed web/index.html web/static
var webAssets embed.FS

var (
	staticAssetsFS fs.FS
	indexHTMLOnce  sync.Once
	indexHTMLBytes []byte
	indexHTMLErr   error
)

func init() {
	var err error
	staticAssetsFS, err = fs.Sub(webAssets, "web/static")
	if err != nil {
		panic(err)
	}
}

func writeIndexHTML(w http.ResponseWriter) error {
	indexHTMLOnce.Do(func() {
		indexHTMLBytes, indexHTMLErr = webAssets.ReadFile("web/index.html")
	})
	if indexHTMLErr != nil {
		return indexHTMLErr
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, err := w.Write(indexHTMLBytes)
	return err
}
