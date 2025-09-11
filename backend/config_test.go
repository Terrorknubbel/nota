package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

type ConfigTestSuite struct {
	suite.Suite
}

func (suite *ConfigTestSuite) TestIsTestEnvironment() {
	suite.Run("returns true for test environment", func() {
		config := &Config{Environment: "test"}
		assert.True(suite.T(), config.IsTestEnvironment())
	})

	suite.Run("returns false for development environment", func() {
		config := &Config{Environment: "development"}
		assert.False(suite.T(), config.IsTestEnvironment())
	})
}

func TestConfigTestSuite(t *testing.T) {
	suite.Run(t, new(ConfigTestSuite))
}

