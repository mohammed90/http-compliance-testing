package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	inputDir  = flag.String("input", "rfcs", "directory containing extracted requirements")
	outputDir = flag.String("output", "test-suite/tests", "directory to write generated test cases")
	rfc       = flag.String("rfc", "", "RFC number to process (required)")
	dryRun    = flag.Bool("dry-run", false, "show what would be generated without writing files")
)

// RequirementFile represents a parsed requirement file
type RequirementFile struct {
	FilePath    string
	Section     string
	Anchor      string
	Requirement string
	Text        string
}

// TestCaseTemplate represents a test case template
type TestCaseTemplate struct {
	ID              string                 `json:"id"`
	RFC             string                 `json:"rfc"`
	Section         string                 `json:"section"`
	Anchor          string                 `json:"anchor,omitempty"`
	Requirement     string                 `json:"requirement"`
	Severity        string                 `json:"severity"`
	Description     string                 `json:"description"`
	RequirementText string                 `json:"requirement_text,omitempty"`
	Test            map[string]interface{} `json:"test"`
	References      []map[string]string    `json:"references,omitempty"`
	Tags            []string               `json:"tags,omitempty"`
	Enabled         bool                   `json:"enabled"`
}

// Severity mapping based on RFC 2119
var severityMap = map[string]string{
	"MUST":            "ERROR",
	"MUST NOT":        "ERROR",
	"REQUIRED":        "ERROR",
	"SHALL":           "ERROR",
	"SHALL NOT":       "ERROR",
	"SHOULD":          "WARNING",
	"SHOULD NOT":      "WARNING",
	"RECOMMENDED":     "WARNING",
	"NOT RECOMMENDED": "WARNING",
	"MAY":             "INFO",
	"OPTIONAL":        "INFO",
}

func main() {
	flag.Parse()

	if *rfc == "" {
		log.Fatal("RFC number is required")
	}

	// Find requirement files for the specified RFC
	requirementFiles, err := discoverRequirementFiles(*inputDir, *rfc)
	if err != nil {
		log.Fatalf("Failed to discover requirement files: %v", err)
	}

	log.Printf("Found %d requirement files for RFC %s", len(requirementFiles), *rfc)

	// Generate test case templates
	testCases := generateTestCaseTemplates(requirementFiles)

	if *dryRun {
		fmt.Printf("Would generate %d test cases:\n", len(testCases))
		for _, tc := range testCases {
			fmt.Printf("  %s: %s\n", tc.ID, tc.Description)
		}
		return
	}

	// Write test case files
	for _, tc := range testCases {
		err := writeTestCase(tc, *outputDir)
		if err != nil {
			log.Printf("Failed to write test case %s: %v", tc.ID, err)
		} else {
			log.Printf("Generated test case: %s", tc.ID)
		}
	}

	log.Printf("Generated %d test cases", len(testCases))
}

// discoverRequirementFiles finds all requirement files for the specified RFC
func discoverRequirementFiles(inputDir, rfc string) ([]RequirementFile, error) {
	var files []RequirementFile

	rfcDir := filepath.Join(inputDir, rfc, "text")
	if _, err := os.Stat(rfcDir); os.IsNotExist(err) {
		return nil, fmt.Errorf("RFC directory not found: %s", rfcDir)
	}

	err := filepath.Walk(rfcDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if strings.HasSuffix(path, ".txt") && !info.IsDir() {
			reqFile, err := parseRequirementFile(path)
			if err != nil {
				log.Printf("Failed to parse requirement file %s: %v", path, err)
				return nil // Continue processing other files
			}
			files = append(files, reqFile)
		}
		return nil
	})

	return files, err
}

// parseRequirementFile parses a single requirement text file
func parseRequirementFile(filePath string) (RequirementFile, error) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return RequirementFile{}, err
	}

	// Extract requirement type from filename
	filename := filepath.Base(filePath)
	requirement := strings.TrimSuffix(filename, ".txt")

	// Extract section and anchor from path
	// Path format: rfcs/{rfc}/text/{major}-{anchor}/section-{id}-{anchor}/{requirement}.txt
	pathParts := strings.Split(filePath, "/")
	if len(pathParts) < 3 {
		return RequirementFile{}, fmt.Errorf("invalid file path structure: %s", filePath)
	}

	sectionDirName := pathParts[len(pathParts)-2] // e.g., "section-9.3.2-1-HEAD"

	// Parse section ID from directory name
	sectionRegex := regexp.MustCompile(`^section-([\d.-]+)-(.+)$`)
	matches := sectionRegex.FindStringSubmatch(sectionDirName)
	if len(matches) != 3 {
		return RequirementFile{}, fmt.Errorf("cannot parse section from directory name: %s", sectionDirName)
	}

	sectionID := "section-" + matches[1]
	anchor := matches[2]

	return RequirementFile{
		FilePath:    filePath,
		Section:     sectionID,
		Anchor:      anchor,
		Requirement: requirement,
		Text:        string(content),
	}, nil
}

