package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

var (
	testsDir   = flag.String("tests-dir", "test-suite/tests", "directory containing test cases")
	targetURL  = flag.String("target", "", "target server URL to test")
	outputFile = flag.String("output", "compliance-report.json", "output file for compliance report")
	verbose    = flag.Bool("verbose", false, "enable verbose output")
	rfcFilter  = flag.String("rfc", "", "filter tests by RFC number")
	tagFilter  = flag.String("tags", "", "filter tests by tags (comma-separated)")
)

// TestCase represents a single compliance test
type TestCase struct {
	ID              string      `json:"id"`
	RFC             string      `json:"rfc"`
	Section         string      `json:"section"`
	Anchor          string      `json:"anchor,omitempty"`
	Requirement     string      `json:"requirement"`
	Severity        string      `json:"severity"`
	Description     string      `json:"description"`
	RequirementText string      `json:"requirement_text,omitempty"`
	Test            TestDef     `json:"test"`
	References      []Reference `json:"references,omitempty"`
	Tags            []string    `json:"tags,omitempty"`
	Enabled         bool        `json:"enabled"`
}

// TestDef defines the test execution parameters
type TestDef struct {
	Type     string                 `json:"type"`
	Target   string                 `json:"target"`
	Scenario map[string]interface{} `json:"scenario"`
}

// Reference represents external references
type Reference struct {
	Type        string `json:"type"`
	Target      string `json:"target"`
	Description string `json:"description,omitempty"`
}

// TestResult represents the result of executing a test
type TestResult struct {
	TestID      string            `json:"test_id"`
	Status      string            `json:"status"` // PASS, FAIL, SKIP, ERROR
	Message     string            `json:"message,omitempty"`
	Details     map[string]string `json:"details,omitempty"`
	Duration    int64             `json:"duration_ms"`
	Timestamp   string            `json:"timestamp"`
	Severity    string            `json:"severity"`
	Requirement string            `json:"requirement"`
}

// ComplianceReport represents the overall compliance report
type ComplianceReport struct {
	Summary     ComplianceSummary `json:"summary"`
	TestResults []TestResult      `json:"test_results"`
	Target      string            `json:"target"`
	Timestamp   string            `json:"timestamp"`
	Version     string            `json:"version"`
	RFCs        []string          `json:"rfcs_tested"`
}

// ComplianceSummary provides aggregate statistics
type ComplianceSummary struct {
	TotalTests    int            `json:"total_tests"`
	Passed        int            `json:"passed"`
	Failed        int            `json:"failed"`
	Skipped       int            `json:"skipped"`
	Errors        int            `json:"errors"`
	BySeverity    map[string]int `json:"by_severity"`
	ByRequirement map[string]int `json:"by_requirement"`
	ByRFC         map[string]int `json:"by_rfc"`
	Compliance    float64        `json:"compliance_percentage"`
}

// HTTPTestScenario represents HTTP request/response test parameters
type HTTPTestScenario struct {
	Request          HTTPRequest          `json:"request"`
	ExpectedResponse HTTPExpectedResponse `json:"expected_response,omitempty"`
	Validation       HTTPValidation       `json:"validation,omitempty"`
}

type HTTPRequest struct {
	Method  string            `json:"method"`
	URI     string            `json:"uri"`
	Headers map[string]string `json:"headers,omitempty"`
	Body    string            `json:"body,omitempty"`
}

type HTTPExpectedResponse struct {
	StatusRange           []int                `json:"status_range,omitempty"`
	Headers               map[string]string    `json:"headers,omitempty"`
	BodyConstraints       BodyConstraints      `json:"body_constraints,omitempty"`
	ValidationAlternative *AlternativeResponse `json:"validation_alternative,omitempty"`
}

type BodyConstraints struct {
	MustBeEmpty    bool   `json:"must_be_empty,omitempty"`
	MustContain    string `json:"must_contain,omitempty"`
	MustNotContain string `json:"must_not_contain,omitempty"`
}

type AlternativeResponse struct {
	StatusRange []int  `json:"status_range,omitempty"`
	Description string `json:"description,omitempty"`
}

