package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/url"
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

func generateDefaultNoteName(urlStr string) string {
	parsedURL, err := url.Parse(urlStr)
	if err != nil {
		return "unknown"
	}
	
	parsedURL.RawQuery = ""
	parsedURL.Fragment = ""
	
	domain := strings.ReplaceAll(parsedURL.Hostname(), "www.", "")
	path := parsedURL.Path
	
	name := domain
	if path != "" && path != "/" {
		cleanPath := strings.Trim(path, "/")
		if cleanPath != "" {
			name += "#" + cleanPath
		}
	}
	
	return name
}

func getURLWithoutQuery(urlStr string) string {
	parsedURL, err := url.Parse(urlStr)
	if err != nil {
		return urlStr
	}
	
	parsedURL.RawQuery = ""
	parsedURL.Fragment = ""
	
	return parsedURL.String()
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

		var url, noteContent, noteName string
		if len(lines) > 0 && strings.HasPrefix(lines[0], "URL: ") {
			url = strings.TrimPrefix(lines[0], "URL: ")
			if len(lines) > 1 && strings.HasPrefix(lines[1], "NAME: ") {
				noteName = strings.TrimPrefix(lines[1], "NAME: ")
				if len(lines) > 3 {
					noteContent = strings.Join(lines[3:], "\n")
				}
			} else {
				noteName = generateDefaultNoteName(url)
				if len(lines) > 2 {
					noteContent = strings.Join(lines[2:], "\n")
				}
			}
		} else {
			url = "unknown"
			noteName = generateDefaultNoteName(url)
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
			Name:      noteName,
			UpdatedAt: updatedAt,
		})
	}

	return notes, nil
}

func (s *GoogleDriveService) CreateNote(url, content, name string) (*NoteResponse, error) {
	service, err := s.getService()
	if err != nil {
		return nil, err
	}

	folderID, err := s.createNotaFolder()
	if err != nil {
		return nil, err
	}

	if name == "" {
		name = generateDefaultNoteName(url)
	}


	urlWithoutQuery := getURLWithoutQuery(url)
	query := fmt.Sprintf("'%s' in parents and (mimeType='text/markdown' or mimeType='text/plain') and trashed=false", folderID)
	existingFiles, err := service.Files.List().Q(query).Do()
	if err != nil {
		return nil, fmt.Errorf("failed to check for existing files: %v", err)
	}

	var existingFileID string
	for _, file := range existingFiles.Files {
		resp, err := service.Files.Get(file.Id).Download()
		if err != nil {
			continue
		}
		content, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			continue
		}
		
		contentStr := string(content)
		lines := strings.Split(contentStr, "\n")
		if len(lines) > 0 && strings.HasPrefix(lines[0], "URL: ") {
			existingURL := strings.TrimPrefix(lines[0], "URL: ")
			if getURLWithoutQuery(existingURL) == urlWithoutQuery {
				existingFileID = file.Id
				break
			}
		}
	}

	fileContent := fmt.Sprintf("URL: %s\nNAME: %s\n\n%s", url, name, content)

	if existingFileID != "" {
		file := &drive.File{
			Name: name,
		}

		_, err = service.Files.Update(existingFileID, file).Media(strings.NewReader(fileContent)).Do()
		if err != nil {
			return nil, fmt.Errorf("failed to update file: %v", err)
		}

		return &NoteResponse{
			ID:        existingFileID,
			URL:       url,
			Content:   content,
			Name:      name,
			UpdatedAt: time.Now().Unix(),
		}, nil
	} else {
		file := &drive.File{
			Name:     name,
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
			Name:      name,
			UpdatedAt: time.Now().Unix(),
		}, nil
	}
}

func (s *GoogleDriveService) UpdateNote(id, url, content, name string) (*NoteResponse, error) {
	service, err := s.getService()
	if err != nil {
		return nil, err
	}

	file, err := service.Files.Get(id).Do()
	if err != nil {
		return nil, fmt.Errorf("note not found: %v", err)
	}

	if name == "" {
		name = file.Name
	}

	fileContent := fmt.Sprintf("URL: %s\nNAME: %s\n\n%s", url, name, content)

	updatedFile := &drive.File{
		Name: name,
	}

	_, err = service.Files.Update(id, updatedFile).Media(strings.NewReader(fileContent)).Do()
	if err != nil {
		return nil, fmt.Errorf("failed to update note: %v", err)
	}

	return &NoteResponse{
		ID:        id,
		URL:       url,
		Content:   content,
		Name:      name,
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
