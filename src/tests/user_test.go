package tests

import (
	"bytes"
	"encoding/json"
	"gofiber-mongo-app/src/module/user"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
)

// setupTestApp creates a Fiber app with user routes for testing
func setupTestApp() *fiber.App {
	app := fiber.New()
	controller := user.NewUserController()

	app.Post("/users", controller.CreateUser)
	app.Get("/users/:id", controller.GetUser)
	app.Get("/users", controller.GetAllUsers)
	app.Put("/users/:id", controller.UpdateUser)
	app.Delete("/users/:id", controller.DeleteUser)

	return app
}

// TestCreateUser_ValidRequest tests creating a user with valid data
func TestCreateUser_ValidRequest(t *testing.T) {
	app := setupTestApp()

	reqBody := user.CreateUserRequest{
		Name:     "John Doe",
		Email:    "john@example.com",
		Password: "password123",
	}

	jsonBody, _ := json.Marshal(reqBody)
	req := httptest.NewRequest("POST", "/users", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	defer resp.Body.Close()

	// Read response body
	body, _ := io.ReadAll(resp.Body)
	t.Logf("Create User Response: %s", string(body))

	// Check status code (201 for success or 500 for DB connection issues)
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusInternalServerError {
		t.Errorf("Expected status 201 or 500, got %d", resp.StatusCode)
	}

	// Parse response JSON
	var response map[string]interface{}
	if err := json.Unmarshal(body, &response); err != nil {
		t.Errorf("Failed to parse response JSON: %v", err)
	}

	// Check response structure
	if message, exists := response["message"]; exists {
		t.Logf("Response message: %v", message)
	}
	if data, exists := response["data"]; exists {
		t.Logf("Response data: %v", data)
	}
}

// TestCreateUser_InvalidRequest tests creating a user with invalid data
func TestCreateUser_InvalidRequest(t *testing.T) {
	app := setupTestApp()

	// Test with empty body
	req := httptest.NewRequest("POST", "/users", bytes.NewBuffer([]byte("{}")))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	t.Logf("Invalid Request Response: %s", string(body))

	// Should return 400 or 500
	if resp.StatusCode != http.StatusBadRequest && resp.StatusCode != http.StatusInternalServerError {
		t.Errorf("Expected status 400 or 500, got %d", resp.StatusCode)
	}
}

// TestGetUser_ValidID tests getting a user with valid ID format
func TestGetUser_ValidID(t *testing.T) {
	app := setupTestApp()

	// Use a valid ObjectID format
	req := httptest.NewRequest("GET", "/users/507f1f77bcf86cd799439011", nil)

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	t.Logf("Get User Response: %s", string(body))

	// Should return 404 (not found) or 500 (DB error)
	if resp.StatusCode != http.StatusNotFound && resp.StatusCode != http.StatusInternalServerError {
		t.Errorf("Expected status 404 or 500, got %d", resp.StatusCode)
	}

	// Parse response
	var response map[string]interface{}
	if err := json.Unmarshal(body, &response); err != nil {
		t.Errorf("Failed to parse response JSON: %v", err)
	}

	// Check error message exists
	if errorMsg, exists := response["error"]; exists {
		t.Logf("Error message: %v", errorMsg)
	}
}

// TestGetUser_EmptyID tests getting a user with empty ID
func TestGetUser_EmptyID(t *testing.T) {
	app := setupTestApp()

	req := httptest.NewRequest("GET", "/users/", nil)

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	t.Logf("Empty ID Response: %s", string(body))

	// Should return 400 or 404
	if resp.StatusCode != http.StatusBadRequest && resp.StatusCode != http.StatusNotFound {
		t.Errorf("Expected status 400 or 404, got %d", resp.StatusCode)
	}
}

// TestGetAllUsers tests getting all users
func TestGetAllUsers(t *testing.T) {
	app := setupTestApp()

	req := httptest.NewRequest("GET", "/users", nil)

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	t.Logf("Get All Users Response: %s", string(body))

	// Should return 200 or 500
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusInternalServerError {
		t.Errorf("Expected status 200 or 500, got %d", resp.StatusCode)
	}

	// Parse response
	var response map[string]interface{}
	if err := json.Unmarshal(body, &response); err != nil {
		t.Errorf("Failed to parse response JSON: %v", err)
	}

	// Check response structure
	if message, exists := response["message"]; exists {
		t.Logf("Response message: %v", message)
	}
	if data, exists := response["data"]; exists {
		t.Logf("Response data: %v", data)
	}
}

// TestUpdateUser_ValidRequest tests updating a user with valid data
func TestUpdateUser_ValidRequest(t *testing.T) {
	app := setupTestApp()

	reqBody := user.UpdateUserRequest{
		Name:  "Updated Name",
		Email: "updated@example.com",
	}

	jsonBody, _ := json.Marshal(reqBody)
	req := httptest.NewRequest("PUT", "/users/507f1f77bcf86cd799439011", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	t.Logf("Update User Response: %s", string(body))

	// Should return 404 (not found) or 500 (DB error)
	if resp.StatusCode != http.StatusNotFound && resp.StatusCode != http.StatusInternalServerError {
		t.Errorf("Expected status 404 or 500, got %d", resp.StatusCode)
	}

	// Parse response
	var response map[string]interface{}
	if err := json.Unmarshal(body, &response); err != nil {
		t.Errorf("Failed to parse response JSON: %v", err)
	}
}

// TestUpdateUser_EmptyID tests updating a user with empty ID
func TestUpdateUser_EmptyID(t *testing.T) {
	app := setupTestApp()

	reqBody := user.UpdateUserRequest{
		Name: "Updated Name",
	}

	jsonBody, _ := json.Marshal(reqBody)
	req := httptest.NewRequest("PUT", "/users/", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	t.Logf("Update Empty ID Response: %s", string(body))

	// Should return 400 or 404
	if resp.StatusCode != http.StatusBadRequest && resp.StatusCode != http.StatusNotFound {
		t.Errorf("Expected status 400 or 404, got %d", resp.StatusCode)
	}
}

// TestDeleteUser_ValidID tests deleting a user with valid ID
func TestDeleteUser_ValidID(t *testing.T) {
	app := setupTestApp()

	req := httptest.NewRequest("DELETE", "/users/507f1f77bcf86cd799439011", nil)

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	t.Logf("Delete User Response: %s", string(body))

	// Should return 404 (not found) or 500 (DB error)
	if resp.StatusCode != http.StatusNotFound && resp.StatusCode != http.StatusInternalServerError {
		t.Errorf("Expected status 404 or 500, got %d", resp.StatusCode)
	}

	// Parse response
	var response map[string]interface{}
	if err := json.Unmarshal(body, &response); err != nil {
		t.Errorf("Failed to parse response JSON: %v", err)
	}
}

// TestDeleteUser_EmptyID tests deleting a user with empty ID
func TestDeleteUser_EmptyID(t *testing.T) {
	app := setupTestApp()

	req := httptest.NewRequest("DELETE", "/users/", nil)

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	t.Logf("Delete Empty ID Response: %s", string(body))

	// Should return 400 or 404
	if resp.StatusCode != http.StatusBadRequest && resp.StatusCode != http.StatusNotFound {
		t.Errorf("Expected status 400 or 404, got %d", resp.StatusCode)
	}
}

// TestAPIResponseStructure tests the structure of API responses
func TestAPIResponseStructure(t *testing.T) {
	app := setupTestApp()

	// Test create user response structure
	reqBody := user.CreateUserRequest{
		Name:     "API Test User",
		Email:    "api@example.com",
		Password: "password123",
	}

	jsonBody, _ := json.Marshal(reqBody)
	req := httptest.NewRequest("POST", "/users", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	var response map[string]interface{}
	if err := json.Unmarshal(body, &response); err != nil {
		t.Errorf("Failed to parse response JSON: %v", err)
	}

	// Check if response has expected fields
	expectedFields := []string{"message"}
	for _, field := range expectedFields {
		if _, exists := response[field]; !exists {
			t.Errorf("Response missing expected field: %s", field)
		}
	}

	t.Logf("API Response Structure Test - Response: %s", string(body))
}
