package main

import "uuid"

type Author struct {
	Name    string `json:"name,omitempty"`
	Issuer  string `json:"issuer,omitempty"`
	Subject string `json:"subject,omitempty"`
}

type Viewer struct {
	Name    string `json:"name,omitempty"`
	Issuer  string `json:"issuer"`
	Subject string `json:"subject"`
}

type Message struct {
	ID     string `json:"id"`
	Author Author `json:"author"`
	Text   string `json:"text"`
}

func newMessage(author Author, text string) Message {
	return Message{ID: uuid.New().String(), Author: author, Text: text}
}

type Snapshot struct {
	Messages []Message `json:"messages"`
	Viewer   Viewer    `json:"viewer,omitzero"`
}

const messagesURI = "chat://messages"
