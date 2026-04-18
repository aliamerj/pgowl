package parser

import "strings"

type Kind string

const (
	KindUnknown       Kind = "unknown"
	KindDuration      Kind = "duration"
	KindError         Kind = "error"
	KindWarning       Kind = "warning"
	KindFatal         Kind = "fatal"
	KindPanic         Kind = "panic"
	KindLog           Kind = "log"
	KindDetail        Kind = "detail"
	KindHint          Kind = "hint"
	KindNotice        Kind = "notice"
	KindInfo          Kind = "info"
	KindDebug         Kind = "debug"
	KindConnection    Kind = "connection"
	KindDisconnection Kind = "disconnection"
	KindCheckpoint    Kind = "checkpoint"
)

func ClassifyLine(text string) Kind {
	switch {
	case strings.Contains(text, "duration:"):
		return KindDuration

	case strings.Contains(text, " connection authorized:") ||
		strings.Contains(text, " connection received:"):
		return KindConnection

	case strings.Contains(text, " disconnection:"):
		return KindDisconnection

	case strings.Contains(text, " checkpoint starting:") ||
		strings.Contains(text, " checkpoint complete:"):
		return KindCheckpoint

	case strings.Contains(text, " PANIC:"):
		return KindPanic
	case strings.Contains(text, " FATAL:"):
		return KindFatal
	case strings.Contains(text, " ERROR:"):
		return KindError
	case strings.Contains(text, " WARNING:"):
		return KindWarning
	case strings.Contains(text, " DETAIL:"):
		return KindDetail
	case strings.Contains(text, " HINT:"):
		return KindHint
	case strings.Contains(text, " NOTICE:"):
		return KindNotice
	case strings.Contains(text, " INFO:"):
		return KindInfo
	case strings.Contains(text, " DEBUG:"):
		return KindDebug
	case strings.Contains(text, " LOG:"):
		return KindLog

	default:
		return KindUnknown
	}
}

