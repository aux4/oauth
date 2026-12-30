// Test-only OAuth provider and sync service. Bind to loopback only.
package main

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
)

func main() {
	port := os.Args[1]
	var objects sync.Map
	objects.Store("/oauth-sessions/expiredsessionaaaaaaaa.json", []byte(`{"code":"OLD","ts":1}`))
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		out := json.NewEncoder(w)
		switch r.URL.Path {
		case "/token", "/token-basic":
			suffix := ""
			id := "mockid"
			if r.URL.Path == "/token-basic" {
				user, pass, ok := r.BasicAuth()
				if !ok || user != "CID" || pass != "CSECRET" {
					w.WriteHeader(401)
					return
				}
				if r.PostFormValue("client_secret") != "" {
					w.WriteHeader(400)
					return
				}
				suffix = "-basic"
				id = ""
			} else if r.PostFormValue("grant_type") == "refresh_token" {
				if r.PostFormValue("refresh_token") != "mockrefresh" {
					w.WriteHeader(400)
					return
				}
				suffix = "2"
				id = ""
			} else if r.PostFormValue("grant_type") != "authorization_code" || r.PostFormValue("code") != "authcode123" || r.PostFormValue("code_verifier") != "verifier456" {
				w.WriteHeader(400)
				return
			}
			out.Encode(map[string]any{"access_token": "mockaccess" + suffix, "refresh_token": "mockrefresh" + suffix, "token_type": "bearer", "expires_in": 3600, "id_token": id})
		case "/userinfo":
			if !strings.HasPrefix(r.Header.Get("Authorization"), "Bearer mockaccess") {
				w.WriteHeader(401)
				return
			}
			io.WriteString(w, `{"id":4242,"login":"octocat","name":"The Octocat","email":"octo@example.com"}`)
		case "/mint":
			if r.Header.Get("Authorization") != "Bearer TESTTOKEN" {
				w.WriteHeader(401)
				return
			}
			var input struct{ Operations []map[string]string }
			if json.NewDecoder(r.Body).Decode(&input) != nil {
				w.WriteHeader(400)
				return
			}
			for _, op := range input.Operations {
				op["url"] = "http://127.0.0.1:" + port + "/" + op["path"]
			}
			out.Encode(map[string]any{"urls": input.Operations})
		default:
			if r.Header.Get("Authorization") != "" {
				w.WriteHeader(403)
				return
			}
			switch r.Method {
			case "PUT":
				data, _ := io.ReadAll(r.Body)
				objects.Store(r.URL.Path, data)
			case "DELETE":
				objects.Delete(r.URL.Path)
			case "GET":
				v, ok := objects.Load(r.URL.Path)
				if !ok {
					w.WriteHeader(404)
					return
				}
				w.Write(v.([]byte))
			}
		}
	})
	log.Fatal(http.ListenAndServe("127.0.0.1:"+port, nil))
}