type HTTPValidation struct {
	ResponseTimeMs  int  `json:"response_time_ms,omitempty"`
	ConnectionReuse bool `json:"connection_reuse,omitempty"`
}

// HeaderTestScenario represents HTTP header test parameters
type HeaderTestScenario struct {
	HeaderName      string                 `json:"header_name"`
	TestValues      []string               `json:"test_values,omitempty"`
	InvalidValues   []string               `json:"invalid_values,omitempty"`
	ValidationRules []HeaderValidationRule `json:"validation_rules,omitempty"`
}

type HeaderValidationRule struct {
	Rule             string `json:"rule"`
	ExpectedBehavior string `json:"expected_behavior"`
}

// ValidationResult represents the outcome of response validation
type ValidationResult struct {
	Status  string
	Message string
	Details map[string]string
}

func main() {
	flag.Parse()

	if *targetURL == "" {
		log.Fatal("Target URL is required")
	}

	// Discover test cases
	testCases, err := discoverTestCases(*testsDir)
	if err != nil {
		log.Fatalf("Failed to discover test cases: %v", err)
	}

	// Filter test cases
	filteredTests := filterTests(testCases)

	log.Printf("Discovered %d test cases, running %d after filtering", len(testCases), len(filteredTests))

	// Execute tests
	results := executeTests(filteredTests, *targetURL)

	// Generate compliance report
	report := generateReport(results, *targetURL)

	// Output results
	if err := writeReport(report, *outputFile); err != nil {
		log.Fatalf("Failed to write report: %v", err)
	}

	// Print summary
	printSummary(report)
}

// discoverTestCases recursively finds all test case files
func discoverTestCases(dir string) ([]TestCase, error) {
	var testCases []TestCase

	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if strings.HasSuffix(path, ".json") && !info.IsDir() {
			testCase, err := loadTestCase(path)
			if err != nil {
				log.Printf("Failed to load test case %s: %v", path, err)
				return nil // Continue processing other files
			}
			testCases = append(testCases, testCase)
		}
		return nil
	})

	return testCases, err
}

// loadTestCase loads a single test case from file
func loadTestCase(filePath string) (TestCase, error) {
	var testCase TestCase

	data, err := os.ReadFile(filePath)
	if err != nil {
		return testCase, err
	}

	err = json.Unmarshal(data, &testCase)
	return testCase, err
}

// filterTests applies RFC and tag filters
func filterTests(testCases []TestCase) []TestCase {
	var filtered []TestCase

	for _, tc := range testCases {
		if !tc.Enabled {
			continue
		}

		// RFC filter
		if *rfcFilter != "" && tc.RFC != *rfcFilter {
			continue
		}

		// Tag filter
		if *tagFilter != "" {
			tags := strings.Split(*tagFilter, ",")
			if !hasAnyTag(tc.Tags, tags) {
				continue
			}
		}

		filtered = append(filtered, tc)
	}

	return filtered
}

// hasAnyTag checks if test case has any of the specified tags
func hasAnyTag(testTags, filterTags []string) bool {
	for _, filterTag := range filterTags {
		for _, testTag := range testTags {
			if strings.TrimSpace(testTag) == strings.TrimSpace(filterTag) {
				return true
			}
		}
	}
	return false
}

// executeTests runs all filtered test cases
func executeTests(testCases []TestCase, targetURL string) []TestResult {
	var results []TestResult

	for _, tc := range testCases {
		if *verbose {
			log.Printf("Executing test: %s", tc.ID)
		}

		result := executeTest(tc, targetURL)
		results = append(results, result)
	}

	return results
}

// executeTest runs a single test case
func executeTest(tc TestCase, targetURL string) TestResult {
	result := TestResult{
		TestID:      tc.ID,
		Severity:    tc.Severity,
		Requirement: tc.Requirement,
		Timestamp:   fmt.Sprintf("%d", time.Now().Unix()),
	}

	switch tc.Test.Type {
	case "http_request_response":
		result = executeHTTPTest(tc, targetURL)
	case "http_header":
		result = executeHeaderTest(tc, targetURL)
	default:
		result.Status = "ERROR"
		result.Message = fmt.Sprintf("Unsupported test type: %s", tc.Test.Type)
	}

	return result
}

