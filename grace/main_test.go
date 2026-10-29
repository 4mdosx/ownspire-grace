package main

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestEnrollmentAuthorizationAndTopology(t *testing.T) {
	c := Config{CIDR: "10.77.0.0/30", NetworkID: "test", AdminToken: "admin"}
	s, e := openController(t.TempDir(), c)
	if e != nil {
		t.Fatal(e)
	}
	defer s.db.Close()
	call := func(method, path, token, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		s.ServeHTTP(w, r)
		return w
	}
	if w := call("GET", "/v1/admin/nodes", "node", ""); w.Code != http.StatusUnauthorized {
		t.Fatal(w.Code)
	}
	tok := "enroll"
	s.db.Exec("INSERT INTO tokens VALUES(?,?)", hash(tok), int64(4102444800))
	key := base64.StdEncoding.EncodeToString(make([]byte, 32))
	body := `{"token":"enroll","name":"one","public_key":"` + key + `"}`
	if w := call("POST", "/v1/join", "", body); w.Code != 201 {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := call("POST", "/v1/join", "", body); w.Code != 401 {
		t.Fatal("token replay accepted", w.Code)
	}
	var enrolled struct {
		ID    string `json:"node_id"`
		Token string `json:"node_token"`
	}
	// A second node with a distinct key verifies IP uniqueness and hub routing.
	s.db.Exec("INSERT INTO tokens VALUES(?,?)", hash("second"), int64(4102444800))
	raw := make([]byte, 32)
	raw[0] = 1
	second := call("POST", "/v1/join", "", `{"token":"second","name":"two","public_key":"`+base64.StdEncoding.EncodeToString(raw)+`"}`)
	if second.Code != 201 {
		t.Fatal(second.Body.String())
	}
	json.Unmarshal(second.Body.Bytes(), &enrolled)
	if w := call("GET", "/v1/config", enrolled.Token, ""); w.Code != 403 {
		t.Fatal("unapproved node has config", w.Code)
	}
	ns, e := s.nodes()
	if e != nil || len(ns) != 2 || ns[0].Address != "10.77.0.1" {
		t.Fatal(ns, e)
	}
	if w := call("PUT", "/v1/admin/nodes/"+ns[0].ID, "admin", `{"approved":true,"gateway":true,"endpoint":"vpn.example.com:51820"}`); w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := call("PUT", "/v1/admin/nodes/"+ns[0].ID, "admin", `{"approved":true,"gateway":true,"endpoint":"invalid"}`); w.Code != 400 {
		t.Fatal(w.Code)
	}
}
func TestRenderKeepsPrivateKeyLocal(t *testing.T) {
	c := Config{PrivateKey: "local-private"}
	d := Desired{Address: "10.77.0.2/32", Peers: []Peer{{PublicKey: "public", AllowedIPs: "10.77.0.0/24", Endpoint: "vpn:51820"}}}
	b := render(c, d)
	if !strings.Contains(b, "PrivateKey = local-private") || !strings.Contains(b, "PersistentKeepalive = 25") {
		t.Fatal(b)
	}
}

func TestRejectUnsafeControllerTransport(t *testing.T) {
	if e := request(Config{Controller: "http://192.0.2.1"}, "secret", "GET", "/v1/config", nil, nil); e == nil {
		t.Fatal("plaintext remote transport accepted")
	}
}
