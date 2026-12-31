package server

import (
	"bytes"
	"compress/gzip"
	"io/fs"
	"net/http"
	"path"
	"strconv"
	"strings"
)

// Only text shrinks. Set each type here because browsers sniff nothing under
// nosniff, so a compressed script without its type would be blocked.
var gzipTypes = map[string]string{
	".js":  "text/javascript; charset=utf-8",
	".css": "text/css; charset=utf-8",
	".svg": "image/svg+xml",
}

// gzipAssets compresses the hashed assets once at startup, not on each request.
// A file that cannot be compressed is left out and served in its original form.
func gzipAssets(distFS fs.FS) map[string][]byte {
	packed := make(map[string][]byte)
	_ = fs.WalkDir(distFS, "assets", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || gzipTypes[path.Ext(name)] == "" {
			return err
		}
		data, err := fs.ReadFile(distFS, name)
		if err != nil {
			return err
		}
		var out bytes.Buffer
		zw := gzip.NewWriter(&out)
		if _, err = zw.Write(data); err != nil {
			return err
		}
		if err = zw.Close(); err != nil {
			return err
		}
		if out.Len() < len(data) {
			packed[name] = out.Bytes()
		}
		return nil
	})
	return packed
}

// serveGzip reports false when the caller should send the original file.
func serveGzip(w http.ResponseWriter, r *http.Request, name string, packed map[string][]byte) bool {
	data, ok := packed[name]
	if !ok {
		return false
	}
	// Caches must keep the compressed and original copies apart.
	w.Header().Add("Vary", "Accept-Encoding")
	if !acceptsGzip(r.Header.Get("Accept-Encoding")) {
		return false
	}
	w.Header().Set("Content-Type", gzipTypes[path.Ext(name)])
	w.Header().Set("Content-Encoding", "gzip")
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		_, _ = w.Write(data)
	}
	return true
}

// acceptsGzip requires an explicit gzip entry that is not refused with q=0.
func acceptsGzip(header string) bool {
	for _, part := range strings.Split(header, ",") {
		name, params, _ := strings.Cut(part, ";")
		if !strings.EqualFold(strings.TrimSpace(name), "gzip") {
			continue
		}
		weight, found := strings.CutPrefix(strings.ToLower(strings.TrimSpace(params)), "q=")
		if !found {
			return true
		}
		q, err := strconv.ParseFloat(strings.TrimSpace(weight), 64)
		return err == nil && q > 0
	}
	return false
}
