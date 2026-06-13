package models

type MessageKind string

type Message struct {
	kind    MessageKind
	text    string
	details string
}

const (
	KindSuccess MessageKind = "success"
	KindWarning MessageKind = "warning"
	KindInfo    MessageKind = "info"
	KindError   MessageKind = "error"
)