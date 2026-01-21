package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"time"

	"github.com/gorilla/mux"
)

// RecommendationRequest represents the input for recommendations
type RecommendationRequest struct {
	UserID string `json:"user_id"`
}

// RecommendationItem represents a single recommendation
type RecommendationItem struct {
	ItemID string  `json:"item_id"`
	Title  string  `json:"title"`
	Score  float64 `json:"score"`
	Reason string  `json:"reason"`
}

// RecommendationResponse represents the API response
type RecommendationResponse struct {
	UserID          string               `json:"user_id"`
	Recommendations []RecommendationItem `json:"recommendations"`
	Error           string               `json:"error,omitempty"`
	Timestamp       string               `json:"timestamp"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error     string `json:"error"`
	Timestamp string `json:"timestamp"`
}

// RecommendationService handles the recommendation logic
type RecommendationService struct {
	dataDir    string
	pythonPath string
	scriptPath string
}

// NewRecommendationService creates a new recommendation service
func NewRecommendationService(dataDir, pythonPath, scriptPath string) *RecommendationService {
	return &RecommendationService{
		dataDir:    dataDir,
		pythonPath: pythonPath,
		scriptPath: scriptPath,
	}
}

// validateUserID validates the user ID format and existence
func (rs *RecommendationService) validateUserID(userID string) error {
	if userID == "" {
		return fmt.Errorf("user_id is required")
	}

	// Validate format (should be numeric string)
	matched, err := regexp.MatchString(`^[0-9]+$`, userID)
	if err != nil {
		return fmt.Errorf("error validating user_id format: %v", err)
	}
	if !matched {
		return fmt.Errorf("user_id must be a numeric string")
	}

	// Validate range (1-22 based on our dataset)
	userIDInt, err := strconv.Atoi(userID)
	if err != nil {
		return fmt.Errorf("user_id must be a valid number")
	}
	if userIDInt < 1 || userIDInt > 22 {
		return fmt.Errorf("user_id must be between 1 and 22")
	}

	return nil
}

// checkDataFiles verifies that all required data files exist
func (rs *RecommendationService) checkDataFiles() error {
	requiredFiles := []string{"users.json", "movies.json", "ratings.json", "friends.json"}
	
	for _, file := range requiredFiles {
		filePath := filepath.Join(rs.dataDir, file)
		if _, err := os.Stat(filePath); os.IsNotExist(err) {
			return fmt.Errorf("required data file not found: %s", filePath)
		}
	}
	return nil
}

// callPythonRecommender executes the Python recommendation algorithm
func (rs *RecommendationService) callPythonRecommender(userID string) (*RecommendationResponse, error) {
	// Verify data files exist
	if err := rs.checkDataFiles(); err != nil {
		return nil, err
	}

	// Prepare command
	cmd := exec.Command(rs.pythonPath, rs.scriptPath, userID, "--data-dir", rs.dataDir)
	
	// Set working directory to the project root
	workingDir := filepath.Dir(rs.dataDir)
	cmd.Dir = workingDir

	// Execute command and capture output
	output, err := cmd.Output()
	if err != nil {
		if exitError, ok := err.(*exec.ExitError); ok {
			return nil, fmt.Errorf("python script failed with exit code %d: %s", 
				exitError.ExitCode(), string(exitError.Stderr))
		}
		return nil, fmt.Errorf("failed to execute python script: %v", err)
	}

	// Parse JSON response from Python script
	var response RecommendationResponse
	if err := json.Unmarshal(output, &response); err != nil {
		return nil, fmt.Errorf("failed to parse python script response: %v", err)
	}

	// Add timestamp
	response.Timestamp = time.Now().UTC().Format(time.RFC3339)

	return &response, nil
}

// GetRecommendations handles the recommendation API endpoint
func (rs *RecommendationService) GetRecommendations(w http.ResponseWriter, r *http.Request) {
	// Set CORS headers
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Content-Type", "application/json")

	// Handle preflight OPTIONS request
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	// Extract user_id from query parameters
	userID := r.URL.Query().Get("user_id")
	
	// Validate input
	if err := rs.validateUserID(userID); err != nil {
		rs.sendErrorResponse(w, http.StatusBadRequest, err.Error())
		return
	}

	// Call Python recommender
	response, err := rs.callPythonRecommender(userID)
	if err != nil {
		log.Printf("Recommendation error for user %s: %v", userID, err)
		rs.sendErrorResponse(w, http.StatusInternalServerError, 
			fmt.Sprintf("Failed to generate recommendations: %v", err))
		return
	}

	// Check if Python script returned an error
	if response.Error != "" {
		rs.sendErrorResponse(w, http.StatusInternalServerError, response.Error)
		return
	}

	// Send successful response
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Failed to encode response: %v", err)
	}
}

// sendErrorResponse sends a standardized error response
func (rs *RecommendationService) sendErrorResponse(w http.ResponseWriter, statusCode int, message string) {
	w.WriteHeader(statusCode)
	errorResp := ErrorResponse{
		Error:     message,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}
	json.NewEncoder(w).Encode(errorResp)
}

// HealthCheck handles health check endpoint
func (rs *RecommendationService) HealthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	// Check if data files are accessible
	err := rs.checkDataFiles()
	if err != nil {
		rs.sendErrorResponse(w, http.StatusServiceUnavailable, 
			fmt.Sprintf("Service unhealthy: %v", err))
		return
	}

	health := map[string]interface{}{
		"status":    "healthy",
		"timestamp": time.Now().UTC().Format(time.RFC3339),
		"service":   "movie-recommendation-api",
		"version":   "1.0.0",
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(health)
}

// CORS middleware
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// Logging middleware
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s %v", r.Method, r.RequestURI, r.RemoteAddr, time.Since(start))
	})
}

func main() {
	// Configuration
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	dataDir := os.Getenv("DATA_DIR")
	if dataDir == "" {
		dataDir = "data"
	}

	pythonPath := os.Getenv("PYTHON_PATH")
	if pythonPath == "" {
		pythonPath = "python3"
	}

	scriptPath := os.Getenv("SCRIPT_PATH")
	if scriptPath == "" {
		scriptPath = "python/recommender.py"
	}

	// Verify script exists
	if _, err := os.Stat(scriptPath); os.IsNotExist(err) {
		log.Fatalf("Python script not found: %s", scriptPath)
	}

	// Initialize service
	service := NewRecommendationService(dataDir, pythonPath, scriptPath)

	// Verify data files on startup
	if err := service.checkDataFiles(); err != nil {
		log.Fatalf("Data files check failed: %v", err)
	}

	// Setup router
	r := mux.NewRouter()

	// API routes
	api := r.PathPrefix("/api/v1").Subrouter()
	api.HandleFunc("/recommendations", service.GetRecommendations).Methods("GET", "OPTIONS")
	api.HandleFunc("/health", service.HealthCheck).Methods("GET")

	// Legacy route (without /api/v1 prefix)
	r.HandleFunc("/recommendations", service.GetRecommendations).Methods("GET", "OPTIONS")
	r.HandleFunc("/health", service.HealthCheck).Methods("GET")

	// Apply middleware
	handler := loggingMiddleware(corsMiddleware(r))

	// Start server
	log.Printf("Starting Movie Recommendation API server on port %s", port)
	log.Printf("Data directory: %s", dataDir)
	log.Printf("Python path: %s", pythonPath)
	log.Printf("Script path: %s", scriptPath)
	
	if err := http.ListenAndServe(":"+port, handler); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}