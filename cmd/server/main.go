package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

const (
	cliBinPath      = "/usr/local/bin/autoshopify"
	checkoutTimeout = 10 * time.Minute
	maxBodyBytes    = 1 << 20
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		io.WriteString(w, "ok")
	})
	mux.HandleFunc("/", handleRoot)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-stop
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		srv.Shutdown(ctx)
	}()

	log.Printf("autoshopify server listening on :%s", port)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("server error: %v", err)
	}
}

// Accepts:
//   /?CC|MM|YY|CVV&proxy=host:port:user:pass
//   /?card=CC|MM|YY|CVV&proxy=host:port:user:pass
//   /?cc=CC|MM|YY|CVV&proxy=host:port:user:pass
func parseQuery(raw string) (card, proxy string, err error) {
	if raw == "" {
		return "", "", errors.New("empty query")
	}
	parts := strings.Split(raw, "&")
	for i, p := range parts {
		switch {
		case strings.HasPrefix(p, "proxy="):
			proxy = strings.TrimPrefix(p, "proxy=")
			if d, e := url.QueryUnescape(proxy); e == nil {
				proxy = d
			}
		case strings.HasPrefix(p, "card="):
			card = strings.TrimPrefix(p, "card=")
			if d, e := url.QueryUnescape(card); e == nil {
				card = d
			}
		case strings.HasPrefix(p, "cc="):
			card = strings.TrimPrefix(p, "cc=")
			if d, e := url.QueryUnescape(card); e == nil {
				card = d
			}
		default:
			if i == 0 && card == "" {
				card = p
				if d, e := url.QueryUnescape(card); e == nil {
					card = d
				}
			}
		}
	}
	if card == "" {
		return "", "", errors.New("card required")
	}
	return card, proxy, nil
}

func handleRoot(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		http.Error(w, "GET or POST only", http.StatusMethodNotAllowed)
		return
	}

	card, proxy, err := parseQuery(r.URL.RawQuery)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}

	// POST body can override.
	if r.Method == http.MethodPost && r.Body != nil {
		var body struct {
			Card  string `json:"card"`
			Proxy string `json:"proxy"`
		}
		if b, _ := io.ReadAll(io.LimitReader(r.Body, maxBodyBytes)); len(b) > 0 {
			if json.Unmarshal(b, &body) == nil {
				if body.Card != "" {
					card = body.Card
				}
				if body.Proxy != "" {
					proxy = body.Proxy
				}
			}
		}
	}

	// Split card: CC|MM|YY|CVV
	cc, mm, yy, cvv := splitCard(card)
	if cc == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "card must be CC|MM|YY|CVV"})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), checkoutTimeout)
	defer cancel()

	log.Printf("run: card=%s proxy=%s", maskCard(cc), proxy)

	cmd := exec.CommandContext(ctx, cliBinPath)
	cmd.Stdin = bytes.NewBufferString(card + "\n")

	env := os.Environ()
	// Card parts as env — so the CLI can pick whichever names it uses.
	env = append(env,
		"CARD="+card,
		"CARD_NUMBER="+cc,
		"CC="+cc,
		"MM="+mm,
		"YY="+yy,
		"CVV="+cvv,
		"EXP_MONTH="+mm,
		"EXP_YEAR="+yy,
	)
	if proxy != "" {
		env = append(env, "PROXY="+proxy)
		if pu := toProxyURL(proxy); pu != "" {
			env = append(env,
				"HTTP_PROXY="+pu,
				"HTTPS_PROXY="+pu,
				"ALL_PROXY="+pu,
			)
		}
	}
	cmd.Env = env

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	runErr := cmd.Run()

	resp := map[string]any{
		"stdout": stdout.String(),
		"stderr": stderr.String(),
	}
	if runErr != nil {
		resp["ok"] = false
		resp["error"] = runErr.Error()
		log.Printf("run failed: %v", runErr)
		writeJSON(w, http.StatusInternalServerError, resp)
		return
	}

	resp["ok"] = true
	log.Printf("run ok: stdout_len=%d", stdout.Len())
	writeJSON(w, http.StatusOK, resp)
}

func splitCard(card string) (cc, mm, yy, cvv string) {
	parts := strings.Split(card, "|")
	if len(parts) != 4 {
		return
	}
	return parts[0], parts[1], parts[2], parts[3]
}

// host:port:user:pass → http://user:pass@host:port
func toProxyURL(proxy string) string {
	parts := strings.Split(proxy, ":")
	if len(parts) != 4 {
		return ""
	}
	host, port, user, pass := parts[0], parts[1], parts[2], parts[3]
	return "http://" + url.QueryEscape(user) + ":" + url.QueryEscape(pass) + "@" + host + ":" + port
}

func maskCard(cc string) string {
	if len(cc) <= 4 {
		return cc
	}
	return "****" + cc[len(cc)-4:]
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
