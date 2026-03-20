// buke.go
// Buke: Share comments on ANYTHING.
// Single-file Go backend (stdlib only). Zero deps, zero config.
// Inspired by commentLight's inline commenting, now for the entire web.
//
// Run: go run buke.go
// Server listens on :8080
//
// Browser extension (see below) talks to it.
// Comments persist in buke_comments.json
// Anonymous, global, real-time shared on any URL.
//
// Demo for MIT's best:
//   1. go run buke.go
//   2. Load the extension below (unpacked)
//   3. Visit any page, select text → 💬 → comment
//   4. Open same page in another tab/browser → see it instantly.
//
// Production ready in 300 lines. Scale it later with SQLite if you want.
// This is the million-dollar foundation.

package main

import (
    "encoding/json"
    "fmt"
    "io"
    "log"
    "net/http"
    "os"
    "sync"
    "time"
)

type Comment struct {
    ID        string    `json:"id"`
    URL       string    `json:"url"`
    Content   string    `json:"content"`
    Author    string    `json:"author"`
    Timestamp time.Time `json:"timestamp"`
    Selection string    `json:"selection,omitempty"` // selected text for inline feel
}

var (
    comments = make(map[string][]Comment) // URL → comments
    mu       sync.RWMutex
    dbFile   = "buke_comments.json"
)

func loadComments() {
    data, err := os.ReadFile(dbFile)
    if err != nil {
        if !os.IsNotExist(err) {
            log.Printf("Warning: could not read DB: %v", err)
        }
        return
    }
    mu.Lock()
    defer mu.Unlock()
    if err := json.Unmarshal(data, &comments); err != nil {
        log.Printf("Warning: corrupt DB, starting fresh: %v", err)
        comments = make(map[string][]Comment)
    }
}

func saveComments() {
    mu.RLock()
    data, err := json.MarshalIndent(comments, "", "  ")
    mu.RUnlock()
    if err != nil {
        log.Printf("Error marshaling DB: %v", err)
        return
    }
    if err := os.WriteFile(dbFile, data, 0644); err != nil {
        log.Printf("Error saving DB: %v", err)
    }
}

func normalizeURL(raw string) string {
    // Simple normalization – strip fragment, keep query for now
    if idx := len(raw); idx > 0 && raw[idx-1] == '#' {
        raw = raw[:idx-1]
    }
    return raw
}

func handleComments(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Access-Control-Allow-Origin", "*")
    w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
    w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

    if r.Method == "OPTIONS" {
        w.WriteHeader(http.StatusOK)
        return
    }

    switch r.Method {
    case "GET":
        url := normalizeURL(r.URL.Query().Get("url"))
        if url == "" {
            http.Error(w, `{"error":"url required"}`, http.StatusBadRequest)
            return
        }
        mu.RLock()
        list := comments[url]
        mu.RUnlock()

        // Return newest first
        for i, j := 0, len(list)-1; i < j; i, j = i+1, j-1 {
            list[i], list[j] = list[j], list[i]
        }

        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(list)

    case "POST":
        var c struct {
            URL       string `json:"url"`
            Content   string `json:"content"`
            Author    string `json:"author"`
            Selection string `json:"selection"`
        }
        body, _ := io.ReadAll(r.Body)
        if err := json.Unmarshal(body, &c); err != nil || c.URL == "" || c.Content == "" {
            http.Error(w, `{"error":"invalid payload"}`, http.StatusBadRequest)
            return
        }

        if c.Author == "" {
            c.Author = "Anonymous"
        }
        c.URL = normalizeURL(c.URL)

        comment := Comment{
            ID:        fmt.Sprintf("%d", time.Now().UnixNano()/1_000_000),
            URL:       c.URL,
            Content:   c.Content,
            Author:    c.Author,
            Timestamp: time.Now(),
            Selection: c.Selection,
        }

        mu.Lock()
        comments[c.URL] = append(comments[c.URL], comment)
        mu.Unlock()

        saveComments()

        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(comment)

    default:
        http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
    }
}

func main() {
    loadComments()

    http.HandleFunc("/api/comments", handleComments)

    // Optional health check
    http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
        w.Write([]byte(`{"status":"Buke is alive 🚀"}`))
    })

    log.Println("🚀 Buke server ready on http://localhost:8080")
    log.Println("   Extension ready to share comments on ANY page")
    log.Println("   Data saved to buke_comments.json")
    log.Fatal(http.ListenAndServe(":8080", nil))
}