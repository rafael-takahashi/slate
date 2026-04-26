// Package pow implements a hashcash-style proof-of-work challenge.
//
// Server publishes a random hex challenge, rotated every 10 minutes; the two
// most recent challenges remain valid (covering rotation boundaries). Clients
// find a nonce such that sha256(challenge || path || nonce) has `difficulty`
// leading zero bits. Verified tokens are cached in an LRU to prevent replay.
package pow

import (
	"container/list"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"sync"
	"time"
)

const (
	challengeBytes = 16
	rotateEvery    = 10 * time.Minute
	keepActive     = 2
	replayCacheCap = 100_000
)

var (
	ErrInvalidToken    = errors.New("invalid pow token")
	ErrUnknownChall    = errors.New("unknown or expired challenge")
	ErrInsufficient    = errors.New("insufficient pow difficulty")
	ErrReplay          = errors.New("pow token already used")
)

type Service struct {
	difficulty int

	mu         sync.Mutex
	active     []string // newest first; len <= keepActive
	lastRotate time.Time

	replay *lru
}

func New(difficulty int) *Service {
	s := &Service{
		difficulty: difficulty,
		replay:     newLRU(replayCacheCap),
	}
	s.rotate()
	return s
}

func (s *Service) Difficulty() int { return s.difficulty }

// Challenge returns the current (newest) challenge, rotating if due.
func (s *Service) Challenge() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if time.Since(s.lastRotate) >= rotateEvery {
		s.rotate()
	}
	return s.active[0]
}

// Verify checks token (`challenge:nonce`) against difficulty for the given
// path, ensures the challenge is active, and rejects replays.
func (s *Service) Verify(token, path string) error {
	parts := strings.SplitN(token, ":", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return ErrInvalidToken
	}
	challenge, nonce := parts[0], parts[1]

	s.mu.Lock()
	if time.Since(s.lastRotate) >= rotateEvery {
		s.rotate()
	}
	known := false
	for _, c := range s.active {
		if c == challenge {
			known = true
			break
		}
	}
	s.mu.Unlock()
	if !known {
		return ErrUnknownChall
	}

	sum := sha256.Sum256([]byte(challenge + path + nonce))
	if leadingZeroBits(sum[:]) < s.difficulty {
		return ErrInsufficient
	}

	key := challenge + "|" + path + "|" + nonce
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.replay.contains(key) {
		return ErrReplay
	}
	s.replay.add(key)
	return nil
}

func (s *Service) rotate() {
	c := randomHex(challengeBytes)
	s.active = append([]string{c}, s.active...)
	if len(s.active) > keepActive {
		s.active = s.active[:keepActive]
	}
	s.lastRotate = time.Now()
}

func randomHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err) // crypto/rand failure is unrecoverable
	}
	return hex.EncodeToString(b)
}

func leadingZeroBits(b []byte) int {
	n := 0
	for _, byteVal := range b {
		if byteVal == 0 {
			n += 8
			continue
		}
		for i := 7; i >= 0; i-- {
			if byteVal&(1<<i) == 0 {
				n++
			} else {
				return n
			}
		}
		return n
	}
	return n
}

// --- minimal LRU (string set) ---

type lru struct {
	cap   int
	ll    *list.List
	index map[string]*list.Element
}

func newLRU(cap int) *lru {
	return &lru{cap: cap, ll: list.New(), index: make(map[string]*list.Element, cap)}
}

func (l *lru) contains(k string) bool {
	if e, ok := l.index[k]; ok {
		l.ll.MoveToFront(e)
		return true
	}
	return false
}

func (l *lru) add(k string) {
	if e, ok := l.index[k]; ok {
		l.ll.MoveToFront(e)
		return
	}
	e := l.ll.PushFront(k)
	l.index[k] = e
	if l.ll.Len() > l.cap {
		old := l.ll.Back()
		if old != nil {
			l.ll.Remove(old)
			delete(l.index, old.Value.(string))
		}
	}
}
