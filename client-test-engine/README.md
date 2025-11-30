# HTTP Client Compliance Test Engine

This tool tests HTTP client implementations for compliance with RFC specifications by acting as a mock server and analyzing client behavior.

## Features

- **Mock Server Testing**: Creates controlled server responses to test client behavior
- **Redirect Testing**: Tests client redirect handling with configurable redirect chains
- **Authentication Testing**: Validates client authentication challenge handling
- **Header Validation**: Ensures clients send required headers (Host, Authorization, etc.)
- **Behavioral Analysis**: Captures and analyzes client request patterns

## Usage

```bash
cd client-test-engine

# Test curl client compliance
go run main.go \
    -client-cmd "curl -v -L {url}" \
    -tests-dir ../test-suite/tests \
    -output client-compliance-report.json \
    -rfc 9110 \
    -verbose

# Test wget client compliance
go run main.go \
    -client-cmd "wget -v --server-response {url}" \
    -tests-dir ../test-suite/tests \
    -output wget-compliance-report.json \
    -rfc 9110
```

## Parameters

- `-client-cmd`: Command to execute the client under test (use `{url}` placeholder)
- `-tests-dir`: Directory containing test case JSON files
- `-output`: Output file for compliance report
- `-rfc`: Filter tests by RFC number
- `-tags`: Filter tests by tags (comma-separated)
- `-verbose`: Enable verbose output
- `-max-requests`: Maximum number of requests to capture per test

## Test Types

### Client Behavior Tests (`http_client_behavior`)
- Tests general client behavior patterns
- Validates header handling and HTTP protocol compliance
- Checks connection management and protocol semantics

### Redirect Tests (`http_redirect`)
- Tests client redirect following behavior
- Validates handling of 3xx status codes
- Checks redirect loop detection and limits

### Authentication Tests (`http_authentication`)
- Tests client authentication challenge handling
- Validates Basic, Digest, and Bearer authentication
- Checks Authorization header generation

## Mock Server Architecture

The client test engine creates mock HTTP servers that:

1. **Capture Requests**: Record all client requests with headers, method, URI, and body
2. **Send Controlled Responses**: Return predefined responses based on test scenarios
3. **Simulate Edge Cases**: Generate specific server behaviors to test client robustness
4. **Validate Behavior**: Analyze captured requests against expected client behavior

## Client Command Format

The `{url}` placeholder in the client command will be replaced with the mock server URL:

```bash
# Example client commands
curl -v -L {url}                    # Basic curl with redirects
wget --server-response {url}        # Wget with verbose output  
http GET {url}                      # HTTPie client
python -c "import requests; requests.get('{url}')"  # Python requests
```

## Integration with Workflow

```bash
# Generate client tests and run against curl
make client-workflow CLIENT_CMD="curl -v -L {url}"

# Run only client tests
make run-client-tests CLIENT_CMD="curl -v {url}"

# Generate HTML report for client tests
make client-workflow-html CLIENT_CMD="curl -v {url}"
```

## Report Output

The client test engine generates JSON compliance reports with:

- **Client Request Analysis**: Captured HTTP requests with timing
- **Behavior Validation**: Pass/fail status for each behavioral requirement  
- **Compliance Scoring**: Overall compliance percentage and breakdown
- **Detailed Diagnostics**: Error messages and debugging information

## Supported Client Testing Scenarios

1. **Host Header Requirement**: Validates HTTP/1.1 Host header inclusion
2. **Redirect Following**: Tests 3xx redirect handling and loop detection
3. **Authentication Challenges**: Tests 401/407 challenge response handling
4. **Transfer Encoding**: Tests chunked transfer encoding support
5. **Connection Management**: Tests keep-alive and connection reuse
6. **Error Handling**: Tests client responses to 4xx/5xx errors

## Example Test Case

```json
{
  "id": "rfc9110-section-15.4-redirect-following",
  "test": {
    "type": "http_redirect",
    "target": "client",
    "scenario": {
      "redirect_chain": [
        {
          "status_code": 302,
          "location": "/step2"
        }
      ],
      "expected_behavior": {
        "follows_redirects": true,
        "max_hops": 5
      }
    }
  }
}
```

This test creates a mock server that returns a 302 redirect, then validates that the client follows the redirect appropriately.