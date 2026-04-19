package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"openolah/configs"
	"openolah/internal/installer"
	"openolah/internal/models"
	"openolah/internal/setup"
	dbpkg "openolah/pkg/db"
)

type SetupStep string

const (
	SetupStepDatabase   SetupStep = "database"
	SetupStepSite       SetupStep = "site"
	SetupStepAdmin      SetupStep = "admin"
	SetupStepComplete   SetupStep = "complete"
)

type SetupRequest struct {
	Language    string `json:"language"`
	ExternalUrl string `json:"externalUrl"`
	SiteTitle   string `json:"siteTitle"`
	Username    string `json:"username"`
	Email       string `json:"email"`
	Password    string `json:"password"`
}

type DatabaseTestRequest struct {
	Type     string `json:"type" binding:"required"`
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Username string `json:"username"`
	Password string `json:"password"`
	Database string `json:"database"`
	Path     string `json:"path"`
	SSLMode  string `json:"sslmode"`
}

type ExtendedSetupRequest struct {
	Language    string              `json:"language"`
	ExternalUrl string              `json:"externalUrl"`
	SiteTitle   string              `json:"siteTitle"`
	Username    string              `json:"username"`
	Email       string              `json:"email"`
	Password    string              `json:"password"`
	Database    DatabaseTestRequest `json:"database"`
}

type SetupState struct {
	CurrentStep SetupStep `json:"current_step"`
	Database    *DatabaseTestRequest `json:"database,omitempty"`
	Site        *SiteConfig `json:"site,omitempty"`
	Admin       *AdminConfig `json:"admin,omitempty"`
}

type SiteConfig struct {
	Language    string `json:"language"`
	ExternalUrl string `json:"externalUrl"`
	SiteTitle   string `json:"siteTitle"`
}

type AdminConfig struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type SetupStepRequest struct {
	Step     SetupStep            `json:"step" binding:"required"`
	Database *DatabaseTestRequest `json:"database,omitempty"`
	Site     *SiteConfig          `json:"site,omitempty"`
	Admin    *AdminConfig         `json:"admin,omitempty"`
}

type SetupStepResponse struct {
	Success    bool       `json:"success"`
	Message    string     `json:"message"`
	NextStep   SetupStep  `json:"nextStep,omitempty"`
	SetupState SetupState `json:"setupState"`
}

func SetupHandler(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		if setup.IsInitialized() {
			c.JSON(http.StatusBadRequest, gin.H{"error": "System already initialized"})
			return
		}

		var req SetupRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if req.Username == "" || req.Password == "" || req.Email == "" || req.SiteTitle == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "All fields are required"})
			return
		}

		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
			return
		}

		user := models.User{
			Username: req.Username,
			Email:    req.Email,
			Password: string(hashedPassword),
			Nickname: req.Username,
			Role:     "super-admin",
		}

		if err := db.Create(&user).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
			return
		}

		settings := []models.Setting{
			{Key: "site_title", Value: req.SiteTitle},
			{Key: "site_description", Value: "A modern blog powered by OpenOlah"},
			{Key: "external_url", Value: req.ExternalUrl},
			{Key: "language", Value: req.Language},
		}

		for _, setting := range settings {
			if err := db.Create(&setting).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save settings"})
				return
			}
		}

		if err := setup.GetSetupState().MarkInitialized(); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to mark as initialized"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Setup completed successfully"})
	}
}

func IsSetupRequired(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"isInitialized": setup.IsInitialized(),
	})
}

func TestDatabaseConnection(c *gin.Context) {
	var req DatabaseTestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid request: " + err.Error(),
		})
		return
	}

	config := dbpkg.DatabaseConfig{
		Type:     req.Type,
		Host:     req.Host,
		Port:     req.Port,
		Username: req.Username,
		Password: req.Password,
		Database: req.Database,
		FilePath: req.Path,
		SSLMode:  req.SSLMode,
	}

	connector, err := dbpkg.NewDatabaseConnector(config)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid database configuration: " + err.Error(),
		})
		return
	}

	if err := connector.TestConnection(); err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "Database connection failed: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Database connection successful",
	})
}

func ExtendedSetupHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		if setup.IsInitialized() {
			c.JSON(http.StatusBadRequest, gin.H{"error": "System already initialized"})
			return
		}

		var req ExtendedSetupRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if req.Username == "" || req.Password == "" || req.Email == "" || req.SiteTitle == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "All fields are required"})
			return
		}

		dbConfig := dbpkg.DatabaseConfig{
			Type:     req.Database.Type,
			Host:     req.Database.Host,
			Port:     req.Database.Port,
			Username: req.Database.Username,
			Password: req.Database.Password,
			Database: req.Database.Database,
			FilePath: req.Database.Path,
			SSLMode:  req.Database.SSLMode,
		}

		if dbConfig.Type == "" {
			dbConfig.Type = "sqlite"
			dbConfig.FilePath = "./data/openolah.db"
		}

		connector, err := dbpkg.NewDatabaseConnector(dbConfig)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid database configuration: " + err.Error()})
			return
		}

		if err := connector.CreateDatabase(); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create database: " + err.Error()})
			return
		}

		database, err := connector.Connect()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to connect to database: " + err.Error()})
			return
		}

		if err := models.AutoMigrate(database); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to migrate database: " + err.Error()})
			return
		}

		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
			return
		}

		user := models.User{
			Username: req.Username,
			Email:    req.Email,
			Password: string(hashedPassword),
			Nickname: req.Username,
			Role:     "super-admin",
		}

		if err := database.Create(&user).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
			return
		}

		settings := []models.Setting{
			{Key: "site_title", Value: req.SiteTitle},
			{Key: "site_description", Value: "A modern blog powered by OpenOlah"},
			{Key: "external_url", Value: req.ExternalUrl},
			{Key: "language", Value: req.Language},
		}

		for _, setting := range settings {
			if err := database.Create(&setting).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save settings"})
				return
			}
		}

		if err := setup.GetSetupState().MarkInitialized(); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to mark as initialized"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Setup completed successfully"})
	}
}

func MultiStepSetupHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		if setup.IsInitialized() {
			c.JSON(http.StatusBadRequest, gin.H{"error": "System already initialized"})
			return
		}

		var req SetupStepRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		state, err := loadSetupState()
		if err != nil {
			state = &SetupState{
				CurrentStep: SetupStepDatabase,
			}
		}

		switch req.Step {
		case SetupStepDatabase:
			response, err := handleDatabaseStep(c, req.Database, state)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}
			c.JSON(http.StatusOK, response)

		case SetupStepSite:
			response, err := handleSiteStep(req.Site, state)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}
			c.JSON(http.StatusOK, response)

		case SetupStepAdmin:
			response, err := handleAdminStep(req.Admin, state)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}
			c.JSON(http.StatusOK, response)

		case SetupStepComplete:
			response, err := handleCompleteStep(state)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			c.JSON(http.StatusOK, response)

		default:
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid step"})
		}
	}
}

func handleDatabaseStep(c *gin.Context, dbReq *DatabaseTestRequest, state *SetupState) (*SetupStepResponse, error) {
	if dbReq == nil {
		return nil, fmt.Errorf("database configuration is required")
	}

	if dbReq.Type == "" {
		return nil, fmt.Errorf("database type is required")
	}

	if dbReq.Type != "sqlite" {
		if dbReq.Host == "" || dbReq.Database == "" {
			return nil, fmt.Errorf("database host and database name are required")
		}
	}

	config := dbpkg.DatabaseConfig{
		Type:     dbReq.Type,
		Host:     dbReq.Host,
		Port:     dbReq.Port,
		Username: dbReq.Username,
		Password: dbReq.Password,
		Database: dbReq.Database,
		FilePath: dbReq.Path,
		SSLMode:  dbReq.SSLMode,
	}

	if config.Type == "sqlite" && config.FilePath == "" {
		config.FilePath = "./data/openolah.db"
	}

	connector, err := dbpkg.NewDatabaseConnector(config)
	if err != nil {
		return nil, fmt.Errorf("invalid database configuration: %w", err)
	}

	if err := connector.TestConnection(); err != nil {
		return nil, fmt.Errorf("database connection test failed: %w", err)
	}

	state.Database = dbReq
	state.CurrentStep = SetupStepSite

	if err := saveSetupState(state); err != nil {
		return nil, fmt.Errorf("failed to save setup state: %w", err)
	}

	log.Printf("[Setup] Database configuration validated: type=%s", config.Type)

	return &SetupStepResponse{
		Success:    true,
		Message:    "Database configuration validated successfully",
		NextStep:   SetupStepSite,
		SetupState: *state,
	}, nil
}

