package main

import (
	"bytes"
	"context"
	"crypto/ecdh"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/netip"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"gopkg.in/yaml.v3"
	_ "modernc.org/sqlite"
)

type Config struct {
	Role       string `yaml:"role"`
	Name       string `yaml:"name"`
	Listen     string `yaml:"listen"`
	Controller string `yaml:"controller"`
	CIDR       string `yaml:"cidr"`
	NetworkID  string `yaml:"network_id"`
	Interface  string `yaml:"interface"`
	AdminToken string `yaml:"admin_token"`
	NodeID     string `yaml:"node_id"`
	NodeToken  string `yaml:"node_token"`
	PrivateKey string `yaml:"private_key"`
	PublicKey  string `yaml:"public_key"`
}
type Node struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	PublicKey string `json:"public_key"`
	Address   string `json:"address"`
	Approved  bool   `json:"approved"`
	Gateway   bool   `json:"gateway"`
	Endpoint  string `json:"endpoint"`
	LastSeen  string `json:"last_seen"`
	Report    string `json:"report"`
}
type Peer struct {
	PublicKey  string `json:"public_key"`
	Endpoint   string `json:"endpoint"`
	AllowedIPs string `json:"allowed_ips"`
}
type Desired struct {
	NetworkID  string `json:"network_id"`
	Epoch      int    `json:"leader_epoch"`
	Revision   int    `json:"revision"`
	Address    string `json:"address"`
	Gateway    bool   `json:"gateway"`
	ListenPort int    `json:"listen_port"`
	CIDR       string `json:"cidr"`
	Peers      []Peer `json:"peers"`
}
type Controller struct {
	db  *sql.DB
	cfg Config
	mu  sync.Mutex
}

