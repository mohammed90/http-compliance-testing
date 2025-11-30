# HTTP Compliance Test Suite

A comprehensive test suite for validating HTTP server and client implementations against RFC specifications.

## Architecture Overview

```
test-suite/
├── schema/               # JSON schemas for test definitions
│   └── test-case.json   # Test case schema
├── tests/               # Test case definitions
│   └── rfc9110/         # Tests for specific RFCs
│       ├── methods/     # HTTP method tests
│       ├── headers/     # HTTP header tests
│       ├── status-codes/# Status code tests
│       └── general/     # General HTTP tests
└── reports/            # Generated compliance reports
```

## Test Case Format

Test cases are defined in JSON format following the schema in `schema/test-case.json`. Each test case includes:

- **Metadata**: RFC section, requirement type, severity
- **Test Definition**: HTTP scenario and validation rules  
- **Expected Results**: Response constraints and validation criteria

### Example Test Case

```json
{
  "id": "rfc9110-section-9.3.2-1-HEAD-001",
  "rfc": "9110",
  "section": "section-9.3.2-1", 
  "requirement": "MUST NOT",
  "severity": "ERROR",
  "description": "HEAD method MUST NOT return response body",
  "test": {
    "type": "http_request_response",
    "target": "server",
    "scenario": {
      "request": {
        "method": "HEAD",
        "uri": "/test-resource",
        "headers": {"Host": "example.com"}
      },
      "expected_response": {
        "status_range": [200, 299],
        "body_constraints": {"must_be_empty": true}
      }
    }
  }
}
```

## Test Types

### 1. HTTP Request/Response Tests (`http_request_response`)
- Tests complete HTTP message exchanges
- Validates status codes, headers, and body content
- Supports alternative validation scenarios

### 2. HTTP Header Tests (`http_header`)  
- Tests specific header field behavior
- Validates header presence, format, and values
- Supports multiple test values and edge cases

### 3. HTTP Method Tests
- Validates HTTP method semantics
- Tests method-specific requirements (idempotency, safety, etc.)

### 4. HTTP Status Code Tests
- Validates status code usage and semantics
- Tests status-specific requirements and constraints

## Severity Levels (RFC 2119 Mapping)

| Requirement | Severity | Description |
|-------------|----------|-------------|
| MUST, MUST NOT, SHALL, SHALL NOT, REQUIRED | ERROR | Critical compliance failures |
| SHOULD, SHOULD NOT, RECOMMENDED, NOT RECOMMENDED | WARNING | Recommended practices |
| MAY, OPTIONAL | INFO | Optional features |

## Usage

### Running Tests

```bash
cd test-engine
go run main.go \
  -target "https://your-server.com" \
  -tests-dir "../test-suite/tests" \
  -output "compliance-report.json" \
  -rfc "9110" \
  -verbose
```

### Generating Test Cases

```bash  
cd test-generator
go run main.go \
  -input "../rfcs" \
  -output "../test-suite/tests" \
  -rfc "9110"
```

### Filtering Tests

Filter by RFC:
```bash
go run main.go -target "https://example.com" -rfc "9110"
```

Filter by tags:
```bash
go run main.go -target "https://example.com" -tags "methods,HEAD"
```

## Compliance Report Format

The test engine generates detailed compliance reports in JSON format:

```json
{
  "summary": {
    "total_tests": 150,
    "passed": 140, 
    "failed": 8,
    "skipped": 2,
    "compliance_percentage": 94.6,
    "by_severity": {
      "ERROR": 5,
      "WARNING": 3
    }
  },
  "test_results": [...],
  "target": "https://your-server.com",
  "rfcs_tested": ["9110"]
}
```

## Development

### Adding New Test Types

1. Define test scenario structure in `schema/test-case.json`
2. Implement test execution logic in `test-engine/main.go`
3. Add test generation rules in `test-generator/main.go`

### Test Case Guidelines

- Each test should validate a single RFC requirement
- Use descriptive test IDs and descriptions
- Include relevant tags for filtering
- Set appropriate severity based on RFC 2119 keywords
- Provide clear failure messages

### Validation Rules

Test validation should check:
- HTTP status codes against expected ranges
- Required/forbidden headers
- Response body constraints (empty, contains, format)
- Timing requirements
- Protocol version compliance

## Integration

The test suite is designed to integrate with:
- CI/CD pipelines for automated compliance checking
- HTTP server/client testing frameworks
- RFC compliance certification processes
- Performance and load testing tools

## Extensibility

- **Custom Test Types**: Add new test types for specific scenarios
- **Plugin Architecture**: Support for protocol-specific validators  
- **Custom Matchers**: Domain-specific validation rules
- **Report Formats**: Multiple output formats (JSON, XML, HTML)