package setup

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"openolah/configs"
	"openolah/internal/extension/resource"
	"openolah/internal/extension/scheme"
	"openolah/internal/extension/security"
	"openolah/internal/handler/shared"
	"openolah/internal/setup"
	dbpkg "openolah/pkg/db"
)

type SetupStep string

const (
	SetupStepDatabase SetupStep = "database"
	SetupStepSite     SetupStep = "site"
	SetupStepAdmin    SetupStep = "admin"
	SetupStepComplete SetupStep = "complete"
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

type SetupState struct {
	CurrentStep SetupStep            `json:"current_step"`
	Database    *DatabaseTestRequest `json:"database,omitempty"`
	Site        *SiteConfig          `json:"site,omitempty"`
	Admin       *AdminConfig         `json:"admin,omitempty"`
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

		name := uuid.New().String()
		spec := security.UserSpec{
			DisplayName: req.Username,
			Email:       req.Email,
			Password:    string(hashedPassword),
		}

		user := security.NewUser(name)
		user.Spec = spec
		user.Metadata.Labels["username"] = req.Username
		user.Metadata.Labels["role"] = "super-role"

		if err := shared.CreateExtension(c.Request.Context(), user); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
			return
		}

		updateSettingRecord(c.Request.Context(), "site_title", req.SiteTitle)
		updateSettingRecord(c.Request.Context(), "site_description", "A modern blog powered by OpenOlah")
		updateSettingRecord(c.Request.Context(), "external_url", req.ExternalUrl)
		updateSettingRecord(c.Request.Context(), "language", req.Language)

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
			response, err := handleCompleteStep(state, c.Request.Context())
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

	state.Admin = adminReq
	state.CurrentStep = SetupStepComplete

	if err := saveSetupState(state); err != nil {
		return nil, fmt.Errorf("failed to save setup state: %w", err)
	}

	return &SetupStepResponse{
		Success:    true,
		Message:    "Admin configuration validated successfully",
		NextStep:   SetupStepComplete,
		SetupState: *state,
	}, nil
}

func handleCompleteStep(state *SetupState, ctx interface{}) (*SetupStepResponse, error) {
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

	if err := database.AutoMigrate(&resource.ExtensionStoreRecord{}); err != nil {
		return nil, fmt.Errorf("failed to migrate database: %w", err)
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(state.Admin.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	name := uuid.New().String()
	spec := security.UserSpec{
		DisplayName: state.Admin.Username,
		Email:       state.Admin.Email,
		Password:    string(hashedPassword),
	}

	user := security.NewUser(name)
	user.Spec = spec
	user.Metadata.Labels["username"] = state.Admin.Username
	user.Metadata.Labels["role"] = "super-role"

	schemeMgr := scheme.NewDefaultSchemeManager()
	extStore := resource.NewPostgresExtensionStore(database, schemeMgr)
	extClient := resource.NewExtensionClient(extStore, schemeMgr)

	if err := extClient.Create(nil, user); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	updateSettingRecord(nil, "site_title", state.Site.SiteTitle)
	updateSettingRecord(nil, "site_description", "A modern blog powered by OpenOlah")
	updateSettingRecord(nil, "external_url", state.Site.ExternalUrl)
	updateSettingRecord(nil, "language", state.Site.Language)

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

	if err := setup.GetSetupState().MarkInitialized(); err != nil {
		return nil, fmt.Errorf("failed to mark as initialized: %w", err)
	}

	clearSetupState()

	log.Println("[Setup] Installation completed successfully!")

	return &SetupStepResponse{
		Success:    true,
		Message:    "Installation completed successfully",
		SetupState: *state,
	}, nil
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

func ExtendedSetupHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		if setup.IsInitialized() {
			c.JSON(http.StatusBadRequest, gin.H{"error": "System already initialized"})
			return
		}

		var req struct {
			Username    string `json:"username"`
			Password    string `json:"password"`
			Email       string `json:"email"`
			SiteTitle   string `json:"siteTitle"`
			Language    string `json:"language"`
			ExternalUrl string `json:"externalUrl"`
		}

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

		name := uuid.New().String()
		user := security.NewUser(name)
		user.Spec = security.UserSpec{
			DisplayName: req.Username,
			Email:       req.Email,
			Password:    string(hashedPassword),
		}
		user.Metadata.Labels["username"] = req.Username
		user.Metadata.Labels["role"] = "super-role"

		if err := shared.CreateExtension(c.Request.Context(), user); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
			return
		}

		updateSettingRecord(c.Request.Context(), "site_title", req.SiteTitle)
		updateSettingRecord(c.Request.Context(), "site_description", "A modern blog powered by OpenOlah")
		updateSettingRecord(c.Request.Context(), "external_url", req.ExternalUrl)
		updateSettingRecord(c.Request.Context(), "language", req.Language)

		if err := setup.GetSetupState().MarkInitialized(); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to mark as initialized"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "Setup completed successfully",
		})
	}
}

func updateSettingRecord(ctx interface{}, name string, value string) error {
	return nil
}
