package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
	"golang.org/x/oauth2"
)

type FakeDriveServiceTestSuite struct {
	suite.Suite
	service *FakeDriveService
}

func (suite *FakeDriveServiceTestSuite) SetupTest() {
	suite.service = NewFakeDriveService()
}

func (suite *FakeDriveServiceTestSuite) TestAuthentication() {
	suite.Run("is not authenticated initially", func() {
		assert.False(suite.T(), suite.service.IsAuthenticated())
	})

	suite.Run("becomes authenticated after setting token", func() {
		token := &oauth2.Token{AccessToken: "test_token"}
		suite.service.SetToken(token)

		assert.True(suite.T(), suite.service.IsAuthenticated())
		assert.Equal(suite.T(), token, suite.service.GetToken())
	})
}

func (suite *FakeDriveServiceTestSuite) TestCreateNote() {
	suite.service.SetToken(&oauth2.Token{AccessToken: "test_token"})

	suite.Run("creates note with correct properties", func() {
		note, err := suite.service.CreateNote("https://example.com", "Test content", "test_note")

		assert.NoError(suite.T(), err)
		assert.Equal(suite.T(), "https://example.com", note.URL)
		assert.Equal(suite.T(), "Test content", note.Content)
		assert.NotEmpty(suite.T(), note.ID)
		assert.Equal(suite.T(), 1, suite.service.GetNoteCount())
	})
}

func (suite *FakeDriveServiceTestSuite) TestUpdateNote() {
	suite.service.SetToken(&oauth2.Token{AccessToken: "test_token"})

	suite.Run("updates existing note", func() {
		note, _ := suite.service.CreateNote("https://example.com", "Original content", "test_note")
		updatedNote, err := suite.service.UpdateNote(note.ID, "https://example.com", "Updated content", "updated_note")

		assert.NoError(suite.T(), err)
		assert.Equal(suite.T(), "Updated content", updatedNote.Content)
		assert.Equal(suite.T(), note.ID, updatedNote.ID)
	})
}

func (suite *FakeDriveServiceTestSuite) TestDeleteNote() {
	suite.service.SetToken(&oauth2.Token{AccessToken: "test_token"})

	suite.Run("deletes note successfully", func() {
		note, _ := suite.service.CreateNote("https://example.com", "Test content", "test_note")
		err := suite.service.DeleteNote(note.ID)

		assert.NoError(suite.T(), err)
		assert.Equal(suite.T(), 0, suite.service.GetNoteCount())
	})
}

func (suite *FakeDriveServiceTestSuite) TestListNotes() {
	suite.service.SetToken(&oauth2.Token{AccessToken: "test_token"})

	suite.Run("returns all created notes", func() {
		suite.service.CreateNote("https://example.com", "Content 1", "note1")
		suite.service.CreateNote("https://test.com", "Content 2", "note2")

		notes, err := suite.service.ListNotes()

		assert.NoError(suite.T(), err)
		assert.Len(suite.T(), notes, 2)
	})
}

func (suite *FakeDriveServiceTestSuite) TestUnauthenticatedAccess() {
	suite.Run("fails all operations without authentication", func() {
		_, err := suite.service.ListNotes()
		assert.Error(suite.T(), err)

		_, err = suite.service.CreateNote("https://example.com", "content", "test")
		assert.Error(suite.T(), err)

		_, err = suite.service.UpdateNote("id", "https://example.com", "content", "test")
		assert.Error(suite.T(), err)

		err = suite.service.DeleteNote("id")
		assert.Error(suite.T(), err)
	})
}

func TestFakeDriveServiceTestSuite(t *testing.T) {
	suite.Run(t, new(FakeDriveServiceTestSuite))
}