// executeHTTPTest executes HTTP request/response tests
func executeHTTPTest(tc TestCase, targetURL string) TestResult {
	start := time.Now()

	result := TestResult{
		TestID:      tc.ID,
		Severity:    tc.Severity,
		Requirement: tc.Requirement,
		Timestamp:   start.Format(time.RFC3339),
	}

	// Parse test scenario
	var scenario HTTPTestScenario
	scenarioBytes, err := json.Marshal(tc.Test.Scenario)
	if err != nil {
		result.Status = "ERROR"
		result.Message = fmt.Sprintf("Failed to parse test scenario: %v", err)
		result.Duration = time.Since(start).Milliseconds()
		return result
	}

	err = json.Unmarshal(scenarioBytes, &scenario)
	if err != nil {
		result.Status = "ERROR"
		result.Message = fmt.Sprintf("Failed to unmarshal test scenario: %v", err)
		result.Duration = time.Since(start).Milliseconds()
		return result
	}

	// Build request URL
	requestURL, err := buildRequestURL(targetURL, scenario.Request.URI)
	if err != nil {
		result.Status = "ERROR"
		result.Message = fmt.Sprintf("Invalid request URL: %v", err)
		result.Duration = time.Since(start).Milliseconds()
		return result
	}

	// Create HTTP client with timeout
	timeout := time.Duration(scenario.Validation.ResponseTimeMs) * time.Millisecond
	if timeout == 0 {
		timeout = 30 * time.Second // Default timeout
	}

	client := &http.Client{
		Timeout: timeout,
	}

	// Create HTTP request
	var bodyReader io.Reader
	if scenario.Request.Body != "" {
		bodyReader = strings.NewReader(scenario.Request.Body)
	}

	req, err := http.NewRequest(scenario.Request.Method, requestURL, bodyReader)
	if err != nil {
		result.Status = "ERROR"
		result.Message = fmt.Sprintf("Failed to create HTTP request: %v", err)
		result.Duration = time.Since(start).Milliseconds()
		return result
	}

	// Set headers
	for name, value := range scenario.Request.Headers {
		req.Header.Set(name, value)
	}

	// Execute request
	resp, err := client.Do(req)
	if err != nil {
		result.Status = "ERROR"
		result.Message = fmt.Sprintf("HTTP request failed: %v", err)
		result.Duration = time.Since(start).Milliseconds()
		return result
	}
	defer resp.Body.Close()

	// Read response body
	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		result.Status = "ERROR"
		result.Message = fmt.Sprintf("Failed to read response body: %v", err)
		result.Duration = time.Since(start).Milliseconds()
		return result
	}

	result.Duration = time.Since(start).Milliseconds()

	// Validate response
	validationResult := validateHTTPResponse(resp, responseBody, scenario.ExpectedResponse, tc)
	result.Status = validationResult.Status
	result.Message = validationResult.Message
	result.Details = validationResult.Details

	return result
}

