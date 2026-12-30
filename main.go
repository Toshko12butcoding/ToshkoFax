// Toshko Fax: a small local web server that shows the fax page and saves received files.
package main

import (
	"crypto/rand"
	_ "embed"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
)

//go:embed index.html
var page []byte

var (
	// Characters Windows does not allow, plus hidden ones that can disguise a file type.
	badChars = regexp.MustCompile(`[<>:"|?*\x00-\x1f\x{202a}-\x{202e}\x{2066}-\x{2069}]`)
	reserved = regexp.MustCompile(`(?i)^(con|prn|aux|nul|com\d|lpt\d)(\..*)?$`)
	boxName  = regexp.MustCompile(`^fax-\d{8}-\d{6}-\d{10}-[0-9a-f]{4}$`)
)

// safePath makes a name sent by someone else stay inside the inbox folder.
func safePath(name string) (string, bool) {
	var parts []string
	for _, p := range strings.Split(strings.ReplaceAll(name, `\`, "/"), "/") {
		// Trimming dots also turns ".." into nothing, so a file cannot climb out.
		p = strings.TrimRight(badChars.ReplaceAllString(p, "_"), " .")
		if reserved.MatchString(p) {
			p = "_" + p
		}
		if p != "" {
			parts = append(parts, p)
		}
	}
	path := filepath.Join(parts...)
	return path, filepath.IsLocal(path)
}

// createNew never overwrites: it adds (2), (3)... to the name instead.
func createNew(path string) (*os.File, error) {
	ext := filepath.Ext(path)
	for i, p := 2, path; i < 100; i++ {
		f, err := os.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if !errors.Is(err, fs.ErrExist) {
			return f, err
		}
		p = fmt.Sprintf("%s (%d)%s", strings.TrimSuffix(path, ext), i, ext)
	}
	return nil, fs.ErrExist
}

// save writes one received file. It never opens or runs it.
func save(inbox, box, name string, data io.Reader) error {
	rel, ok := safePath(name)
	if !ok || !boxName.MatchString(box) {
		return errors.New("bad name")
	}
	full := filepath.Join(inbox, box, rel)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		return err
	}
	f, err := createNew(full)
	if err != nil {
		return err
	}
	_, err = io.Copy(f, data)
	if err = errors.Join(err, f.Close()); err != nil {
		os.Remove(f.Name())
		return err
	}
	if runtime.GOOS == "windows" {
		// Mark it as coming from the internet, so Windows warns before running it.
		os.WriteFile(f.Name()+":Zone.Identifier", []byte("[ZoneTransfer]\r\nZoneId=3\r\n"), 0o644)
	}
	return nil
}

// handler only answers this computer's own fax page: it checks the address and a secret key.
func handler(host, key, inbox string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if r.Host != host || q.Get("k") != key {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		switch r.Method + " " + r.URL.Path {
		case "GET /":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("Referrer-Policy", "no-referrer")
			w.Write(page)
		case "POST /save":
			if err := save(inbox, q.Get("box"), q.Get("name"), r.Body); err != nil {
				fmt.Println("Could not save:", err)
				http.Error(w, "could not save", http.StatusInternalServerError)
			}
		case "POST /open":
			os.MkdirAll(inbox, 0o755)
			if runtime.GOOS == "windows" {
				exec.Command("explorer.exe", inbox).Start()
			}
		default:
			http.NotFound(w, r)
		}
	}
}

func main() {
	home, err := os.UserHomeDir()
	if err != nil {
		panic(err)
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	secret := make([]byte, 16)
	if _, err := rand.Read(secret); err != nil {
		panic(err)
	}
	key := hex.EncodeToString(secret)
	url := "http://" + l.Addr().String() + "/?k=" + key
	fmt.Println("Toshko Fax is running. Keep this window open, close it to quit.")
	fmt.Println("If the fax did not open, copy this into your browser:")
	fmt.Println(url)
	if runtime.GOOS == "windows" {
		exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	}
	http.Serve(l, handler(l.Addr().String(), key, filepath.Join(home, "Downloads", "ToshkoFax")))
}