// generateTestCaseTemplates creates test case templates from requirement files
func generateTestCaseTemplates(files []RequirementFile) []TestCaseTemplate {
	var testCases []TestCaseTemplate

	counter := 1
	for _, file := range files {
		tc := generateTestCaseFromRequirement(file, counter)
		testCases = append(testCases, tc)
		counter++
	}

	return testCases
}

// generateTestCaseFromRequirement creates a test case template from a requirement file
func generateTestCaseFromRequirement(req RequirementFile, counter int) TestCaseTemplate {
	// Generate test ID
	testID := fmt.Sprintf("rfc%s-%s-%s-%03d",
		extractRFCNumber(req.FilePath),
		req.Section,
		strings.ToUpper(req.Anchor),
		counter)

	// Determine test type and scenario based on anchor/content
	testType, scenario, tags := inferTestTypeAndScenario(req)

	// Determine target based on test type and content
	target := determineTarget(testType, req.Text)

	return TestCaseTemplate{
		ID:              testID,
		RFC:             extractRFCNumber(req.FilePath),
		Section:         req.Section,
		Anchor:          req.Anchor,
		Requirement:     req.Requirement,
		Severity:        severityMap[req.Requirement],
		Description:     generateDescription(req),
		RequirementText: strings.TrimSpace(req.Text),
		Test: map[string]interface{}{
			"type":     testType,
			"target":   target,
			"scenario": scenario,
		},
		References: []map[string]string{
			{
				"type":   "rfc",
				"target": extractRFCNumber(req.FilePath),
			},
		},
		Tags:    tags,
		Enabled: true,
	}
}

// determineTarget determines if test should target client, server, or both
func determineTarget(testType, text string) string {
	text = strings.ToLower(text)

	// Client-specific test types
	clientTestTypes := map[string]bool{
		"http_client_behavior": true,
		"http_redirect":        true,
		"http_authentication":  true,
	}

	if clientTestTypes[testType] {
		return "client"
	}

	// Check for client-specific language in text
	if strings.Contains(text, "client must") ||
		strings.Contains(text, "client should") ||
		strings.Contains(text, "user agent") {
		return "client"
	}

	// Check for server-specific language in text
	if strings.Contains(text, "server must") ||
		strings.Contains(text, "server should") ||
		strings.Contains(text, "origin server") {
		return "server"
	}

	// Check for requirements that apply to both
	if strings.Contains(text, "implementation") &&
		(strings.Contains(text, "client") || strings.Contains(text, "server")) {
		return "both"
	}

	// Default to server for traditional HTTP compliance
	return "server"
}

// extractRFCNumber extracts RFC number from file path
func extractRFCNumber(filePath string) string {
	// Look for RFC number in path like rfcs/9110/text/...
	parts := strings.Split(filePath, "/")
	for i, part := range parts {
		if part == "rfcs" && i+1 < len(parts) {
			return parts[i+1]
		}
	}
	return "unknown"
}

