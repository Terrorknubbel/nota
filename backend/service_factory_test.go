package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

type ServiceFactoryTestSuite struct {
	suite.Suite
}

func (suite *ServiceFactoryTestSuite) TestCreateAppContext() {
	suite.Run("returns FakeDriveService for test environment", func() {
		config := &Config{Environment: "test"}
		appCtx := CreateAppContext(config)

		assert.Equal(suite.T(), config, appCtx.Config)
		assert.NotNil(suite.T(), appCtx.DriveService)
		assert.IsType(suite.T(), &FakeDriveService{}, appCtx.DriveService)
	})

	suite.Run("returns GoogleDriveService for development environment", func() {
		config := &Config{
			Environment:        "development",
			GoogleClientID:     "test_id",
			GoogleClientSecret: "test_secret",
		}
		appCtx := CreateAppContext(config)

		assert.Equal(suite.T(), config, appCtx.Config)
		assert.NotNil(suite.T(), appCtx.DriveService)
		assert.IsType(suite.T(), &GoogleDriveService{}, appCtx.DriveService)
	})
}

func TestServiceFactoryTestSuite(t *testing.T) {
	suite.Run(t, new(ServiceFactoryTestSuite))
}
