# HTML Report Generator

This tool converts JSON compliance reports into user-friendly HTML reports with interactive features.

## Features

- **Interactive Dashboard**: Tabbed interface showing overview, passed/failed tests, and statistics
- **Search & Filter**: Search within test categories for quick navigation
- **Responsive Design**: Mobile-friendly layout that adapts to different screen sizes
- **Visual Indicators**: Color-coded status badges and severity levels
- **Progress Visualization**: Animated compliance score progress bar
- **Detailed Test Information**: Expandable test details with all metadata

## Usage

```bash
cd html-report-generator

# Generate HTML report from JSON
go run main.go \
    -input ../test-suite/reports/compliance-report.json \
    -output ../test-suite/reports/compliance-report.html \
    -title "HTTP Compliance Report"
```

## Parameters

- `-input`: Path to input JSON compliance report (default: "compliance-report.json")
- `-output`: Path to output HTML file (default: "compliance-report.html") 
- `-title`: Report title (default: "HTTP Compliance Report")

## Report Structure

The HTML report includes:

### Overview Tab
- Compliance score with animated progress bar
- Summary statistics (total, passed, failed tests)
- Critical failures highlighted
- Recent successful tests

### Test Result Tabs
- **Passed**: All successful test executions with search functionality
- **Failed**: Failed tests with detailed error information
- **Skipped**: Tests that were skipped during execution

### Statistics Tab
- Breakdown by severity level (ERROR, WARNING, INFO)
- Breakdown by requirement type (MUST, SHOULD, MAY)
- Breakdown by RFC coverage

## Visual Design

The report uses a modern, clean design with:
- Professional color scheme with semantic colors for status
- Card-based layout for easy scanning
- Responsive grid system for mobile compatibility
- Smooth animations and transitions
- Accessible typography and contrast

## Interactive Features

1. **Tab Navigation**: Switch between different views of test results
2. **Search Functionality**: Filter tests within each category
3. **Tooltips**: Hover over severity badges for explanations
4. **Responsive Layout**: Adapts to screen size automatically
5. **Progress Animation**: Compliance score animates on page load

## Integration

The HTML generator integrates with the compliance testing workflow:

```bash
# Full workflow with HTML generation
make full-workflow TARGET_URL="https://httpbin.org"
cd html-report-generator
go run main.go -input ../test-suite/reports/compliance-report.json -output ../test-suite/reports/report.html
```

The generated HTML file is self-contained with embedded CSS and JavaScript, requiring no external dependencies for viewing.