// inferTestTypeAndScenario determines the appropriate test type and scenario
func inferTestTypeAndScenario(req RequirementFile) (string, map[string]interface{}, []string) {
	anchor := strings.ToLower(req.Anchor)
	text := strings.ToLower(req.Text)

	var testType string
	var scenario map[string]interface{}
	var tags []string

	// Check for client-specific requirements
	if isClientRequirement(text, anchor) {
		return generateClientTestScenario(req, anchor, text)
	}

	// Determine test type based on anchor and content
	if strings.Contains(anchor, "field-") || strings.Contains(text, "header") {
		testType = "http_header"
		headerName := strings.TrimPrefix(anchor, "field-")
		headerName = strings.ReplaceAll(headerName, "-", "-")

		scenario = map[string]interface{}{
			"header_name": headerName,
			"validation_rules": []map[string]string{
				{
					"rule":              fmt.Sprintf("%s compliance", req.Requirement),
					"expected_behavior": "Server must comply with requirement",
				},
			},
		}
		tags = []string{"headers", headerName}
	} else if isMethodAnchor(anchor) {
		testType = "http_request_response"
		method := strings.ToUpper(anchor)

		scenario = map[string]interface{}{
			"request": map[string]interface{}{
				"method": method,
				"uri":    "/test-resource",
				"headers": map[string]string{
					"Host":       "example.com",
					"User-Agent": "HTTP-Compliance-Tester/1.0",
				},
			},
			"expected_response": generateExpectedResponse(req),
			"validation": map[string]interface{}{
				"response_time_ms": 5000,
			},
		}
		tags = []string{"methods", method}
	} else if strings.Contains(anchor, "status-") || strings.Contains(text, "status code") {
		testType = "http_status"
		scenario = map[string]interface{}{
			"status_validation": map[string]interface{}{
				"requirement": req.Requirement,
				"context":     req.Anchor,
			},
		}
		tags = []string{"status-codes"}
	} else {
		// Default to generic HTTP test
		testType = "http_request_response"
		scenario = map[string]interface{}{
			"request": map[string]interface{}{
				"method": "GET",
				"uri":    "/test-resource",
			},
			"validation": map[string]interface{}{
				"custom_rule": req.Requirement,
			},
		}
		tags = []string{"generic", req.Anchor}
	}

	return testType, scenario, tags
}

// isClientRequirement determines if a requirement is client-focused
func isClientRequirement(text, anchor string) bool {
	clientKeywords := []string{
		"client must", "client should", "client may",
		"user agent", "redirect", "authentication",
		"follow", "retry", "cache", "proxy",
		"authorization header", "host header",
		"request header", "client behavior",
	}

	for _, keyword := range clientKeywords {
		if strings.Contains(text, keyword) {
			return true
		}
	}

	// Check anchor for client-specific sections
	if strings.Contains(anchor, "redirect") ||
		strings.Contains(anchor, "auth") ||
		strings.Contains(anchor, "proxy") ||
		strings.Contains(anchor, "cache") {
		return true
	}

	return false
}

// generateClientTestScenario creates client-specific test scenarios
func generateClientTestScenario(req RequirementFile, anchor, text string) (string, map[string]interface{}, []string) {
	var testType string
	var scenario map[string]interface{}
	var tags []string

	// Determine client test type based on content
	if strings.Contains(text, "redirect") || strings.Contains(anchor, "redirect") {
		testType = "http_redirect"
		scenario = map[string]interface{}{
			"redirect_chain": []map[string]interface{}{
				{
					"status_code": 302,
					"location":    "/redirected",
					"headers": map[string]string{
						"Cache-Control": "no-cache",
					},
				},
			},
			"expected_behavior": map[string]interface{}{
				"follows_redirects": determineRedirectBehavior(req.Requirement),
				"max_hops":          5,
				"preserves_method":  false,
			},
		}
		tags = []string{"client", "redirects", "3xx"}

	} else if strings.Contains(text, "authentication") || strings.Contains(text, "authorization") {
		testType = "http_authentication"
		authScheme := "basic"
		if strings.Contains(text, "digest") {
			authScheme = "digest"
		} else if strings.Contains(text, "bearer") {
			authScheme = "bearer"
		}

		scenario = map[string]interface{}{
			"auth_scheme": authScheme,
			"challenge_response": map[string]interface{}{
				"status_code":      401,
				"www_authenticate": fmt.Sprintf("%s realm=\"test-realm\"", strings.Title(authScheme)),
				"realm":            "test-realm",
			},
			"credentials": map[string]interface{}{
				"username": "testuser",
				"password": "testpass",
			},
			"expected_auth_header": generateExpectedAuthHeader(authScheme),
		}
		tags = []string{"client", "authentication", authScheme}

	} else if strings.Contains(text, "host header") || strings.Contains(anchor, "host") {
		testType = "http_client_behavior"
		scenario = map[string]interface{}{
			"behavior_type": "header_handling",
			"mock_responses": []map[string]interface{}{
				{
					"status_code": 200,
					"headers": map[string]string{
						"Content-Type": "text/plain",
					},
					"body": "OK",
				},
			},
			"expected_client_requests": []map[string]interface{}{
				{
					"method": "GET",
					"required_headers": map[string]string{
						"Host": "*",
					},
				},
			},
			"validation_criteria": map[string]interface{}{
				"follows_redirects": false,
			},
		}
		tags = []string{"client", "headers", "host", "http11"}

	} else {
		// Default client behavior test
		testType = "http_client_behavior"
		scenario = map[string]interface{}{
			"behavior_type": "header_handling",
			"mock_responses": []map[string]interface{}{
				{
					"status_code": 200,
					"headers": map[string]string{
						"Content-Type": "text/plain",
					},
					"body": "Response",
				},
			},
			"expected_client_requests": []map[string]interface{}{
				{
					"method": "GET",
				},
			},
		}
		tags = []string{"client", "behavior", anchor}
	}

	return testType, scenario, tags
}