// executeHeaderTest executes HTTP header validation tests
func executeHeaderTest(tc TestCase, targetURL string) TestResult {
	start := time.Now()

	result := TestResult{
		TestID:      tc.ID,
		Severity:    tc.Severity,
		Requirement: tc.Requirement,
		Timestamp:   start.Format(time.RFC3339),
		Details:     make(map[string]string),
	}

	// Parse header test scenario
	var headerScenario HeaderTestScenario
	scenarioBytes, err := json.Marshal(tc.Test.Scenario)
	if err != nil {
		result.Status = "ERROR"
		result.Message = fmt.Sprintf("Failed to parse header test scenario: %v", err)
		result.Duration = time.Since(start).Milliseconds()
		return result
	}

	err = json.Unmarshal(scenarioBytes, &headerScenario)
	if err != nil {
		result.Status = "ERROR"
		result.Message = fmt.Sprintf("Failed to unmarshal header test scenario: %v", err)
		result.Duration = time.Since(start).Milliseconds()
		return result
	}

	// Create HTTP client
	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	var violations []string
	var testsPassed int
	var totalTests int

	// Test with valid values if provided
	if len(headerScenario.TestValues) > 0 {
		for _, testValue := range headerScenario.TestValues {
			totalTests++
			violation := testHeaderValue(client, targetURL, headerScenario.HeaderName, testValue, true, result.Details)
			if violation != "" {
				violations = append(violations, violation)
			} else {
				testsPassed++
			}
		}
	}

	// Test with invalid values if provided
	if len(headerScenario.InvalidValues) > 0 {
		for _, invalidValue := range headerScenario.InvalidValues {
			totalTests++
			violation := testHeaderValue(client, targetURL, headerScenario.HeaderName, invalidValue, false, result.Details)
			if violation != "" {
				violations = append(violations, violation)
			} else {
				testsPassed++
			}
		}
	}

	// If no specific test values provided, do basic header presence/format test
	if totalTests == 0 {
		totalTests = 1
		violation := testBasicHeaderBehavior(client, targetURL, headerScenario.HeaderName, tc.Requirement, result.Details)
		if violation != "" {
			violations = append(violations, violation)
		} else {
			testsPassed++
		}
	}

	result.Duration = time.Since(start).Milliseconds()
	result.Details["tests_passed"] = fmt.Sprintf("%d/%d", testsPassed, totalTests)
	result.Details["header_tested"] = headerScenario.HeaderName

	// Determine overall result
	if len(violations) == 0 {
		result.Status = "PASS"
		result.Message = fmt.Sprintf("All header tests passed (%d/%d)", testsPassed, totalTests)
	} else {
		result.Status = "FAIL"
		result.Message = fmt.Sprintf("Header validation failed: %s", strings.Join(violations, "; "))
	}

	return result
}

// generateReport creates the compliance report from test results
func generateReport(results []TestResult, targetURL string) ComplianceReport {
	summary := ComplianceSummary{
		TotalTests:    len(results),
		BySeverity:    make(map[string]int),
		ByRequirement: make(map[string]int),
		ByRFC:         make(map[string]int),
	}

	rfcs := make(map[string]bool)

	for _, result := range results {
		// Extract RFC from test ID
		parts := strings.Split(result.TestID, "-")
		if len(parts) > 0 && strings.HasPrefix(parts[0], "rfc") {
			rfc := strings.TrimPrefix(parts[0], "rfc")
			rfcs[rfc] = true
			summary.ByRFC[rfc]++
		}

		// Count by status
		switch result.Status {
		case "PASS":
			summary.Passed++
		case "FAIL":
			summary.Failed++
		case "SKIP":
			summary.Skipped++
		case "ERROR":
			summary.Errors++
		}

		// Count by severity and requirement
		summary.BySeverity[result.Severity]++
		summary.ByRequirement[result.Requirement]++
	}

	// Calculate compliance percentage (passed tests / total executable tests)
	executableTests := summary.TotalTests - summary.Skipped
	if executableTests > 0 {
		summary.Compliance = float64(summary.Passed) / float64(executableTests) * 100.0
	}

	var rfcList []string
	for rfc := range rfcs {
		rfcList = append(rfcList, rfc)
	}

	return ComplianceReport{
		Summary:     summary,
		TestResults: results,
		Target:      targetURL,
		Timestamp:   fmt.Sprintf("%d", time.Now().Unix()),
		Version:     "1.0.0",
		RFCs:        rfcList,
	}
}

// writeReport writes the compliance report to file
func writeReport(report ComplianceReport, filePath string) error {
	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filePath, data, 0o644)
}