func handleSiteStep(siteReq *SiteConfig, state *SetupState) (*SetupStepResponse, error) {
	if siteReq == nil {
		return nil, fmt.Errorf("site configuration is required")
	}

	if siteReq.SiteTitle == "" {
		return nil, fmt.Errorf("site title is required")
	}

	if siteReq.Language == "" {
		siteReq.Language = "zh-CN"
	}

	state.Site = siteReq
	state.CurrentStep = SetupStepAdmin

	if err := saveSetupState(state); err != nil {
		return nil, fmt.Errorf("failed to save setup state: %w", err)
	}

	log.Printf("[Setup] Site configuration validated: title=%s", siteReq.SiteTitle)

	return &SetupStepResponse{
		Success:    true,
		Message:    "Site configuration validated successfully",
		NextStep:   SetupStepAdmin,
		SetupState: *state,
	}, nil
}

func handleAdminStep(adminReq *AdminConfig, state *SetupState) (*SetupStepResponse, error) {
	if adminReq == nil {
		return nil, fmt.Errorf("admin configuration is required")
	}

	if adminReq.Username == "" || adminReq.Password == "" || adminReq.Email == "" {
		return nil, fmt.Errorf("username, password and email are required")
	}

	if len(adminReq.Username) < 4 {
		return nil, fmt.Errorf("username must be at least 4 characters")
	}

	if len(adminReq.Password) < 5 {
		return nil, fmt.Errorf("password must be at least 5 characters")
	}

	state.Admin = adminReq
	state.CurrentStep = SetupStepComplete

	if err := saveSetupState(state); err != nil {
		return nil, fmt.Errorf("failed to save setup state: %w", err)
	}

	log.Printf("[Setup] Admin configuration validated: username=%s", adminReq.Username)

	return &SetupStepResponse{
		Success:    true,
		Message:    "Admin configuration validated successfully",
		NextStep:   SetupStepComplete,
		SetupState: *state,
	}, nil
}