// determineRedirectBehavior determines expected redirect behavior based on requirement
func determineRedirectBehavior(requirement string) bool {
	// MUST/SHOULD requirements typically mean client should follow redirects
	switch requirement {
	case "MUST", "SHOULD", "REQUIRED", "RECOMMENDED":
		return true
	default:
		return false
	}
}

// generateExpectedAuthHeader creates expected authorization header value
func generateExpectedAuthHeader(scheme string) string {
	switch scheme {
	case "basic":
		return "Basic dGVzdHVzZXI6dGVzdHBhc3M=" // base64 of "testuser:testpass"
	case "bearer":
		return "Bearer test-token"
	default:
		return fmt.Sprintf("%s test-credentials", strings.Title(scheme))
	}
}

// isMethodAnchor checks if anchor represents an HTTP method
func isMethodAnchor(anchor string) bool {
	methods := []string{"get", "post", "put", "delete", "head", "options", "trace", "connect", "patch"}
	for _, method := range methods {
		if anchor == method {
			return true
		}
	}
	return false
}

// generateExpectedResponse creates expected response based on requirement
func generateExpectedResponse(req RequirementFile) map[string]interface{} {
	response := make(map[string]interface{})

	// Set default status range
	response["status_range"] = []int{200, 299}

	// Add specific constraints based on requirement
	switch req.Requirement {
	case "MUST NOT":
		if strings.Contains(strings.ToLower(req.Text), "content") ||
			strings.Contains(strings.ToLower(req.Text), "body") {
			response["body_constraints"] = map[string]interface{}{
				"must_be_empty": true,
			}
		}
	case "MUST":
		if strings.Contains(strings.ToLower(req.Text), "100") &&
			strings.Contains(strings.ToLower(req.Text), "continue") {
			response["status_range"] = []int{100, 100}
			response["validation_alternative"] = map[string]interface{}{
				"status_range": []int{400, 599},
				"description":  "Final status if determinable without reading content",
			}
		}
	}

	return response
}

// generateDescription creates a human-readable test description
func generateDescription(req RequirementFile) string {
	requirement := strings.ToLower(req.Requirement)
	anchor := strings.ReplaceAll(req.Anchor, "-", " ")

	// Simple title case implementation
	words := strings.Fields(anchor)
	for i, word := range words {
		if len(word) > 0 {
			words[i] = strings.ToUpper(string(word[0])) + strings.ToLower(word[1:])
		}
	}
	titleAnchor := strings.Join(words, " ")

	return fmt.Sprintf("%s %s %s compliance",
		titleAnchor,
		requirement,
		"HTTP")
}

// writeTestCase writes a test case to the appropriate file
func writeTestCase(tc TestCaseTemplate, outputDir string) error {
	// Create directory structure: outputDir/rfc{num}/{category}/{anchor}/
	category := inferCategory(tc.Anchor)
	dir := filepath.Join(outputDir, fmt.Sprintf("rfc%s", tc.RFC), category, tc.Anchor)

	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	filename := fmt.Sprintf("%s.json", tc.ID)
	filePath := filepath.Join(dir, filename)

	data, err := json.MarshalIndent(tc, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filePath, data, 0o644)
}

// inferCategory determines the test category from anchor
func inferCategory(anchor string) string {
	if strings.Contains(anchor, "field-") {
		return "headers"
	}
	if isMethodAnchor(anchor) {
		return "methods"
	}
	if strings.Contains(anchor, "status") {
		return "status-codes"
	}
	return "general"
}
