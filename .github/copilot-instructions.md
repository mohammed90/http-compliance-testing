# HTTP Compliance Testing Project Instructions

## Project Overview

This project extracts HTTP compliance requirements from RFC XML files and generates structured test suite data. The goal is to create comprehensive HTTP compliance testing infrastructure that can validate server/client implementations against RFC specifications.

## Architecture & Key Components

### RFC Requirements Extraction Pipeline
- **Input**: RFC XML files (e.g., `rfcs/rfc9110.xml`) following RFC XML Vocabulary format
- **Processor**: Go tool in `rfc-requirements-extractor/` that parses XML and extracts `<bcp14>` tagged requirements
- **Output**: Hierarchical directory structure under `rfcs/{rfc-number}/text/` organized by section

### Directory Structure Pattern
```
rfcs/
├── rfc9110.xml                    # Source RFC XML
├── 9110/
│   ├── text/                      # Generated requirement extracts
│   │   └── {section-name}/
│   │       └── section-{id}-{anchor}/
│   │           └── {REQUIREMENT}.txt
│   └── data/                      # Future: codified test cases (TBD)
```

### Requirement Severity Mapping (RFC 2119)
- **ERROR level**: MUST, MUST NOT, REQUIRED, SHALL, SHALL NOT
- **WARNING level**: SHOULD, SHOULD NOT, RECOMMENDED, NOT RECOMMENDED  
- **INFO level**: MAY, OPTIONAL

## Key Workflows

### Extracting Requirements from RFC
```bash
cd rfc-requirements-extractor
go run ./main.go -input ../rfcs/rfc9110.xml -output-dir ../rfcs/9110/text
```

This generates files like:
- `rfcs/9110/text/10-context/section-10.1.1-14-field-expect/MUST.txt`
- Each file contains one requirement with section context

### Finding Requirements in XML
Use regex pattern: `<bcp14>\w+(\s\w+)?</bcp14>` to locate requirement keywords in source XML files.

## Project-Specific Conventions

### File Naming
- RFC directories: `rfcs/{rfc-number}/` (e.g., `9110/`)
- Section directories: `{major-section}-{section-name}` (e.g., `10-context`)
- Requirement files: `{REQUIREMENT-KEYWORD}.txt` (e.g., `MUST.txt`, `SHOULD NOT.txt`)

### XML Processing Patterns
- Parse RFC XML using Go's `encoding/xml` package
- Extract sections first to build directory hierarchy
- Extract `<t>` elements containing `<bcp14>` tags for requirements
- Skip Section 16 (extension guidelines) as it's process-oriented, not computational

### Code Structure in Extractor
- `Section` struct maps XML section hierarchy with anchor/pn attributes
- `rfct` struct captures requirement text and metadata from `<t>` elements
- Two-pass parsing: sections first, then requirements
- Requirements grouped by keyword and organized into directory structure

## Integration Points

### Future Test Engine Integration
- Test engines should consume the `data/` directory structure (not yet implemented)
- Map requirement violations to log levels using the severity table
- Each requirement file provides human-readable context for test validation

### RFC XML Dependencies
- Input files must follow RFC XML Vocabulary specification
- XSD schema available at `rfcs/rfc-index.xsd` for validation
- Handle `<xref>` tags for cross-references (TODO: not yet implemented)

## Development Patterns

### Working with RFC XML
- RFC XML uses `<bcp14>` tags to mark normative requirements
- Section identification uses `pn` attribute (e.g., `section-10.1.1-14`)
- Anchor attributes provide human-readable section names
- Requirements text includes surrounding context, not just the keyword

### Error Handling
- Extractor tool uses Go's `log.Printf()` for errors, continues processing
- Missing directories created automatically with `os.MkdirAll()`
- Invalid XML elements logged but don't halt processing

### Adding New RFCs
1. Place RFC XML file in `rfcs/` directory
2. Create `rfcs/{rfc-number}/` subdirectory with `data/` and target for `text/`
3. Run extractor tool with appropriate input/output paths
4. Verify generated directory structure matches expected pattern

## Test Suite System

### Test Case Format (JSON Schema)
- **Schema**: `test-suite/schema/test-case.json` defines test case structure
- **Test Types**: `http_request_response`, `http_header`, `http_method`, `http_status`
- **Severity Mapping**: RFC 2119 keywords → ERROR/WARNING/INFO levels
- **Organization**: Tests grouped by RFC → category → specific feature

### Test Execution Engine
- **Location**: `test-engine/main.go` - Go application that runs compliance tests
- **Capabilities**: HTTP client testing, response validation, compliance reporting
- **Usage**: `go run main.go -target "https://server.com" -rfc "9110" -output "report.json"`
- **Filtering**: Support for RFC and tag-based test filtering

### Test Generation
- **Tool**: `test-generator/main.go` converts extracted requirements → test case templates
- **Process**: Parses requirement text files, infers test type from section context
- **Intelligence**: Maps HTTP methods/headers/status codes to appropriate test scenarios

### Complete Workflow
```bash
make full-workflow RFC_NUMBER=9110 TARGET_URL="https://httpbin.org"
```
1. Extract requirements from RFC XML (`rfc-requirements-extractor/`)
2. Generate test cases from requirements (`test-generator/`)  
3. Execute tests against target server (`test-engine/`)
4. Produce compliance report with pass/fail/severity statistics

## Testing & Validation

- **Test Execution**: Use `make run-tests TARGET_URL="https://example.com"`
- **Schema Validation**: `make validate-schema` checks test case JSON format
- **Manual Validation**: `find rfcs/*/text -name "*.txt" | wc -l` to count requirements
- **Sample Reports**: See `test-suite/reports/sample-compliance-report.json`