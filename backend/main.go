package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/gorilla/mux"
	"github.com/gorilla/websocket"
	"github.com/google/uuid"
	_ "github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"
)

// Global variables for the application
var (
	db     *sql.DB
	upgrader = websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool {
			return true // Allow all origins for demo
		},
	}
	clients    = make(map[*websocket.Conn]bool)
	clientsMux sync.RWMutex
)

// Models
type User struct {
	ID           string    `json:"id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	Name         string    `json:"name"`
	Role         string    `json:"role"`
	CreatedAt    time.Time `json:"created_at"`
}

type Organization struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Slug        string    `json:"slug"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
}

type Team struct {
	ID             string    `json:"id"`
	OrganizationID string    `json:"organization_id"`
	Name           string    `json:"name"`
	CreatedAt      time.Time `json:"created_at"`
}

type Service struct {
	ID             string    `json:"id"`
	OrganizationID string    `json:"organization_id"`
	Name           string    `json:"name"`
	Description    string    `json:"description"`
	Status         string    `json:"status"`
	Uptime         float64   `json:"uptime"`
	LastCheck      time.Time `json:"last_check"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type Incident struct {
	ID             string    `json:"id"`
	OrganizationID string    `json:"organization_id"`
	ServiceID      string    `json:"service_id"`
	Title          string    `json:"title"`
	Description    string    `json:"description"`
	Status         string    `json:"status"`
	Severity       string    `json:"severity"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
	ResolvedAt     *time.Time `json:"resolved_at"`
}

