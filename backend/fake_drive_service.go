package main

import (
	"fmt"
	"sync"
	"time"

	"golang.org/x/oauth2"
)

type FakeDriveService struct {
	token  *oauth2.Token
	notes  map[string]NoteResponse
	mutex  sync.RWMutex
	nextID int
}

func NewFakeDriveService() *FakeDriveService {
	return &FakeDriveService{
		notes:  make(map[string]NoteResponse),
		nextID: 1,
	}
}

func (f *FakeDriveService) IsAuthenticated() bool {
	f.mutex.RLock()
	defer f.mutex.RUnlock()
	return f.token != nil
}

func (f *FakeDriveService) SetToken(token *oauth2.Token) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	f.token = token
}

func (f *FakeDriveService) GetToken() *oauth2.Token {
	f.mutex.RLock()
	defer f.mutex.RUnlock()
	return f.token
}

func (f *FakeDriveService) ListNotes() ([]NoteResponse, error) {
	f.mutex.RLock()
	defer f.mutex.RUnlock()

	if f.token == nil {
		return nil, fmt.Errorf("not authenticated")
	}

	notes := make([]NoteResponse, 0, len(f.notes))
	for _, note := range f.notes {
		notes = append(notes, note)
	}

	return notes, nil
}

func (f *FakeDriveService) CreateNote(url, content, name string) (*NoteResponse, error) {
	f.mutex.Lock()
	defer f.mutex.Unlock()

	if f.token == nil {
		return nil, fmt.Errorf("not authenticated")
	}

	if name == "" {
		name = fmt.Sprintf("nota_%d", f.nextID)
	}

	for _, note := range f.notes {
		if note.URL == url {
			updatedNote := NoteResponse{
				ID:        note.ID,
				URL:       url,
				Content:   content,
				Name:      name,
				UpdatedAt: time.Now().Unix(),
			}
			f.notes[note.ID] = updatedNote
			return &updatedNote, nil
		}
	}

	id := fmt.Sprintf("fake_%d", f.nextID)
	f.nextID++

	note := NoteResponse{
		ID:        id,
		URL:       url,
		Content:   content,
		Name:      name,
		UpdatedAt: time.Now().Unix(),
	}

	f.notes[id] = note
	return &note, nil
}

func (f *FakeDriveService) UpdateNote(id, url, content, name string) (*NoteResponse, error) {
	f.mutex.Lock()
	defer f.mutex.Unlock()

	if f.token == nil {
		return nil, fmt.Errorf("not authenticated")
	}

	_, exists := f.notes[id]
	if !exists {
		return nil, fmt.Errorf("note not found")
	}

	if name == "" {
		name = f.notes[id].Name
	}

	updatedNote := NoteResponse{
		ID:        id,
		URL:       url,
		Content:   content,
		Name:      name,
		UpdatedAt: time.Now().Unix(),
	}

	f.notes[id] = updatedNote
	return &updatedNote, nil
}

func (f *FakeDriveService) DeleteNote(id string) error {
	f.mutex.Lock()
	defer f.mutex.Unlock()

	if f.token == nil {
		return fmt.Errorf("not authenticated")
	}

	_, exists := f.notes[id]
	if !exists {
		return fmt.Errorf("note not found")
	}

	delete(f.notes, id)
	return nil
}

func (f *FakeDriveService) GetNoteCount() int {
	f.mutex.RLock()
	defer f.mutex.RUnlock()
	return len(f.notes)
}

func (f *FakeDriveService) ClearNotes() {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	f.notes = make(map[string]NoteResponse)
	f.nextID = 1
}
