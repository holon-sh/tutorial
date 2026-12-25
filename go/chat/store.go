package main

import "sync"

type ChatStore struct {
	mu       sync.Mutex
	messages []Message
}

func (s *ChatStore) List() []Message {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Message{}, s.messages...)
}

// #region send-message

func (s *ChatStore) Send(author Author, text string) []Message {
	panic("Implement Send in the Build an app tutorial.")
}

// #endregion send-message
