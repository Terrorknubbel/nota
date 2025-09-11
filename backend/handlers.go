package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"
	"golang.org/x/oauth2"
)

func validateURL(urlStr string) error {
	if urlStr == "" {
		return fmt.Errorf("URL cannot be empty")
	}
	
	if len(urlStr) > 2048 {
		return fmt.Errorf("URL too long")
	}
	
	parsedURL, err := url.Parse(urlStr)
	if err != nil {
		return fmt.Errorf("invalid URL format")
	}
	
	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return fmt.Errorf("URL must use http or https scheme")
	}
	
	if parsedURL.Host == "" {
		return fmt.Errorf("URL must have a host")
	}
	
	dangerousSchemes := []string{"javascript:", "data:", "file:", "ftp:"}
	for _, scheme := range dangerousSchemes {
		if strings.HasPrefix(strings.ToLower(urlStr), scheme) {
			return fmt.Errorf("URL scheme not allowed")
		}
	}
	
	return nil
}

func validateContent(content string) error {
	if content == "" {
		return fmt.Errorf("content cannot be empty")
	}
	
	if len(content) > 100000 {
		return fmt.Errorf("content too long")
	}
	
	return nil
}

func sendSuccess(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, APIResponse{
		Success: true,
		Data:    data,
	})
}

func sendError(c *gin.Context, statusCode int, code, message, details string) {
	c.JSON(statusCode, APIResponse{
		Success: false,
		Error: &APIError{
			Code:    code,
			Message: message,
			Details: details,
		},
	})
}

func sendValidationError(c *gin.Context, message string) {
	sendError(c, http.StatusBadRequest, "VALIDATION_ERROR", message, "")
}

func sendInternalError(c *gin.Context, message string, details string) {
	sendError(c, http.StatusInternalServerError, "INTERNAL_ERROR", message, details)
}

func sendUnauthorizedError(c *gin.Context) {
	sendError(c, http.StatusUnauthorized, "UNAUTHORIZED", "Not authenticated", "")
}

func SetupRoutes(r *gin.Engine, appCtx *AppContext) {
	r.GET("/auth/google", handleGoogleAuth(appCtx))
	r.GET("/auth/callback", handleAuthCallback(appCtx))
	r.GET("/auth/status", handleAuthStatus(appCtx))

	r.GET("/notes", handleGetNotes(appCtx))
	r.POST("/notes", handleCreateNote(appCtx))
	r.PUT("/notes/:id", handleUpdateNote(appCtx))
	r.DELETE("/notes/:id", handleDeleteNote(appCtx))
}

func handleGoogleAuth(appCtx *AppContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		driveService := appCtx.DriveService
		if googleService, ok := driveService.(*GoogleDriveService); ok {
			stateBytes := make([]byte, 32)
			if _, err := rand.Read(stateBytes); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate state"})
				return
			}
			state := hex.EncodeToString(stateBytes)
			
			appCtx.StateStore[state] = true
			
			url := googleService.oauthConfig.AuthCodeURL(state, oauth2.AccessTypeOffline)
			c.JSON(http.StatusOK, gin.H{"auth_url": url})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "OAuth not available in test mode"})
		}
	}
}

func handleAuthCallback(appCtx *AppContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		code := c.Query("code")
		state := c.Query("state")
		
		if code == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Authorization code not provided"})
			return
		}
		
		if state == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "State parameter not provided"})
			return
		}
		
		if !appCtx.StateStore[state] {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid state parameter"})
			return
		}
		
		delete(appCtx.StateStore, state)

		driveService := appCtx.DriveService
		if googleService, ok := driveService.(*GoogleDriveService); ok {
			token, err := googleService.oauthConfig.Exchange(c.Request.Context(), code)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to exchange token"})
				return
			}

			driveService.SetToken(token)
			log.Printf("User authenticated successfully, token stored")

			c.JSON(http.StatusOK, gin.H{
				"message": "Authentication successful! You can close this window.",
			})
		} else {
			fakeToken := &oauth2.Token{AccessToken: "fake_token"}
			driveService.SetToken(fakeToken)
			c.JSON(http.StatusOK, gin.H{
				"message": "Authentication successful (test mode)!",
			})
		}
	}
}

func handleAuthStatus(appCtx *AppContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		authenticated := appCtx.DriveService.IsAuthenticated()
		c.JSON(http.StatusOK, gin.H{"authenticated": authenticated})
	}
}

func handleGetNotes(appCtx *AppContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !appCtx.DriveService.IsAuthenticated() {
			sendUnauthorizedError(c)
			return
		}

		notes, err := appCtx.DriveService.ListNotes()
		if err != nil {
			log.Printf("Failed to retrieve notes: %v", err)
			sendInternalError(c, "Failed to retrieve notes", err.Error())
			return
		}

		sendSuccess(c, gin.H{"notes": notes})
	}
}

func handleCreateNote(appCtx *AppContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !appCtx.DriveService.IsAuthenticated() {
			sendUnauthorizedError(c)
			return
		}

		var req NoteRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			sendValidationError(c, "Invalid request body")
			return
		}

		if err := validateURL(req.URL); err != nil {
			sendValidationError(c, err.Error())
			return
		}
		
		if err := validateContent(req.Content); err != nil {
			sendValidationError(c, err.Error())
			return
		}

		note, err := appCtx.DriveService.CreateNote(req.URL, req.Content, req.Name)
		if err != nil {
			log.Printf("Failed to create note: %v", err)
			sendInternalError(c, "Failed to create note", err.Error())
			return
		}

		sendSuccess(c, gin.H{
			"note": note,
		})
	}
}

func handleUpdateNote(appCtx *AppContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !appCtx.DriveService.IsAuthenticated() {
			sendUnauthorizedError(c)
			return
		}

		noteID := c.Param("id")
		if noteID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Note ID is required"})
			return
		}

		var req NoteRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			sendValidationError(c, "Invalid request body")
			return
		}

		if err := validateURL(req.URL); err != nil {
			sendValidationError(c, err.Error())
			return
		}
		
		if err := validateContent(req.Content); err != nil {
			sendValidationError(c, err.Error())
			return
		}

		note, err := appCtx.DriveService.UpdateNote(noteID, req.URL, req.Content, req.Name)
		if err != nil {
			log.Printf("Failed to update note: %v", err)
			sendInternalError(c, "Failed to update note", err.Error())
			return
		}

		sendSuccess(c, gin.H{
			"note": note,
		})
	}
}

func handleDeleteNote(appCtx *AppContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !appCtx.DriveService.IsAuthenticated() {
			sendUnauthorizedError(c)
			return
		}

		noteID := c.Param("id")
		if noteID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Note ID is required"})
			return
		}

		err := appCtx.DriveService.DeleteNote(noteID)
		if err != nil {
			log.Printf("Failed to delete note: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete note"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"message": "Note deleted",
			"id":      noteID,
		})
	}
}
