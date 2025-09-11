package main

import (
	"golang.org/x/oauth2"
)

type DriveService interface {
	IsAuthenticated() bool
	SetToken(token *oauth2.Token)
	GetToken() *oauth2.Token

	ListNotes() ([]NoteResponse, error)
	CreateNote(url, content, name string) (*NoteResponse, error)
	UpdateNote(id, url, content, name string) (*NoteResponse, error)
	DeleteNote(id string) error
}

type Config struct {
	GoogleClientID     string
	GoogleClientSecret string
	RedirectURL        string
	Port               string
	Environment        string
}


type AuthRequest struct {
	Code string `json:"code"`
}

type NoteRequest struct {
	URL     string `json:"url"`
	Content string `json:"content"`
	Name    string `json:"name,omitempty"`
}

type NoteResponse struct {
	ID        string `json:"id"`
	URL       string `json:"url"`
	Content   string `json:"content"`
	Name      string `json:"name"`
	UpdatedAt int64  `json:"updatedAt"`
}

type DriveNote struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Content string `json:"content"`
	URL     string `json:"url"`
}

type AppContext struct {
	Config      *Config
	DriveService DriveService
	StateStore  map[string]bool
}

type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details string `json:"details,omitempty"`
}

type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   *APIError   `json:"error,omitempty"`
}