func secret() string {
	b := make([]byte, 32)
	if _, e := rand.Read(b); e != nil {
		panic(e)
	}
	return hex.EncodeToString(b)
}
func hash(s string) string { b := sha256.Sum256([]byte(s)); return hex.EncodeToString(b[:]) }
func save(path string, v any) error {
	b, e := json.MarshalIndent(v, "", "  ")
	if e != nil {
		return e
	}
	return atomic(path, b)
}
func atomic(path string, b []byte) error {
	f, e := os.CreateTemp(filepath.Dir(path), ".grace-*")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	if e = f.Chmod(0600); e == nil {
		_, e = f.Write(b)
	}
	if e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e == nil {
		e = ce
	}
	if e != nil {
		return e
	}
	return os.Rename(f.Name(), path)
}
func openController(dir string, c Config) (*Controller, error) {
	db, e := sql.Open("sqlite", filepath.Join(dir, "grace.db"))
	if e != nil {
		return nil, e
	}
	db.SetMaxOpenConns(1)
	_, e = db.Exec(`PRAGMA journal_mode=WAL; PRAGMA busy_timeout=5000;
 CREATE TABLE IF NOT EXISTS meta (id INTEGER PRIMARY KEY CHECK(id=1), revision INTEGER NOT NULL);
 INSERT OR IGNORE INTO meta VALUES(1,1);
 CREATE TABLE IF NOT EXISTS tokens (hash TEXT PRIMARY KEY, expires INTEGER NOT NULL);
 CREATE TABLE IF NOT EXISTS nodes (id TEXT PRIMARY KEY, name TEXT NOT NULL, public_key TEXT UNIQUE NOT NULL, address TEXT UNIQUE NOT NULL, token TEXT UNIQUE NOT NULL, approved INTEGER NOT NULL DEFAULT 0, gateway INTEGER NOT NULL DEFAULT 0, endpoint TEXT NOT NULL DEFAULT '', last_seen TEXT NOT NULL DEFAULT '', report TEXT NOT NULL DEFAULT '');`)
	if e != nil {
		db.Close()
		return nil, e
	}
	os.Chmod(filepath.Join(dir, "grace.db"), 0600)
	return &Controller{db: db, cfg: c}, nil
}
func (s *Controller) nodes() ([]Node, error) {
	rows, e := s.db.Query("SELECT id,name,public_key,address,approved,gateway,endpoint,last_seen,report FROM nodes ORDER BY address")
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	ns := []Node{}
	for rows.Next() {
		var n Node
		if e = rows.Scan(&n.ID, &n.Name, &n.PublicKey, &n.Address, &n.Approved, &n.Gateway, &n.Endpoint, &n.LastSeen, &n.Report); e != nil {
			return nil, e
		}
		ns = append(ns, n)
	}
	return ns, rows.Err()
}
func write(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}
func decode(w http.ResponseWriter, r *http.Request, v any) error {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 65536))
	d.DisallowUnknownFields()
	if e := d.Decode(v); e != nil {
		return e
	}
	if d.Decode(new(any)) != io.EOF {
		return errors.New("extra JSON")
	}
	return nil
}
func (s *Controller) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	fail := func(code int, msg string) { write(w, code, map[string]string{"error": msg}) }
	if r.URL.Path == "/healthz" && r.Method == "GET" {
		write(w, 200, map[string]string{"status": "ok"})
		return
	}
	bearer := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	if r.URL.Path == "/v1/join" && r.Method == "POST" {
		var q struct {
			Token     string `json:"token"`
			Name      string `json:"name"`
			PublicKey string `json:"public_key"`
		}
		if decode(w, r, &q) != nil {
			fail(400, "invalid request")
			return
		}
		key, e := base64.StdEncoding.DecodeString(q.PublicKey)
		if e != nil || len(key) != 32 || strings.TrimSpace(q.Name) == "" {
			fail(400, "invalid name or key")
			return
		}
		tx, e := s.db.Begin()
		if e != nil {
			fail(500, "storage unavailable")
			return
		}
		defer tx.Rollback()
		res, e := tx.Exec("DELETE FROM tokens WHERE hash=? AND expires>?", hash(q.Token), time.Now().Unix())
		if e != nil {
			fail(500, "storage unavailable")
			return
		}
		count, _ := res.RowsAffected()
		if count != 1 {
			fail(401, "invalid or expired enrollment token")
			return
		}
		prefix, _ := netip.ParsePrefix(s.cfg.CIDR)
		used := map[string]bool{}
		rows, e := tx.Query("SELECT address FROM nodes")
		if e != nil {
			fail(500, "storage unavailable")
			return
		}
		for rows.Next() {
			var a string
			rows.Scan(&a)
			used[a] = true
		}
		rows.Close()
		address := ""
		for a := prefix.Masked().Addr().Next(); prefix.Contains(a) && prefix.Contains(a.Next()); a = a.Next() {
			if !used[a.String()] {
				address = a.String()
				break
			}
		}
		if address == "" {
			fail(409, "address pool exhausted")
			return
		}
		id, tok := secret(), secret()
		_, e = tx.Exec("INSERT INTO nodes(id,name,public_key,address,token) VALUES(?,?,?,?,?)", id, q.Name, q.PublicKey, address, hash(tok))
		if e != nil {
			fail(409, "node already registered")
			return
		}
		tx.Exec("UPDATE meta SET revision=revision+1")
		if e = tx.Commit(); e != nil {
			fail(500, "commit failed")
			return
		}
		write(w, 201, map[string]string{"node_id": id, "node_token": tok})
		return
	}
	if strings.HasPrefix(r.URL.Path, "/v1/admin/") {
		if subtle.ConstantTimeCompare([]byte(bearer), []byte(s.cfg.AdminToken)) != 1 {
			fail(401, "admin authentication required")
			return
		}
		switch {
		case r.URL.Path == "/v1/admin/tokens" && r.Method == "POST":
			tok := secret()
			_, e := s.db.Exec("INSERT INTO tokens VALUES(?,?)", hash(tok), time.Now().Add(15*time.Minute).Unix())
			if e != nil {
				fail(500, "storage failed")
				return
			}
			write(w, 201, map[string]string{"token": tok})
			return
		case r.URL.Path == "/v1/admin/nodes" && r.Method == "GET":
			ns, e := s.nodes()
			if e != nil {
				fail(500, "storage failed")
				return
			}
			write(w, 200, ns)
			return
		case strings.HasPrefix(r.URL.Path, "/v1/admin/nodes/") && r.Method == "PUT":
			id := strings.TrimPrefix(r.URL.Path, "/v1/admin/nodes/")
			var q struct {
				Approved bool   `json:"approved"`
				Gateway  bool   `json:"gateway"`
				Endpoint string `json:"endpoint"`
			}
			if decode(w, r, &q) != nil {
				fail(400, "invalid request")
				return
			}
			if q.Gateway {
				host, port, e := net.SplitHostPort(q.Endpoint)
				portNumber, portErr := strconv.Atoi(port)
				if e != nil || host == "" || portErr != nil || portNumber < 1 || portNumber > 65535 || strings.ContainsAny(q.Endpoint, "\r\n") || !q.Approved {
					fail(400, "approved gateway requires host:port endpoint")
					return
				}
				var n int
				s.db.QueryRow("SELECT count(*) FROM nodes WHERE gateway=1 AND id<>?", id).Scan(&n)
				if n > 0 {
					fail(409, "V1 supports one gateway")
					return
				}
			}
			tx, e := s.db.Begin()
			if e != nil {
				fail(500, "storage failed")
				return
			}
			defer tx.Rollback()
			res, e := tx.Exec("UPDATE nodes SET approved=?,gateway=?,endpoint=? WHERE id=?", q.Approved, q.Gateway, q.Endpoint, id)
			if e != nil {
				fail(500, "storage failed")
				return
			}
			n, _ := res.RowsAffected()
			if n == 0 {
				fail(404, "unknown node")
				return
			}
			tx.Exec("UPDATE meta SET revision=revision+1")
			if tx.Commit() != nil {
				fail(500, "commit failed")
				return
			}
			write(w, 200, map[string]bool{"ok": true})
			return
		}
		fail(404, "unknown admin operation")
		return
	}
	var id string
	if e := s.db.QueryRow("SELECT id FROM nodes WHERE token=?", hash(bearer)).Scan(&id); e != nil {
		fail(401, "node authentication required")
		return
	}
	if r.URL.Path == "/v1/config" && r.Method == "GET" {
		ns, e := s.nodes()
		if e != nil {
			fail(500, "storage failed")
			return
		}
		var me, gw Node
		for _, n := range ns {
			if n.ID == id {
				me = n
			}
			if n.Gateway && n.Approved {
				gw = n
			}
		}
		if !me.Approved {
			fail(403, "node awaiting approval")
			return
		}
		d := Desired{NetworkID: s.cfg.NetworkID, Epoch: 1, Address: me.Address + "/32", Gateway: me.Gateway, CIDR: s.cfg.CIDR, Peers: []Peer{}}
		s.db.QueryRow("SELECT revision FROM meta").Scan(&d.Revision)
		if me.Gateway {
			_, port, e := net.SplitHostPort(me.Endpoint)
			if e != nil {
				fail(409, "invalid gateway endpoint")
				return
			}
			fmt.Sscan(port, &d.ListenPort)
			for _, n := range ns {
				if n.ID != id && n.Approved {
					d.Peers = append(d.Peers, Peer{PublicKey: n.PublicKey, AllowedIPs: n.Address + "/32"})
				}
			}
		} else {
			if gw.ID == "" {
				fail(409, "no gateway configured")
				return
			}
			d.Peers = append(d.Peers, Peer{PublicKey: gw.PublicKey, Endpoint: gw.Endpoint, AllowedIPs: s.cfg.CIDR})
		}
		write(w, 200, d)
		return
	}
	if r.URL.Path == "/v1/heartbeat" && r.Method == "POST" {
		var q struct {
			Report string `json:"report"`
		}
		if decode(w, r, &q) != nil {
			fail(400, "invalid report")
			return
		}
		if _, e := s.db.Exec("UPDATE nodes SET last_seen=?,report=? WHERE id=?", time.Now().UTC().Format(time.RFC3339), q.Report, id); e != nil {
			fail(500, "storage failed")
			return
		}
		write(w, 200, map[string]bool{"ok": true})
		return
	}
	fail(404, "unknown operation")
}
func request(c Config, token, method, path string, in, out any) error {
	var b bytes.Buffer
	if in != nil {
		if e := json.NewEncoder(&b).Encode(in); e != nil {
			return e
		}
	}
	req, e := http.NewRequest(method, strings.TrimRight(c.Controller, "/")+path, &b)
	if e != nil {
		return e
	}
	if req.URL.Scheme != "https" {
		host := req.URL.Hostname()
		ip := net.ParseIP(host)
		if req.URL.Scheme != "http" || ip == nil || !ip.IsLoopback() {
			return errors.New("controller requires HTTPS (HTTP allowed only on loopback)")
		}
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{Timeout: 20 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, e := client.Do(req)
	if e != nil {
		return e
	}
	defer res.Body.Close()
	if res.StatusCode >= 300 {
		b, _ := io.ReadAll(io.LimitReader(res.Body, 2048))
		return fmt.Errorf("HTTP %d: %s", res.StatusCode, b)
	}
	if out != nil {
		return json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(out)
	}
	return nil
}
func render(c Config, d Desired) string {
	var b strings.Builder
	fmt.Fprintf(&b, "[Interface]\nPrivateKey = %s\nAddress = %s\n", c.PrivateKey, d.Address)
	if d.ListenPort > 0 {
		fmt.Fprintf(&b, "ListenPort = %d\n", d.ListenPort)
	}
	for _, p := range d.Peers {
		fmt.Fprintf(&b, "\n[Peer]\nPublicKey = %s\nAllowedIPs = %s\n", p.PublicKey, p.AllowedIPs)
		if p.Endpoint != "" {
			fmt.Fprintf(&b, "Endpoint = %s\nPersistentKeepalive = 25\n", p.Endpoint)
		}
	}
	return b.String()
}
func command(name string, args ...string) error {
	b, e := exec.Command(name, args...).CombinedOutput()
	if e != nil {
		return fmt.Errorf("%s: %w: %s", name, e, b)
	}
	return nil
}
func apply(dir string, c Config, d Desired) error {
	if runtime.GOOS != "linux" {
		return errors.New("WireGuard apply requires Linux")
	}
	if d.Gateway {
		b, e := os.ReadFile("/proc/sys/net/ipv4/ip_forward")
		if e != nil || strings.TrimSpace(string(b)) != "1" {
			return errors.New("gateway requires net.ipv4.ip_forward=1 and firewall forwarding permission")
		}
	}
	path := filepath.Join(dir, c.Interface+".conf")
	old, e := os.ReadFile(path)
	if e != nil && !os.IsNotExist(e) {
		return e
	}
	next := []byte(render(c, d))
	// Preserve a complete last known configuration for recovery. Never tear down on controller failure.
	if len(old) > 0 {
		if e = atomic(path+".previous", old); e != nil {
			return e
		}
	}
	if e = atomic(path, next); e != nil {
		return e
	}
	if exec.Command("wg", "show", c.Interface).Run() != nil {
		if e = command("wg-quick", "up", path); e != nil {
			if len(old) > 0 {
				atomic(path, old)
			}
			return e
		}
		return command("ip", "route", "replace", d.CIDR, "dev", c.Interface)
	}
	stripped, e := exec.Command("wg-quick", "strip", path).Output()
	if e != nil {
		return e
	}
	syncPath := filepath.Join(dir, "sync.conf")
	if e = atomic(syncPath, stripped); e != nil {
		return e
	}
	defer os.Remove(syncPath)
	if e = command("wg", "syncconf", c.Interface, syncPath); e != nil {
		if len(old) > 0 {
			atomic(path, old)
			if previous, err := exec.Command("wg-quick", "strip", path).Output(); err == nil {
				atomic(syncPath, previous)
				if err = command("wg", "syncconf", c.Interface, syncPath); err != nil {
					return fmt.Errorf("apply: %v; rollback: %w", e, err)
				}
			}
		}
		return e
	}
	return command("ip", "route", "replace", d.CIDR, "dev", c.Interface)
}
func syncNode(dir string, c Config, doApply bool) error {
	var d, prev Desired
	if e := request(c, c.NodeToken, "GET", "/v1/config", nil, &d); e != nil {
		return e
	}
	b, e := os.ReadFile(filepath.Join(dir, "desired.json"))
	if e == nil {
		if e = json.Unmarshal(b, &prev); e != nil {
			return e
		}
		if d.NetworkID != prev.NetworkID || d.Epoch != prev.Epoch || d.Revision < prev.Revision {
			return errors.New("configuration authority mismatch or revision rollback")
		}
	}
	if d.NetworkID == "" || d.Epoch != 1 || d.Revision < 1 {
		return errors.New("invalid authority")
	}
	if doApply {
		if e = apply(dir, c, d); e != nil {
			return e
		}
		if e = save(filepath.Join(dir, "applied.json"), d); e != nil {
			return e
		}
	}
	if e = save(filepath.Join(dir, "desired.json"), d); e != nil {
		return e
	}
	return request(c, c.NodeToken, "POST", "/v1/heartbeat", map[string]string{"report": fmt.Sprintf("revision=%d applied=%t", d.Revision, doApply)}, nil)
}
func main() {
	if e := run(); e != nil {
		log.Print(e)
		os.Exit(1)
	}
}
func run() error {
	// Global flags precede command; command-specific flags follow it.
	global := flag.NewFlagSet("grace", flag.ContinueOnError)
	dir := global.String("state-dir", "./grace-data", "private state directory")
	if e := global.Parse(os.Args[1:]); e != nil {
		return e
	}
	args := global.Args()
	if len(args) == 0 {
		return errors.New("usage: grace [--state-dir DIR] init|run|join|token|nodes|status|doctor")
	}
	if e := os.MkdirAll(*dir, 0700); e != nil {
		return e
	}
	abs, e := filepath.Abs(*dir)
	if e != nil {
		return e
	}
	*dir = abs
	cfgPath := filepath.Join(*dir, "config.yaml")
	var c Config
	if args[0] == "init" {
		f := flag.NewFlagSet("init", flag.ContinueOnError)
		role := f.String("role", "great-grace", "great-grace")
		cidr := f.String("cidr", "10.77.0.0/24", "IPv4 overlay subnet")
		listen := f.String("listen", "127.0.0.1:8443", "loopback API listener")
		if e = f.Parse(args[1:]); e != nil {
			return e
		}
		if *role != "great-grace" {
			return errors.New("init supports great-grace; nodes use join")
		}
		if _, e = os.Stat(cfgPath); !os.IsNotExist(e) {
			return errors.New("state already exists")
		}
		p, e := netip.ParsePrefix(*cidr)
		if e != nil || !p.Addr().Is4() || p.Bits() < 16 || p.Bits() > 30 || p != p.Masked() {
			return errors.New("CIDR must be canonical IPv4 /16 through /30")
		}
		ts := netip.MustParsePrefix("100.64.0.0/10")
		if p.Overlaps(ts) {
			return errors.New("overlay must not overlap Tailscale maintenance subnet")
		}
		host, _, e := net.SplitHostPort(*listen)
		if e != nil || !net.ParseIP(host).IsLoopback() {
			return errors.New("API must bind a loopback IP; expose through HTTPS reverse proxy")
		}
		c = Config{Role: *role, Listen: *listen, Controller: "http://" + *listen, CIDR: *cidr, NetworkID: secret(), Interface: "wg-grace", AdminToken: secret()}
		b, _ := yaml.Marshal(c)
		if e = atomic(cfgPath, b); e != nil {
			return e
		}
		fmt.Println("Initialized", cfgPath)
		return nil
	}
	if args[0] == "join" {
		f := flag.NewFlagSet("join", flag.ContinueOnError)
		token := f.String("token", "", "one-time enrollment token")
		name := f.String("name", "", "node name")
		if len(args) < 2 {
			return errors.New("join requires controller URL")
		}
		if e = f.Parse(args[2:]); e != nil {
			return e
		}
		if _, e = os.Stat(cfgPath); !os.IsNotExist(e) {
			return errors.New("state already exists")
		}
		key, e := ecdh.X25519().GenerateKey(rand.Reader)
		if e != nil {
			return e
		}
		if *name == "" {
			*name, _ = os.Hostname()
		}
		c = Config{Role: "grace", Name: *name, Controller: args[1], Interface: "wg-grace", PrivateKey: base64.StdEncoding.EncodeToString(key.Bytes()), PublicKey: base64.StdEncoding.EncodeToString(key.PublicKey().Bytes())}
		var result struct {
			ID    string `json:"node_id"`
			Token string `json:"node_token"`
		}
		if e = request(c, "", "POST", "/v1/join", map[string]string{"token": *token, "name": c.Name, "public_key": c.PublicKey}, &result); e != nil {
			return e
		}
		c.NodeID = result.ID
		c.NodeToken = result.Token
		b, _ := yaml.Marshal(c)
		if e = atomic(cfgPath, b); e != nil {
			return e
		}
		fmt.Println("Joined; awaiting approval:", c.NodeID)
		return nil
	}
	b, e := os.ReadFile(cfgPath)
	if e != nil {
		return e
	}
	if e = yaml.Unmarshal(b, &c); e != nil {
		return e
	}
	switch args[0] {
	case "run":
		lock, e := os.OpenFile(filepath.Join(*dir, "run.lock"), os.O_CREATE|os.O_RDWR, 0600)
		if e != nil {
			return e
		}
		defer lock.Close()
		if e = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); e != nil {
			return errors.New("another grace process is using this state directory")
		}
		defer syscall.Flock(int(lock.Fd()), syscall.LOCK_UN)
		f := flag.NewFlagSet("run", flag.ContinueOnError)
		doApply := f.Bool("apply", false, "apply WireGuard configuration (Linux/root)")
		once := f.Bool("once", false, "sync node once")
		if e = f.Parse(args[1:]); e != nil {
			return e
		}
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		if c.Role == "great-grace" {
			s, e := openController(*dir, c)
			if e != nil {
				return e
			}
			defer s.db.Close()
			server := &http.Server{Addr: c.Listen, Handler: s, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second}
			go func() {
				<-ctx.Done()
				shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				server.Shutdown(shutdown)
			}()
			log.Println("Great Grace listening", c.Listen)
			e = server.ListenAndServe()
			if e == http.ErrServerClosed {
				return nil
			}
			return e
		}
		for {
			e = syncNode(*dir, c, *doApply)
			if *once {
				return e
			}
			if e != nil {
				log.Println("sync failed; retaining existing WireGuard configuration:", e)
			}
			select {
			case <-ctx.Done():
				return nil
			case <-time.After(10 * time.Second):
			}
		}
	case "token":
		var out any
		if e = request(c, c.AdminToken, "POST", "/v1/admin/tokens", nil, &out); e != nil {
			return e
		}
		return json.NewEncoder(os.Stdout).Encode(out)
	case "nodes":
		if len(args) == 1 || args[1] == "list" {
			var out any
			if e = request(c, c.AdminToken, "GET", "/v1/admin/nodes", nil, &out); e != nil {
				return e
			}
			return json.NewEncoder(os.Stdout).Encode(out)
		}
		if len(args) < 3 {
			return errors.New("nodes approve|revoke|gateway ID [--endpoint HOST:PORT]")
		}
		q := map[string]any{"approved": args[1] != "revoke", "gateway": args[1] == "gateway", "endpoint": ""}
		if args[1] == "gateway" {
			if len(args) != 5 || args[3] != "--endpoint" {
				return errors.New("gateway requires --endpoint HOST:PORT")
			}
			q["endpoint"] = args[4]
		} else if args[1] != "approve" && args[1] != "revoke" {
			return errors.New("unknown nodes command")
		}
		return request(c, c.AdminToken, "PUT", "/v1/admin/nodes/"+args[2], q, nil)
	case "status":
		if c.Role == "great-grace" {
			var out any
			if e = request(c, c.AdminToken, "GET", "/v1/admin/nodes", nil, &out); e != nil {
				return e
			}
			return json.NewEncoder(os.Stdout).Encode(out)
		}
		b, e = os.ReadFile(filepath.Join(*dir, "desired.json"))
		if e != nil {
			return e
		}
		fmt.Println(string(b))
		return nil
	case "doctor":
		fmt.Println("OS:", runtime.GOOS)
		for _, tool := range []string{"wg", "wg-quick", "ip"} {
			path, e := exec.LookPath(tool)
			fmt.Printf("%s: %s %v\n", tool, path, e)
		}
		return nil
	}
	return errors.New("unknown command")
}