type IncidentUpdate struct {
	ID          string    `json:"id"`
	IncidentID  string    `json:"incident_id"`
	Message     string    `json:"message"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}

// Rate limiting
type RateLimiter struct {
	tokens    map[string]int
	timestamps map[string]time.Time
	mux       sync.RWMutex
}

func NewRateLimiter() *RateLimiter {
	return &RateLimiter{
		tokens:    make(map[string]int),
		timestamps: make(map[string]time.Time),
	}
}

func (rl *RateLimiter) Allow(key string, limit int, window time.Duration) bool {
	rl.mux.Lock()
	defer rl.mux.Unlock()

	now := time.Now()
	if last, exists := rl.timestamps[key]; exists && now.Sub(last) > window {
		rl.tokens[key] = limit
		rl.timestamps[key] = now
	}

	if rl.tokens[key] > 0 {
		rl.tokens[key]--
		return true
	}
	return false
}

var rateLimiter = NewRateLimiter()

// Middleware
func rateLimitMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		key := r.RemoteAddr
		if !rateLimiter.Allow(key, 100, time.Minute) {
			http.Error(w, "Rate limit exceeded", http.StatusTooManyRequests)
			return
		}
		next.ServeHTTP(w, r)
	}
}

func loggingMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		requestID := uuid.New().String()
		
		// Add request ID to context
		ctx := context.WithValue(r.Context(), "requestID", requestID)
		r = r.WithContext(ctx)
		
		log.Printf("[%s] %s %s", requestID, r.Method, r.URL.Path)
		
		next.ServeHTTP(w, r)
		
		log.Printf("[%s] %s %s completed in %v", requestID, r.Method, r.URL.Path, time.Since(start))
	}
}

func corsMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		
		next.ServeHTTP(w, r)
	}
}

// Database initialization
func initDB() error {
	var err error
	
	// For production, use environment variables
	connStr := os.Getenv("DATABASE_URL")
	if connStr == "" {
		// Fallback for local development
		connStr = "postgres://postgres:password@localhost:5432/statuspage?sslmode=disable"
	}
	
	db, err = sql.Open("postgres", connStr)
	if err != nil {
		return err
	}
	
	// Test connection
	if err = db.Ping(); err != nil {
		return err
	}
	
	// Create tables if they don't exist
	return createTables()
}

func createTables() error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS organizations (
			id UUID PRIMARY KEY,
			name VARCHAR(255) NOT NULL,
			slug VARCHAR(255) UNIQUE NOT NULL,
			description TEXT,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		
		`CREATE TABLE IF NOT EXISTS users (
			id UUID PRIMARY KEY,
			email VARCHAR(255) UNIQUE NOT NULL,
			password_hash VARCHAR(255) NOT NULL,
			name VARCHAR(255) NOT NULL,
			role VARCHAR(50) NOT NULL,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		
		`CREATE TABLE IF NOT EXISTS teams (
			id UUID PRIMARY KEY,
			organization_id UUID REFERENCES organizations(id),
			name VARCHAR(255) NOT NULL,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		
		`CREATE TABLE IF NOT EXISTS services (
			id UUID PRIMARY KEY,
			organization_id UUID REFERENCES organizations(id),
			name VARCHAR(255) NOT NULL,
			description TEXT,
			status VARCHAR(50) DEFAULT 'operational',
			uptime DECIMAL(5,2) DEFAULT 100.00,
			last_check TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		
		`CREATE TABLE IF NOT EXISTS incidents (
			id UUID PRIMARY KEY,
			organization_id UUID REFERENCES organizations(id),
			service_id UUID REFERENCES services(id),
			title VARCHAR(255) NOT NULL,
			description TEXT,
			status VARCHAR(50) DEFAULT 'investigating',
			severity VARCHAR(50) DEFAULT 'medium',
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			resolved_at TIMESTAMP
		)`,
		
		`CREATE TABLE IF NOT EXISTS incident_updates (
			id UUID PRIMARY KEY,
			incident_id UUID REFERENCES incidents(id),
			message TEXT NOT NULL,
			status VARCHAR(50) NOT NULL,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
	}
	
	for _, query := range queries {
		if _, err := db.Exec(query); err != nil {
			return err
		}
	}
	
	return nil
}

// WebSocket handlers
func handleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade failed: %v", err)
		return
	}
	
	clientsMux.Lock()
	clients[conn] = true
	clientsMux.Unlock()
	
	defer func() {
		clientsMux.Lock()
		delete(clients, conn)
		clientsMux.Unlock()
		conn.Close()
	}()
	
	// Keep connection alive
	for {
		_, _, err := conn.ReadMessage()
		if err != nil {
			break
		}
	}
}

func broadcastStatusUpdate(update interface{}) {
	data, err := json.Marshal(update)
	if err != nil {
		log.Printf("Failed to marshal update: %v", err)
		return
	}
	
	clientsMux.RLock()
	defer clientsMux.RUnlock()
	
	for client := range clients {
		err := client.WriteMessage(websocket.TextMessage, data)
		if err != nil {
			log.Printf("Failed to send message to client: %v", err)
			client.Close()
			delete(clients, client)
		}
	}
}

// API Handlers
func createUser(w http.ResponseWriter, r *http.Request) {
	var user User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	
	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.PasswordHash), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, "Failed to hash password", http.StatusInternalServerError)
		return
	}
	
	user.ID = uuid.New().String()
	user.PasswordHash = string(hashedPassword)
	user.CreatedAt = time.Now()
	
	_, err = db.Exec(`
		INSERT INTO users (id, email, password_hash, name, role, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, user.ID, user.Email, user.PasswordHash, user.Name, user.Role, user.CreatedAt)
	
	if err != nil {
		http.Error(w, "Failed to create user", http.StatusInternalServerError)
		return
	}
	
	user.PasswordHash = ""
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

func createOrganization(w http.ResponseWriter, r *http.Request) {
	var org Organization
	if err := json.NewDecoder(r.Body).Decode(&org); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	
	org.ID = uuid.New().String()
	org.CreatedAt = time.Now()
	
	_, err := db.Exec(`
		INSERT INTO organizations (id, name, slug, description, created_at)
		VALUES ($1, $2, $3, $4, $5)
	`, org.ID, org.Name, org.Slug, org.Description, org.CreatedAt)
	
	if err != nil {
		http.Error(w, "Failed to create organization", http.StatusInternalServerError)
		return
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(org)
}

func createService(w http.ResponseWriter, r *http.Request) {
	var service Service
	if err := json.NewDecoder(r.Body).Decode(&service); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	
	service.ID = uuid.New().String()
	service.CreatedAt = time.Now()
	service.UpdatedAt = time.Now()
	service.LastCheck = time.Now()
	
	_, err := db.Exec(`
		INSERT INTO services (id, organization_id, name, description, status, uptime, last_check, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`, service.ID, service.OrganizationID, service.Name, service.Description, service.Status, service.Uptime, service.LastCheck, service.CreatedAt, service.UpdatedAt)
	
	if err != nil {
		http.Error(w, "Failed to create service", http.StatusInternalServerError)
		return
	}
	
	// Broadcast update
	broadcastStatusUpdate(map[string]interface{}{
		"type": "service_created",
		"service": service,
	})
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(service)
}

func updateServiceStatus(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	serviceID := vars["id"]
	
	var update struct {
		Status string `json:"status"`
	}
	
	if err := json.NewDecoder(r.Body).Decode(&update); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	
	_, err := db.Exec(`
		UPDATE services 
		SET status = $1, updated_at = $2
		WHERE id = $3
	`, update.Status, time.Now(), serviceID)
	
	if err != nil {
		http.Error(w, "Failed to update service", http.StatusInternalServerError)
		return
	}
	
	// Broadcast update
	broadcastStatusUpdate(map[string]interface{}{
		"type": "service_status_updated",
		"service_id": serviceID,
		"status": update.Status,
		"timestamp": time.Now(),
	})
	
	w.WriteHeader(http.StatusOK)
}

func createIncident(w http.ResponseWriter, r *http.Request) {
	var incident Incident
	if err := json.NewDecoder(r.Body).Decode(&incident); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	
	incident.ID = uuid.New().String()
	incident.CreatedAt = time.Now()
	incident.UpdatedAt = time.Now()
	
	_, err := db.Exec(`
		INSERT INTO incidents (id, organization_id, service_id, title, description, status, severity, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`, incident.ID, incident.OrganizationID, incident.ServiceID, incident.Title, incident.Description, incident.Status, incident.Severity, incident.CreatedAt, incident.UpdatedAt)
	
	if err != nil {
		http.Error(w, "Failed to create incident", http.StatusInternalServerError)
		return
	}
	
	// Broadcast update
	broadcastStatusUpdate(map[string]interface{}{
		"type": "incident_created",
		"incident": incident,
	})
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(incident)
}

func getPublicStatus(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	orgSlug := vars["slug"]
	
	// Get organization
	var org Organization
	err := db.QueryRow(`
		SELECT id, name, slug, description, created_at
		FROM organizations WHERE slug = $1
	`, orgSlug).Scan(&org.ID, &org.Name, &org.Slug, &org.Description, &org.CreatedAt)
	
	if err != nil {
		http.Error(w, "Organization not found", http.StatusNotFound)
		return
	}
	
	// Get services
	services, err := db.Query(`
		SELECT id, name, description, status, uptime, last_check, created_at, updated_at
		FROM services WHERE organization_id = $1
	`, org.ID)
	
	if err != nil {
		http.Error(w, "Failed to fetch services", http.StatusInternalServerError)
		return
	}
	defer services.Close()
	
	var serviceList []Service
	for services.Next() {
		var service Service
		err := services.Scan(&service.ID, &service.Name, &service.Description, &service.Status, &service.Uptime, &service.LastCheck, &service.CreatedAt, &service.UpdatedAt)
		if err != nil {
			continue
		}
		service.OrganizationID = org.ID
		serviceList = append(serviceList, service)
	}
	
	// Get active incidents
	incidents, err := db.Query(`
		SELECT id, service_id, title, description, status, severity, created_at, updated_at
		FROM incidents 
		WHERE organization_id = $1 AND status != 'resolved'
		ORDER BY created_at DESC
	`, org.ID)
	
	if err != nil {
		http.Error(w, "Failed to fetch incidents", http.StatusInternalServerError)
		return
	}
	defer incidents.Close()
	
	var incidentList []Incident
	for incidents.Next() {
		var incident Incident
		err := incidents.Scan(&incident.ID, &incident.ServiceID, &incident.Title, &incident.Description, &incident.Status, &incident.Severity, &incident.CreatedAt, &incident.UpdatedAt)
		if err != nil {
			continue
		}
		incident.OrganizationID = org.ID
		incidentList = append(incidentList, incident)
	}
	
	response := map[string]interface{}{
		"organization": org,
		"services": serviceList,
		"incidents": incidentList,
		"overall_status": calculateOverallStatus(serviceList),
		"last_updated": time.Now(),
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func calculateOverallStatus(services []Service) string {
	if len(services) == 0 {
		return "unknown"
	}
	
	statusCounts := make(map[string]int)
	for _, service := range services {
		statusCounts[service.Status]++
	}
	
	if statusCounts["major_outage"] > 0 {
		return "major_outage"
	}
	if statusCounts["partial_outage"] > 0 {
		return "partial_outage"
	}
	if statusCounts["degraded_performance"] > 0 {
		return "degraded_performance"
	}
	
	return "operational"
}

// Health check endpoint
func healthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status": "healthy",
		"timestamp": time.Now(),
		"version": "1.0.0",
	})
}

// Main function - standard Go HTTP server
func main() {
	// Initialize database
	if err := initDB(); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()
	
	// Create router
	router := mux.NewRouter()
	
	// Apply middleware
	router.Use(loggingMiddleware)
	router.Use(corsMiddleware)
	
	// Public routes
	router.HandleFunc("/health", healthCheck).Methods("GET")
	router.HandleFunc("/api/public/status/{slug}", rateLimitMiddleware(getPublicStatus)).Methods("GET")
	router.HandleFunc("/ws", handleWebSocket)
	
	// Protected routes (in production, add JWT middleware)
	router.HandleFunc("/api/users", rateLimitMiddleware(createUser)).Methods("POST")
	router.HandleFunc("/api/organizations", rateLimitMiddleware(createOrganization)).Methods("POST")
	router.HandleFunc("/api/services", rateLimitMiddleware(createService)).Methods("POST")
	router.HandleFunc("/api/services/{id}/status", rateLimitMiddleware(updateServiceStatus)).Methods("PUT")
	router.HandleFunc("/api/incidents", rateLimitMiddleware(createIncident)).Methods("POST")
	
	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	
	log.Printf("Server starting on port %s", port)
	log.Printf("WebSocket endpoint available at ws://localhost:%s/ws", port)
	log.Printf("Health check available at http://localhost:%s/health", port)
	log.Fatal(http.ListenAndServe(":"+port, router))
}
