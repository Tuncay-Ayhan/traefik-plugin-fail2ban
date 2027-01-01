package notifications

import "time"

type EventType string

const (
	EventTypeBan    EventType = "ban"
	EventTypeUnban  EventType = "unban"
	EventTypeNotice EventType = "notice"
)

type Event struct {
	Type      EventType
	IP        string
	Message   string
	Timestamp time.Time
	Duration  time.Duration

	// Details holds the requests behind a ban. It is nil for the other events.
	Details *BanDetails
}

// BanDetails holds what led to a ban.
type BanDetails struct {
	Count          int
	MaxRetry       int
	Findtime       time.Duration
	Counted        []Request
	Others         []Request
	CountedOmitted int
	OthersOmitted  int
}

// Request is a failed request of a banned IP.
type Request struct {
	Time   time.Time
	Host   string
	Method string
	Path   string
	Status int
}

func BanEvent(ip, message string, duration time.Duration) Event {
	return Event{
		Type:      EventTypeBan,
		IP:        ip,
		Message:   message,
		Timestamp: time.Now(),
		Duration:  duration,
	}
}

func UnbanEvent(ip, message string) Event {
	return Event{
		Type:      EventTypeUnban,
		IP:        ip,
		Message:   message,
		Timestamp: time.Now(),
	}
}
