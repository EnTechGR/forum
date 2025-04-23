package utils_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"platform.zone01.gr/git/ychaniot/forum/api/utils"
)

// TestCSRFTokenGeneration and other existing tests remain unchanged...

// TestCSRFProtectionScenarios tests various CSRF protection scenarios
func TestCSRFProtectionScenarios(t *testing.T) {
	// Test handler function that simulates our middleware
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Skip CSRF validation for GET requests
		if r.Method == "GET" {
			w.Write([]byte("Success"))
			return
		}

		// Get token from request
		providedToken := utils.GetCSRFToken(r)
		// Get token from cookie
		expectedToken, err := utils.GetCSRFCookie(r)

		// Validate token
		if err != nil || !utils.ValidateCSRFToken(providedToken, expectedToken) {
			http.Error(w, "CSRF token validation failed", http.StatusForbidden)
			return
		}

		w.Write([]byte("Success"))
	})

	// Test scenarios
	scenarios := []struct {
		name           string
		method         string
		setupRequest   func(*http.Request)
		expectedStatus int
	}{
		{
			name:   "GET request bypasses CSRF",
			method: "GET",
			setupRequest: func(r *http.Request) {
				// No setup needed for GET
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:   "POST with valid token succeeds",
			method: "POST",
			setupRequest: func(r *http.Request) {
				token := "valid-token"
				r.AddCookie(&http.Cookie{
					Name:  utils.CSRFCookieName,
					Value: token,
				})
				r.Header.Set(utils.CSRFHeaderName, token)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:   "POST with missing token fails",
			method: "POST",
			setupRequest: func(r *http.Request) {
				r.AddCookie(&http.Cookie{
					Name:  utils.CSRFCookieName,
					Value: "token-in-cookie",
				})
				// No token in header
			},
			expectedStatus: http.StatusForbidden,
		},
		{
			name:   "POST with mismatched token fails",
			method: "POST",
			setupRequest: func(r *http.Request) {
				r.AddCookie(&http.Cookie{
					Name:  utils.CSRFCookieName,
					Value: "token-in-cookie",
				})
				r.Header.Set(utils.CSRFHeaderName, "different-token")
			},
			expectedStatus: http.StatusForbidden,
		},
		{
			name:   "POST with token in form succeeds",
			method: "POST",
			setupRequest: func(r *http.Request) {
				token := "form-token"
				r.AddCookie(&http.Cookie{
					Name:  utils.CSRFCookieName,
					Value: token,
				})
			},
			expectedStatus: http.StatusOK,
		},
	}

	for _, scenario := range scenarios {
		t.Run(scenario.name, func(t *testing.T) {
			// Create test request
			var req *http.Request

			if scenario.name == "POST with token in form succeeds" {
				// Special case for form submission
				formValues := "csrf_token=form-token"
				req = httptest.NewRequest(scenario.method, "/", strings.NewReader(formValues))
				req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
				// Parse the form manually since we're not using a real server
				req.ParseForm()
			} else {
				req = httptest.NewRequest(scenario.method, "/", nil)
			}

			// Setup the request according to scenario
			scenario.setupRequest(req)

			// Create a response recorder
			rr := httptest.NewRecorder()

			// Call the handler
			handler.ServeHTTP(rr, req)

			// Check status code
			if rr.Code != scenario.expectedStatus {
				t.Errorf("Expected status %d, got %d", scenario.expectedStatus, rr.Code)
			}
		})
	}
}

// TestCSRFTokenAcrossRequests tests token consistency across requests
func TestCSRFTokenAcrossRequests(t *testing.T) {
	// Create a test server with session handling
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/get-token" {
			// Generate and set token
			token := "test-csrf-token-123"
			utils.SetCSRFCookie(w, r, token)
			w.Write([]byte(token))
		} else if r.URL.Path == "/verify-token" {
			// For GET requests, bypass CSRF check
			if r.Method == "GET" {
				w.Write([]byte("valid"))
				return
			}

			// Verify token from previous request
			providedToken := utils.GetCSRFToken(r)
			expectedToken, err := utils.GetCSRFCookie(r)

			if err == nil && utils.ValidateCSRFToken(providedToken, expectedToken) {
				w.Write([]byte("valid"))
			} else {
				http.Error(w, "invalid", http.StatusForbidden)
			}
		}
	}))
	defer ts.Close()

	// Create client that preserves cookies
	client := &http.Client{
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	// Get token
	resp, err := client.Get(ts.URL + "/get-token")
	if err != nil {
		t.Fatalf("Failed to get token: %v", err)
	}

	// Read token fully
	tokenBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("Failed to read token: %v", err)
	}
	token := string(tokenBytes)
	resp.Body.Close()

	// Get cookies from the response
	cookies := resp.Cookies()
	var csrfCookie *http.Cookie
	for _, cookie := range cookies {
		if cookie.Name == utils.CSRFCookieName {
			csrfCookie = cookie
			break
		}
	}

	if csrfCookie == nil {
		t.Fatal("CSRF cookie not found in response")
	}

	// Create GET request first to verify the server is working correctly
	resp, err = client.Get(ts.URL + "/verify-token")
	if err != nil {
		t.Fatalf("Failed to make GET request: %v", err)
	}
	resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200 for GET request, got %d", resp.StatusCode)
	}

	// Create POST request with token
	req, _ := http.NewRequest("POST", ts.URL+"/verify-token", nil)
	req.Header.Set(utils.CSRFHeaderName, token)

	// Add the cookie manually
	req.AddCookie(csrfCookie)

	// Send request
	resp, err = client.Do(req)
	if err != nil {
		t.Fatalf("Failed to verify token: %v", err)
	}
	defer resp.Body.Close()

	// Check response
	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}
}
