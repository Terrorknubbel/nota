package main

func CreateAppContext(config *Config) *AppContext {
	driveService := createDriveService(config)

	return &AppContext{
		Config:       config,
		DriveService: driveService,
		StateStore:   make(map[string]bool),
	}
}

func createDriveService(config *Config) DriveService {
	if config.IsTestEnvironment() {
		return NewFakeDriveService()
	}

	return NewGoogleDriveService(config)
}