func handleCompleteStep(state *SetupState) (*SetupStepResponse, error) {
	if state.Database == nil || state.Site == nil || state.Admin == nil {
		return nil, fmt.Errorf("incomplete setup state")
	}

	log.Println("[Setup] Starting installation process...")

	dbConfig := dbpkg.DatabaseConfig{
		Type:     state.Database.Type,
		Host:     state.Database.Host,
		Port:     state.Database.Port,
		Username: state.Database.Username,
		Password: state.Database.Password,
		Database: state.Database.Database,
		FilePath: state.Database.Path,
		SSLMode:  state.Database.SSLMode,
	}

	if dbConfig.Type == "sqlite" && dbConfig.FilePath == "" {
		dbConfig.FilePath = "./data/openolah.db"
	}

	log.Printf("[Setup] Step 1: Creating database...")
	connector, err := dbpkg.NewDatabaseConnector(dbConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create database connector: %w", err)
	}

	if err := connector.CreateDatabase(); err != nil {
		return nil, fmt.Errorf("failed to create database: %w", err)
	}

	database, err := connector.Connect()
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	log.Printf("[Setup] Step 2: Running database migrations...")
	if err := models.AutoMigrate(database); err != nil {
		return nil, fmt.Errorf("failed to migrate database: %w", err)
	}

	log.Printf("[Setup] Step 3: Creating admin user...")
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(state.Admin.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	user := models.User{
		Username: state.Admin.Username,
		Email:    state.Admin.Email,
		Password: string(hashedPassword),
		Nickname: state.Admin.Username,
		Role:     "super-admin",
	}

	if err := database.Create(&user).Error; err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	log.Printf("[Setup] Step 4: Saving site settings...")
	settings := []models.Setting{
		{Key: "site_title", Value: state.Site.SiteTitle},
		{Key: "site_description", Value: "A modern blog powered by OpenOlah"},
		{Key: "external_url", Value: state.Site.ExternalUrl},
		{Key: "language", Value: state.Site.Language},
	}

	for _, setting := range settings {
		if err := database.Create(&setting).Error; err != nil {
			return nil, fmt.Errorf("failed to save setting %s: %w", setting.Key, err)
		}
	}

	log.Printf("[Setup] Step 5: Loading initial data...")
	if err := loadInitialData(database, state.Admin.Username); err != nil {
		return nil, fmt.Errorf("failed to load initial data: %w", err)
	}

	log.Printf("[Setup] Step 6: Generating configuration file...")
	configGenerator := configs.NewConfigGenerator("./data/application.yaml")
	config := &configs.Config{
		Database: configs.DatabaseConfig{
			Type:     dbConfig.Type,
			Host:     dbConfig.Host,
			Port:     dbConfig.Port,
			Username: dbConfig.Username,
			Password: dbConfig.Password,
			Database: dbConfig.Database,
			Path:     dbConfig.FilePath,
			SSLMode:  dbConfig.SSLMode,
		},
		Server: configs.ServerConfig{
			Port: 8090,
			Mode: "release",
		},
		Log: configs.LogConfig{
			Level:    "info",
			FilePath: "./logs/openolah.log",
		},
		System: configs.SystemConfig{
			Installed: true,
		},
	}

	if err := configGenerator.Generate(config); err != nil {
		return nil, fmt.Errorf("failed to generate config: %w", err)
	}

	log.Printf("[Setup] Step 7: Marking system as initialized...")
	if err := setup.GetSetupState().MarkInitialized(); err != nil {
		return nil, fmt.Errorf("failed to mark as initialized: %w", err)
	}

	if err := clearSetupState(); err != nil {
		log.Printf("[Setup] Warning: failed to clear setup state: %v", err)
	}

	log.Println("[Setup] Installation completed successfully!")

	return &SetupStepResponse{
		Success:    true,
		Message:    "Installation completed successfully",
		SetupState: *state,
	}, nil
}

func loadInitialData(db *gorm.DB, username string) error {
	initialDataPath := "./resources/initial-data.yaml"
	
	data, err := os.ReadFile(initialDataPath)
	if err != nil {
		log.Printf("[Setup] Warning: failed to read initial data file: %v, skipping initial data loading", err)
		return nil
	}

	loader := installer.NewDataLoader(db, username)
	if err := loader.LoadFromYAML(data); err != nil {
		return fmt.Errorf("failed to load initial data: %w", err)
	}

	log.Printf("[Setup] Initial data loaded successfully")
	return nil
}

func loadSetupState() (*SetupState, error) {
	data, err := os.ReadFile("./data/setup-state.json")
	if err != nil {
		return nil, err
	}

	var state SetupState
	if err := json.Unmarshal(data, &state); err != nil {
		return nil, err
	}

	return &state, nil
}

func saveSetupState(state *SetupState) error {
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile("./data/setup-state.json", data, 0600)
}

func clearSetupState() error {
	return os.Remove("./data/setup-state.json")
}

func GetSetupState(c *gin.Context) {
	if setup.IsInitialized() {
		c.JSON(http.StatusOK, gin.H{
			"isInitialized": true,
			"currentStep":   SetupStepComplete,
		})
		return
	}

	state, err := loadSetupState()
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"isInitialized": false,
			"currentStep":   SetupStepDatabase,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"isInitialized": false,
		"currentStep":   state.CurrentStep,
		"setupState":    state,
	})
}
