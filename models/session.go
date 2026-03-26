package models

import (
	"sync"
	"time"
)

type Session struct {
	Menu        string
	Nomor       string
	ChosenPaket *Paket
	SuksesInfo  string
	Message     string
	LastAccess  time.Time
}

var (
	sessions = map[string]*Session{}
	mu       sync.Mutex
)

func GetSession(id string) *Session {
	mu.Lock()
	defer mu.Unlock()
	s, ok := sessions[id]
	if !ok {
		s = &Session{Menu: "input_nomor"}
		sessions[id] = s
	}
	s.LastAccess = time.Now()
	return s
}

func ResetSession(id string) {
	mu.Lock()
	defer mu.Unlock()
	sessions[id] = &Session{Menu: "input_nomor"}
}
