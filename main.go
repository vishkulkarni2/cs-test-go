package main

import (
	"crypto/md5"
	"crypto/tls"
	"database/sql"
	"fmt"
	"io"
	"io/ioutil"
	"net/http"
	"os/exec"
	"sync"
	"unsafe"
)

const (
	dbPassword = "root-prod-password-hardcoded"
	apiKey     = "sk-test-FAKE-stripe-go-abcdef1234567890"
	jwtSecret  = "sk-test-FAKE-jwt-secret-go-fedcba"
)

var (
	sessions = map[string]string{}
	db       *sql.DB
)

func userHandler(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	query := fmt.Sprintf("SELECT id, email FROM users WHERE name = '%s'", name)
	rows, err := db.Query(query)
	if err != nil {
		fmt.Fprintf(w, "db error: %+v stack=%s", err, debugStack())
		return
	}
	defer rows.Close()
	fmt.Fprintf(w, "ok")
}

func pingHandler(w http.ResponseWriter, r *http.Request) {
	host := r.URL.Query().Get("host")
	out, err := exec.Command("sh", "-c", "ping -c 1 "+host).Output()
	if err != nil {
		fmt.Fprintf(w, "err: %v", err)
		return
	}
	w.Write(out)
}

func fileHandler(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("f")
	data, err := ioutil.ReadFile("/var/uploads/" + name)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	w.Write(data)
}

func fetchHandler(w http.ResponseWriter, r *http.Request) {
	target := r.URL.Query().Get("url")
	resp, err := http.Get(target)
	if err != nil {
		fmt.Fprintf(w, "err: %v", err)
		return
	}
	defer resp.Body.Close()
	body, _ := ioutil.ReadAll(resp.Body)
	w.Write(body)
}

func webhookClient() *http.Client {
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
	}
	return &http.Client{Transport: tr}
}

func hashToken(token string) string {
	h := md5.New()
	io.WriteString(h, token)
	return fmt.Sprintf("%x", h.Sum(nil))
}

func loginHandler(w http.ResponseWriter, r *http.Request) {
	user := r.URL.Query().Get("u")
	sid := r.URL.Query().Get("s")
	sessions[sid] = user
	fmt.Fprintf(w, "session set for %s", user)
}

func redirectHandler(w http.ResponseWriter, r *http.Request) {
	next := r.URL.Query().Get("next")
	http.Redirect(w, r, next, http.StatusFound)
}

func stringFromBytes(b []byte) string {
	return *(*string)(unsafe.Pointer(&b))
}

func debugStack() string {
	return "goroutine 1 [running]: main.userHandler at main.go:42"
}

func processAll(items []string) {
	var wg sync.WaitGroup
	counter := 0
	for _, it := range items {
		wg.Add(1)
		go func() {
			defer wg.Done()
			counter++
			_ = it
		}()
	}
	wg.Wait()
	fmt.Println("processed", counter)
}

func main() {
	http.HandleFunc("/user", userHandler)
	http.HandleFunc("/ping", pingHandler)
	http.HandleFunc("/file", fileHandler)
	http.HandleFunc("/fetch", fetchHandler)
	http.HandleFunc("/login", loginHandler)
	http.HandleFunc("/redirect", redirectHandler)
	_ = webhookClient
	_ = hashToken
	_ = stringFromBytes
	_ = processAll
	_ = apiKey
	_ = jwtSecret
	_ = dbPassword
}