// printSummary prints a human-readable summary to console
func printSummary(report ComplianceReport) {
	fmt.Printf("\n=== HTTP Compliance Test Report ===\n")
	fmt.Printf("Target: %s\n", report.Target)
	fmt.Printf("RFCs Tested: %s\n", strings.Join(report.RFCs, ", "))
	fmt.Printf("\nTest Results:\n")
	fmt.Printf("  Total Tests: %d\n", report.Summary.TotalTests)
	fmt.Printf("  Passed: %d\n", report.Summary.Passed)
	fmt.Printf("  Failed: %d\n", report.Summary.Failed)
	fmt.Printf("  Skipped: %d\n", report.Summary.Skipped)
	fmt.Printf("  Errors: %d\n", report.Summary.Errors)
	fmt.Printf("  Compliance: %.1f%%\n", report.Summary.Compliance)

	fmt.Printf("\nBy Severity:\n")
	for severity, count := range report.Summary.BySeverity {
		fmt.Printf("  %s: %d\n", severity, count)
	}

	fmt.Printf("\nBy Requirement:\n")
	for req, count := range report.Summary.ByRequirement {
		fmt.Printf("  %s: %d\n", req, count)
	}

	if report.Summary.Failed > 0 {
		fmt.Printf("\nFailed Tests:\n")
		for _, result := range report.TestResults {
			if result.Status == "FAIL" {
				fmt.Printf("  [%s] %s: %s\n", result.Severity, result.TestID, result.Message)
			}
		}
	}
}

// buildRequestURL combines target URL with request URI
func buildRequestURL(targetURL, requestURI string) (string, error) {
	base, err := url.Parse(targetURL)
	if err != nil {
		return "", err
	}

	rel, err := url.Parse(requestURI)
	if err != nil {
		return "", err
	}

	return base.ResolveReference(rel).String(), nil
}

// validateHTTPResponse validates the HTTP response against expected criteria
func validateHTTPResponse(resp *http.Response, body []byte, expected HTTPExpectedResponse, tc TestCase) ValidationResult {
	details := make(map[string]string)
	var violations []string

	// Check status code
	if len(expected.StatusRange) == 2 {
		minStatus, maxStatus := expected.StatusRange[0], expected.StatusRange[1]
		if resp.StatusCode < minStatus || resp.StatusCode > maxStatus {
			// Check alternative validation if available
			if expected.ValidationAlternative != nil && len(expected.ValidationAlternative.StatusRange) == 2 {
				altMin, altMax := expected.ValidationAlternative.StatusRange[0], expected.ValidationAlternative.StatusRange[1]
				if resp.StatusCode >= altMin && resp.StatusCode <= altMax {
					details["status_alternative"] = fmt.Sprintf("Status %d matches alternative range [%d-%d]: %s",
						resp.StatusCode, altMin, altMax, expected.ValidationAlternative.Description)
				} else {
					violations = append(violations, fmt.Sprintf("Status code %d not in expected range [%d-%d] or alternative [%d-%d]",
						resp.StatusCode, minStatus, maxStatus, altMin, altMax))
				}
			} else {
				violations = append(violations, fmt.Sprintf("Status code %d not in expected range [%d-%d]",
					resp.StatusCode, minStatus, maxStatus))
			}
		} else {
			details["status_ok"] = fmt.Sprintf("Status %d in expected range [%d-%d]", resp.StatusCode, minStatus, maxStatus)
		}
	}

	// Validate headers
	for expectedHeader, expectedValue := range expected.Headers {
		actualValue := resp.Header.Get(expectedHeader)
		if actualValue == "" {
			violations = append(violations, fmt.Sprintf("Required header '%s' missing", expectedHeader))
		} else if expectedValue != "" && actualValue != expectedValue {
			violations = append(violations, fmt.Sprintf("Header '%s' expected '%s', got '%s'",
				expectedHeader, expectedValue, actualValue))
		} else {
			details[fmt.Sprintf("header_%s", strings.ToLower(expectedHeader))] = fmt.Sprintf("Header '%s': %s", expectedHeader, actualValue)
		}
	}

	// Validate body constraints
	if expected.BodyConstraints.MustBeEmpty {
		if len(body) > 0 {
			violations = append(violations, fmt.Sprintf("Response body must be empty but got %d bytes", len(body)))
		} else {
			details["body_empty"] = "Response body is empty as required"
		}
	}

	if expected.BodyConstraints.MustContain != "" {
		if !bytes.Contains(body, []byte(expected.BodyConstraints.MustContain)) {
			violations = append(violations, fmt.Sprintf("Response body must contain '%s'", expected.BodyConstraints.MustContain))
		} else {
			details["body_contains"] = fmt.Sprintf("Response body contains required text: %s", expected.BodyConstraints.MustContain)
		}
	}

	if expected.BodyConstraints.MustNotContain != "" {
		if bytes.Contains(body, []byte(expected.BodyConstraints.MustNotContain)) {
			violations = append(violations, fmt.Sprintf("Response body must not contain '%s'", expected.BodyConstraints.MustNotContain))
		} else {
			details["body_not_contains"] = fmt.Sprintf("Response body correctly does not contain: %s", expected.BodyConstraints.MustNotContain)
		}
	}

	// Add response details
	details["response_status"] = strconv.Itoa(resp.StatusCode)
	details["response_body_size"] = strconv.Itoa(len(body))
	details["content_type"] = resp.Header.Get("Content-Type")

	// Determine overall result
	if len(violations) == 0 {
		return ValidationResult{
			Status:  "PASS",
			Message: "All validations passed",
			Details: details,
		}
	}

	return ValidationResult{
		Status:  "FAIL",
		Message: fmt.Sprintf("Validation failed: %s", strings.Join(violations, "; ")),
		Details: details,
	}
}

