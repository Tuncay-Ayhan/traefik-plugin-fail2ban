package fail2ban

import (
	"strings"
	"time"
	"unicode"

	utime "github.com/tomMoulard/fail2ban/pkg/utils/time"
)

const (
	// maxCounted is the number of counted requests kept for each IP.
	maxCounted = 50
	// maxOthers is the number of requests kept for each IP that failed with a
	// status code that does not count toward a ban.
	maxOthers = 20
	// maxHistories bounds the memory: the requests of more IPs are not kept.
	// The bans do not depend on the history.
	maxHistories = 10000
	// sweepInterval is the shortest time between two removals of old histories.
	sweepInterval = time.Minute

	maxHostLength   = 100
	maxPathLength   = 200
	maxMethodLength = 16
)

// Request is what the jail keeps of a failed request. It has no query string:
// that can hold a token or a password.
type Request struct {
	Time   time.Time
	Host   string
	Method string
	Path   string
	Status int
}

// NewRequest returns a Request with values that are safe to keep: the client
// chooses them, so they are cut and their control characters are replaced.
func NewRequest(at time.Time, host, method, path string, status int) Request {
	return Request{
		Time:   at,
		Host:   strings.ToLower(clean(host, maxHostLength)),
		Method: clean(method, maxMethodLength),
		Path:   clean(path, maxPathLength),
		Status: status,
	}
}

func clean(s string, limit int) string {
	out := make([]rune, 0, limit)

	for _, r := range s {
		if len(out) == limit {
			return string(out) + "..."
		}

		if !unicode.IsPrint(r) || r == unicode.ReplacementChar {
			r = '?'
		}

		out = append(out, r)
	}

	return string(out)
}

// Ban describes a ban and the requests that led to it.
type Ban struct {
	At       time.Time
	RemoteIP string
	Reason   string
	Bantime  time.Duration
	Findtime time.Duration
	MaxRetry int
	// Count is the counter of the jail. It can be higher than the number of
	// Counted requests: the first visit after a ban counts, whatever its
	// status code.
	Count int
	// Counted holds the requests that counted toward the ban, in order.
	Counted []Request
	// Others holds the failed requests in the findtime before the ban that did
	// not count.
	Others []Request
	// CountedOmitted and OthersOmitted are the numbers of older requests that
	// are not in the lists.
	CountedOmitted int
	OthersOmitted  int
}

// BanReporter receives each ban that a Fail2Ban decides, with its requests.
// Fail2Ban calls it with MuIP held, so it must return fast and must not take
// MuIP.
type BanReporter func(ban Ban)

// history holds the requests of one IP since its counter started.
type history struct {
	expires        time.Time
	counted        []Request
	others         []Request
	countedOmitted int
	othersOmitted  int
}

// historyOf returns the history of remoteIP, or nil when the jail already
// keeps too many. Call it with MuIP held.
func (j *Jail) historyOf(remoteIP string, findtime time.Duration) *history {
	now := utime.Now()

	if j.histories == nil {
		j.histories = make(map[string]*history)
	}

	if now.Sub(j.sweptAt) >= sweepInterval {
		for ip, h := range j.histories {
			if now.After(h.expires) {
				delete(j.histories, ip)
			}
		}

		j.sweptAt = now
	}

	h, found := j.histories[remoteIP]
	if !found {
		if len(j.histories) >= maxHistories {
			return nil
		}

		h = &history{}
		j.histories[remoteIP] = h
	}

	expires := now.Add(findtime)
	if expires.After(h.expires) {
		h.expires = expires
	}

	return h
}

// restartCounted forgets the counted requests of remoteIP, because its counter
// starts again. Call it with MuIP held.
func (j *Jail) restartCounted(remoteIP string) {
	if h, found := j.histories[remoteIP]; found {
		h.counted = nil
		h.countedOmitted = 0
	}
}

// addCounted keeps a request that counts toward a ban. Call it with MuIP held.
func (j *Jail) addCounted(remoteIP string, req *Request, findtime time.Duration) {
	if req == nil {
		return
	}

	h := j.historyOf(remoteIP, findtime)
	if h == nil {
		return
	}

	h.counted = append(h.counted, *req)
	if len(h.counted) > maxCounted {
		h.counted = h.counted[1:]
		h.countedOmitted++
	}
}

// takeHistory removes the history of remoteIP and returns it. Call it with
// MuIP held.
func (j *Jail) takeHistory(remoteIP string) history {
	h, found := j.histories[remoteIP]
	if !found {
		return history{}
	}

	delete(j.histories, remoteIP)

	return *h
}

// SetBanReporter sets the function that receives the bans of this Fail2Ban
// with their requests. Call it before the first request.
func (u *Fail2Ban) SetBanReporter(r BanReporter) {
	u.banReporter = r
}

// NoteUncounted keeps a failed request that does not count toward a ban, so
// that a later ban can show it. It never changes the counter of an IP.
func (u *Fail2Ban) NoteUncounted(remoteIP string, req Request) {
	if u.allowList != nil && u.allowList.Contains(remoteIP) {
		return
	}

	u.MuIP.Lock()
	defer u.MuIP.Unlock()

	ip := u.IPs[remoteIP]
	if ip.Denied && utime.Now().Before(ip.Viewed.Add(u.rules.Bantime)) {
		return
	}

	h := u.historyOf(remoteIP, u.rules.Findtime)
	if h == nil {
		return
	}

	h.others = append(h.others, req)
	if len(h.others) > maxOthers {
		h.others = h.others[1:]
		h.othersOmitted++
	}
}

// report sends the ban of remoteIP to the ban reporter. Call it with MuIP held.
func (u *Fail2Ban) report(remoteIP, reason string, at time.Time, count int) {
	h := u.takeHistory(remoteIP)

	if u.banReporter == nil {
		return
	}

	since := at.Add(-u.rules.Findtime)

	var others []Request

	for _, req := range h.others {
		if !req.Time.Before(since) {
			others = append(others, req)
		}
	}

	// The omitted requests are older than the others. Once one of the others
	// is too old, they all are.
	if len(others) < len(h.others) {
		h.othersOmitted = 0
	}

	u.banReporter(Ban{
		At:             at,
		RemoteIP:       remoteIP,
		Reason:         reason,
		Bantime:        u.rules.Bantime,
		Findtime:       u.rules.Findtime,
		MaxRetry:       u.rules.MaxRetry,
		Count:          count,
		Counted:        h.counted,
		Others:         others,
		CountedOmitted: h.countedOmitted,
		OthersOmitted:  h.othersOmitted,
	})
}
