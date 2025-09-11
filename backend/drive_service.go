package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"strings"
	"sync"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/drive/v3"
	"google.golang.org/api/option"
)

type GoogleDriveService struct {
	config      *Config
	oauthConfig *oauth2.Config
	service     *drive.Service
	token       *oauth2.Token
	mutex       sync.RWMutex
}

func NewGoogleDriveService(config *Config) *GoogleDriveService {
	oauthConfig := &oauth2.Config{
		ClientID:     config.GoogleClientID,
		ClientSecret: config.GoogleClientSecret,
		RedirectURL:  config.RedirectURL,
		Scopes: []string{
			"https://www.googleapis.com/auth/drive.file",
		},
		Endpoint: google.Endpoint,
	}

	return &GoogleDriveService{
		config:      config,
		oauthConfig: oauthConfig,
	}
}

func (s *GoogleDriveService) IsAuthenticated() bool {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	return s.token != nil
}

func (s *GoogleDriveService) SetToken(token *oauth2.Token) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.token = token
	s.service = nil
}

func (s *GoogleDriveService) GetToken() *oauth2.Token {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	return s.token
}

func (s *GoogleDriveService) getService() (*drive.Service, error) {
	s.mutex.RLock()
	if s.service != nil {
		service := s.service
		s.mutex.RUnlock()
		return service, nil
	}
	s.mutex.RUnlock()

	s.mutex.Lock()
	defer s.mutex.Unlock()

	if s.token == nil {
		return nil, fmt.Errorf("user not authenticated")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	client := s.oauthConfig.Client(ctx, s.token)

	service, err := drive.NewService(ctx, option.WithHTTPClient(client))
	if err != nil {
		return nil, fmt.Errorf("failed to create Drive service: %v", err)
	}

	s.service = service
	return service, nil
}

func (s *GoogleDriveService) createNotaFolder() (string, error) {
	service, err := s.getService()
	if err != nil {
		return "", err
	}

	query := "name='Nota' and mimeType='application/vnd.google-apps.folder' and trashed=false"
	files, err := service.Files.List().Q(query).Do()
	if err != nil {
		return "", fmt.Errorf("failed to search for Nota folder: %v", err)
	}

	if len(files.Files) > 0 {
		return files.Files[0].Id, nil
	}

	folder := &drive.File{
		Name:     "Nota",
		MimeType: "application/vnd.google-apps.folder",
	}

	createdFolder, err := service.Files.Create(folder).Do()
	if err != nil {
		return "", fmt.Errorf("failed to create Nota folder: %v", err)
	}

	return createdFolder.Id, nil
}

func generateNoteName(url string) string {
	parts := strings.Split(url, "/")
	if len(parts) >= 3 {
		domain := strings.ReplaceAll(parts[2], "www.", "")
		domain = strings.ReplaceAll(domain, ".", "_")
		return fmt.Sprintf("nota_%s.md", domain)
	}
	return "nota_unknown.md"
}

func (s *GoogleDriveService) ListNotes() ([]NoteResponse, error) {
	service, err := s.getService()
	if err != nil {
		return nil, err
	}

	folderID, err := s.createNotaFolder()
	if err != nil {
		return nil, err
	}

	query := fmt.Sprintf("'%s' in parents and (mimeType='text/markdown' or mimeType='text/plain') and trashed=false", folderID)
	files, err := service.Files.List().Q(query).Do()
	if err != nil {
		return nil, fmt.Errorf("failed to list files: %v", err)
	}

	notes := make([]NoteResponse, 0)
	for _, file := range files.Files {
		resp, err := service.Files.Get(file.Id).Download()
		if err != nil {
			log.Printf("Failed to download file %s: %v", file.Name, err)
			continue
		}

		content, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			log.Printf("Failed to read file content %s: %v", file.Name, err)
			continue
		}

		contentStr := string(content)
		lines := strings.Split(contentStr, "\n")

		var url, noteContent string
		if len(lines) > 0 && strings.HasPrefix(lines[0], "URL: ") {
			url = strings.TrimPrefix(lines[0], "URL: ")
			if len(lines) > 2 {
				noteContent = strings.Join(lines[2:], "\n")
			}
		} else {
			url = "unknown"
			noteContent = contentStr
		}

		var updatedAt int64
		if file.ModifiedTime != "" {
			if parsedTime, err := time.Parse(time.RFC3339, file.ModifiedTime); err == nil {
				updatedAt = parsedTime.Unix()
			} else {
				updatedAt = time.Now().Unix()
			}
		} else {
			updatedAt = time.Now().Unix()
		}

		notes = append(notes, NoteResponse{
			ID:        file.Id,
			URL:       url,
			Content:   noteContent,
			UpdatedAt: updatedAt,
		})
	}

	return notes, nil
}

func (s *GoogleDriveService) CreateNote(url, content string) (*NoteResponse, error) {
	service, err := s.getService()
	if err != nil {
		return nil, err
	}

	folderID, err := s.createNotaFolder()
	if err != nil {
		return nil, err
	}

	fileName := generateNoteName(url)
	query := fmt.Sprintf("name='%s' and '%s' in parents and trashed=false", fileName, folderID)
	existingFiles, err := service.Files.List().Q(query).Do()
	if err != nil {
		return nil, fmt.Errorf("failed to check for existing files: %v", err)
	}

	fileContent := fmt.Sprintf("URL: %s\n\n%s", url, content)

	if len(existingFiles.Files) > 0 {
		fileID := existingFiles.Files[0].Id

		file := &drive.File{
			Name: fileName,
		}

		_, err = service.Files.Update(fileID, file).Media(strings.NewReader(fileContent)).Do()
		if err != nil {
			return nil, fmt.Errorf("failed to update file: %v", err)
		}

		return &NoteResponse{
			ID:        fileID,
			URL:       url,
			Content:   content,
			UpdatedAt: time.Now().Unix(),
		}, nil
	} else {
		file := &drive.File{
			Name:     fileName,
			MimeType: "text/markdown",
			Parents:  []string{folderID},
		}

		createdFile, err := service.Files.Create(file).Media(strings.NewReader(fileContent)).Do()
		if err != nil {
			return nil, fmt.Errorf("failed to create file: %v", err)
		}

		return &NoteResponse{
			ID:        createdFile.Id,
			URL:       url,
			Content:   content,
			UpdatedAt: time.Now().Unix(),
		}, nil
	}
}

func (s *GoogleDriveService) UpdateNote(id, url, content string) (*NoteResponse, error) {
	service, err := s.getService()
	if err != nil {
		return nil, err
	}

	file, err := service.Files.Get(id).Do()
	if err != nil {
		return nil, fmt.Errorf("note not found: %v", err)
	}

	fileContent := fmt.Sprintf("URL: %s\n\n%s", url, content)

	updatedFile := &drive.File{
		Name: file.Name,
	}

	_, err = service.Files.Update(id, updatedFile).Media(strings.NewReader(fileContent)).Do()
	if err != nil {
		return nil, fmt.Errorf("failed to update note: %v", err)
	}

	return &NoteResponse{
		ID:        id,
		URL:       url,
		Content:   content,
		UpdatedAt: time.Now().Unix(),
	}, nil
}

func (s *GoogleDriveService) DeleteNote(id string) error {
	service, err := s.getService()
	if err != nil {
		return err
	}

	_, err = service.Files.Get(id).Do()
	if err != nil {
		return fmt.Errorf("note not found: %v", err)
	}

	err = service.Files.Delete(id).Do()
	if err != nil {
		return fmt.Errorf("failed to delete note: %v", err)
	}

	return nil
}