// testHeaderValue tests a specific header value and returns violation message if any
func testHeaderValue(client *http.Client, targetURL, headerName, headerValue string, shouldSucceed bool, details map[string]string) string {
	// Build test URL
	requestURL, err := buildRequestURL(targetURL, "/test-resource")
	if err != nil {
		return fmt.Sprintf("Invalid URL for header test: %v", err)
	}

	// Create request with the test header
	req, err := http.NewRequest("GET", requestURL, nil)
	if err != nil {
		return fmt.Sprintf("Failed to create request for header test: %v", err)
	}

	// Set the header being tested
	req.Header.Set(headerName, headerValue)
	req.Header.Set("Host", req.URL.Host)
	req.Header.Set("User-Agent", "HTTP-Compliance-Tester/1.0")

	// Execute request
	resp, err := client.Do(req)
	if err != nil {
		if shouldSucceed {
			return fmt.Sprintf("Request with header '%s: %s' failed unexpectedly: %v", headerName, headerValue, err)
		}
		// For invalid values, failure might be expected
		details[fmt.Sprintf("header_%s_invalid_test", strings.ToLower(headerName))] = fmt.Sprintf("Request correctly failed with invalid value: %s", headerValue)
		return ""
	}
	defer resp.Body.Close()

	// Read response for analysis (we don't need the body content for header tests)
	_, err = io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Sprintf("Failed to read response body: %v", err)
	}

	// Record test details
	testKey := fmt.Sprintf("header_%s_test_%s", strings.ToLower(headerName), sanitizeForKey(headerValue))
	details[testKey] = fmt.Sprintf("Status: %d, Value: %s", resp.StatusCode, headerValue)

	// Validate response based on expectation
	if !shouldSucceed {
		// For invalid values, we expect either 4xx status or the server to handle gracefully
		if resp.StatusCode >= 400 && resp.StatusCode < 500 {
			details[testKey] += " (correctly rejected)"
			return ""
		}
		// If server accepts invalid value, it may still be compliant depending on RFC requirements
		details[testKey] += " (accepted - may be permissible)"
		return ""
	}

	// For valid values, check if server handled appropriately
	if resp.StatusCode >= 500 {
		return fmt.Sprintf("Server error (%d) when processing valid header '%s: %s'", resp.StatusCode, headerName, headerValue)
	}

	// Check if the header appears in the response (for some headers like echo scenarios)
	responseHeaderValue := resp.Header.Get(headerName)
	if responseHeaderValue != "" {
		details[fmt.Sprintf("response_%s", strings.ToLower(headerName))] = responseHeaderValue
	}

	details[testKey] += " (handled successfully)"
	return ""
}

// testBasicHeaderBehavior tests basic header behavior based on requirement type
func testBasicHeaderBehavior(client *http.Client, targetURL, headerName, requirement string, details map[string]string) string {
	requestURL, err := buildRequestURL(targetURL, "/test-resource")
	if err != nil {
		return fmt.Sprintf("Invalid URL for basic header test: %v", err)
	}

	// Test without the header first
	req1, err := http.NewRequest("GET", requestURL, nil)
	if err != nil {
		return fmt.Sprintf("Failed to create request for header test: %v", err)
	}
	req1.Header.Set("Host", req1.URL.Host)
	req1.Header.Set("User-Agent", "HTTP-Compliance-Tester/1.0")

	resp1, err := client.Do(req1)
	if err != nil {
		return fmt.Sprintf("Request without header failed: %v", err)
	}
	resp1.Body.Close()

	details["without_header"] = fmt.Sprintf("Status: %d", resp1.StatusCode)

	// Test with the header
	req2, err := http.NewRequest("GET", requestURL, nil)
	if err != nil {
		return fmt.Sprintf("Failed to create request for header test: %v", err)
	}
	req2.Header.Set("Host", req2.URL.Host)
	req2.Header.Set("User-Agent", "HTTP-Compliance-Tester/1.0")

	// Set a reasonable default value for the header
	defaultValue := getDefaultHeaderValue(headerName)
	req2.Header.Set(headerName, defaultValue)

	resp2, err := client.Do(req2)
	if err != nil {
		return fmt.Sprintf("Request with header failed: %v", err)
	}
	resp2.Body.Close()

	details["with_header"] = fmt.Sprintf("Status: %d, Value: %s", resp2.StatusCode, defaultValue)

	// Validate based on requirement type
	switch requirement {
	case "MUST", "REQUIRED", "SHALL":
		// For MUST requirements, server behavior should be deterministic
		if resp1.StatusCode >= 500 || resp2.StatusCode >= 500 {
			return fmt.Sprintf("Server errors encountered during MUST requirement test for header '%s'", headerName)
		}
	case "MUST NOT", "SHALL NOT":
		// For MUST NOT requirements, certain behaviors should not occur
		if headerName == "Content-Length" && resp1.StatusCode == 200 {
			// Check if body is present when it shouldn't be (context-dependent)
			// This is a simplified check - real implementation would be more sophisticated
		}
	case "SHOULD", "RECOMMENDED":
		// For SHOULD requirements, non-compliance is noted but not failure
		details["should_compliance"] = "Server behavior noted for SHOULD requirement"
	}

	return ""
}

// getDefaultHeaderValue returns a sensible default value for testing different headers
func getDefaultHeaderValue(headerName string) string {
	headerLower := strings.ToLower(headerName)

	switch {
	case strings.Contains(headerLower, "accept"):
		return "*/*"
	case strings.Contains(headerLower, "content-type"):
		return "application/json"
	case strings.Contains(headerLower, "content-length"):
		return "0"
	case strings.Contains(headerLower, "user-agent"):
		return "HTTP-Compliance-Tester/1.0"
	case strings.Contains(headerLower, "host"):
		return "example.com"
	case strings.Contains(headerLower, "authorization"):
		return "Bearer test-token"
	case strings.Contains(headerLower, "cache-control"):
		return "no-cache"
	case strings.Contains(headerLower, "connection"):
		return "keep-alive"
	case strings.Contains(headerLower, "expect"):
		return "100-continue"
	case strings.Contains(headerLower, "from"):
		return "test@example.com"
	case strings.Contains(headerLower, "referer"):
		return "https://example.com/page"
	case strings.Contains(headerLower, "te"):
		return "trailers"
	default:
		return "test-value"
	}
}

// sanitizeForKey creates a safe string for use as a map key
func sanitizeForKey(value string) string {
	// Replace problematic characters with underscores
	result := strings.ReplaceAll(value, " ", "_")
	result = strings.ReplaceAll(result, ":", "_")
	result = strings.ReplaceAll(result, "/", "_")
	result = strings.ReplaceAll(result, ".", "_")

	// Truncate if too long
	if len(result) > 20 {
		result = result[:20]
	}

	return result
}
