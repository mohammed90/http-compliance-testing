package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"html/template"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

var (
	inputFile  = flag.String("input", "compliance-report.json", "input JSON report file")
	outputFile = flag.String("output", "compliance-report.html", "output HTML report file")
	title      = flag.String("title", "HTTP Compliance Report", "report title")
)

// ComplianceReport represents the JSON report structure
type ComplianceReport struct {
	Summary     ComplianceSummary `json:"summary"`
	TestResults []TestResult      `json:"test_results"`
	Target      string            `json:"target"`
	Timestamp   string            `json:"timestamp"`
	Version     string            `json:"version"`
	RFCs        []string          `json:"rfcs_tested"`
}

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

type TestResult struct {
	TestID      string            `json:"test_id"`
	Status      string            `json:"status"`
	Message     string            `json:"message"`
	Details     map[string]string `json:"details"`
	Duration    int64             `json:"duration_ms"`
	Timestamp   string            `json:"timestamp"`
	Severity    string            `json:"severity"`
	Requirement string            `json:"requirement"`
}

// TemplateData holds data for HTML template rendering
type TemplateData struct {
	Report           ComplianceReport
	Title            string
	GeneratedAt      string
	PassedTests      []TestResult
	FailedTests      []TestResult
	SkippedTests     []TestResult
	ErrorTests       []TestResult
	SeverityStats    []StatItem
	RequirementStats []StatItem
	RFCStats         []StatItem
}

type StatItem struct {
	Name  string
	Count int
}

const htmlTemplate = `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>{{.Title}}</title>
    <style>
        :root {
            --primary-color: #2563eb;
            --success-color: #10b981;
            --warning-color: #f59e0b;
            --error-color: #ef4444;
            --info-color: #06b6d4;
            --bg-color: #f8fafc;
            --card-bg: #ffffff;
            --text-primary: #1e293b;
            --text-secondary: #64748b;
            --border-color: #e2e8f0;
        }

        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }

        body {
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Oxygen, Ubuntu, Cantarell, sans-serif;
            background-color: var(--bg-color);
            color: var(--text-primary);
            line-height: 1.6;
        }

        .container {
            max-width: 1200px;
            margin: 0 auto;
            padding: 20px;
        }

        .header {
            background: linear-gradient(135deg, var(--primary-color), #3b82f6);
            color: white;
            padding: 2rem;
            border-radius: 12px;
            margin-bottom: 2rem;
            box-shadow: 0 4px 6px rgba(0, 0, 0, 0.1);
        }

        .header h1 {
            font-size: 2.5rem;
            margin-bottom: 0.5rem;
        }

        .header-info {
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
            gap: 1rem;
            margin-top: 1rem;
            opacity: 0.9;
        }

        .card {
            background: var(--card-bg);
            border-radius: 12px;
            padding: 1.5rem;
            box-shadow: 0 2px 4px rgba(0, 0, 0, 0.05);
            border: 1px solid var(--border-color);
            margin-bottom: 1.5rem;
        }

        .card h2 {
            color: var(--primary-color);
            margin-bottom: 1rem;
            display: flex;
            align-items: center;
            gap: 0.5rem;
        }

        .summary-grid {
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
            gap: 1.5rem;
            margin-bottom: 2rem;
        }

        .stat-card {
            background: var(--card-bg);
            padding: 1.5rem;
            border-radius: 12px;
            text-align: center;
            box-shadow: 0 2px 4px rgba(0, 0, 0, 0.05);
            border: 1px solid var(--border-color);
            position: relative;
            overflow: hidden;
        }

        .stat-card::before {
            content: '';
            position: absolute;
            top: 0;
            left: 0;
            right: 0;
            height: 4px;
            background: var(--accent-color, var(--primary-color));
        }

        .stat-value {
            font-size: 2.5rem;
            font-weight: bold;
            margin-bottom: 0.5rem;
        }

        .stat-label {
            color: var(--text-secondary);
            font-weight: 500;
        }

        .compliance-score {
            --accent-color: var(--success-color);
        }

        .compliance-score .stat-value {
            color: var(--success-color);
        }

        .progress-bar {
            width: 100%;
            height: 8px;
            background: var(--border-color);
            border-radius: 4px;
            overflow: hidden;
            margin: 1rem 0;
        }

        .progress-fill {
            height: 100%;
            background: linear-gradient(90deg, var(--success-color), var(--info-color));
            border-radius: 4px;
            transition: width 0.3s ease;
        }

        .tabs {
            display: flex;
            background: var(--card-bg);
            border-radius: 12px 12px 0 0;
            border: 1px solid var(--border-color);
            border-bottom: none;
            overflow: hidden;
        }

        .tab {
            flex: 1;
            padding: 1rem;
            text-align: center;
            cursor: pointer;
            background: transparent;
            border: none;
            font-size: 1rem;
            font-weight: 500;
            color: var(--text-secondary);
            transition: all 0.2s;
        }

        .tab.active {
            background: var(--primary-color);
            color: white;
        }

        .tab-content {
            background: var(--card-bg);
            border: 1px solid var(--border-color);
            border-radius: 0 0 12px 12px;
            padding: 1.5rem;
            min-height: 400px;
        }

        .tab-panel {
            display: none;
        }

        .tab-panel.active {
            display: block;
        }

        .test-result {
            padding: 1rem;
            border-radius: 8px;
            margin-bottom: 1rem;
            border-left: 4px solid;
        }

        .test-result.pass {
            background: rgba(16, 185, 129, 0.1);
            border-left-color: var(--success-color);
        }

        .test-result.fail {
            background: rgba(239, 68, 68, 0.1);
            border-left-color: var(--error-color);
        }

        .test-result.skip {
            background: rgba(245, 158, 11, 0.1);
            border-left-color: var(--warning-color);
        }

        .test-result.error {
            background: rgba(239, 68, 68, 0.15);
            border-left-color: var(--error-color);
        }

        .test-header {
            display: flex;
            justify-content: between;
            align-items: flex-start;
            gap: 1rem;
            margin-bottom: 0.5rem;
        }

        .test-id {
            font-family: 'Monaco', 'Consolas', monospace;
            font-size: 0.9rem;
            background: rgba(0, 0, 0, 0.05);
            padding: 0.25rem 0.5rem;
            border-radius: 4px;
        }

        .test-status {
            padding: 0.25rem 0.75rem;
            border-radius: 20px;
            font-size: 0.8rem;
            font-weight: 600;
            text-transform: uppercase;
        }

        .status-pass { background: var(--success-color); color: white; }
        .status-fail { background: var(--error-color); color: white; }
        .status-skip { background: var(--warning-color); color: white; }
        .status-error { background: var(--error-color); color: white; }

        .severity-badge {
            padding: 0.25rem 0.5rem;
            border-radius: 4px;
            font-size: 0.8rem;
            font-weight: 600;
        }

        .severity-ERROR { background: #fef2f2; color: #dc2626; }
        .severity-WARNING { background: #fffbeb; color: #d97706; }
        .severity-INFO { background: #f0f9ff; color: #0284c7; }

        .test-message {
            margin: 0.5rem 0;
            color: var(--text-secondary);
        }

        .test-details {
            margin-top: 1rem;
            padding: 1rem;
            background: rgba(0, 0, 0, 0.02);
            border-radius: 6px;
            font-family: 'Monaco', 'Consolas', monospace;
            font-size: 0.85rem;
        }

        .detail-item {
            margin-bottom: 0.25rem;
        }

        .detail-key {
            color: var(--primary-color);
            font-weight: 600;
        }

        .stats-grid {
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
            gap: 1rem;
        }

        .stat-item {
            display: flex;
            justify-content: space-between;
            align-items: center;
            padding: 0.75rem;
            background: rgba(0, 0, 0, 0.02);
            border-radius: 6px;
        }

        .search-box {
            width: 100%;
            padding: 0.75rem;
            border: 1px solid var(--border-color);
            border-radius: 8px;
            font-size: 1rem;
            margin-bottom: 1rem;
        }

        .search-box:focus {
            outline: none;
            border-color: var(--primary-color);
            box-shadow: 0 0 0 3px rgba(37, 99, 235, 0.1);
        }

        .no-results {
            text-align: center;
            color: var(--text-secondary);
            padding: 2rem;
        }

        @media (max-width: 768px) {
            .container {
                padding: 1rem;
            }
            
            .header h1 {
                font-size: 2rem;
            }
            
            .summary-grid {
                grid-template-columns: 1fr;
            }
            
            .test-header {
                flex-direction: column;
                align-items: flex-start;
            }
        }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>{{.Title}}</h1>
            <div class="header-info">
                <div><strong>Target:</strong> {{.Report.Target}}</div>
                <div><strong>RFCs:</strong> {{range $i, $rfc := .Report.RFCs}}{{if $i}}, {{end}}RFC {{$rfc}}{{end}}</div>
                <div><strong>Generated:</strong> {{.GeneratedAt}}</div>
                <div><strong>Version:</strong> {{.Report.Version}}</div>
            </div>
        </div>

        <div class="summary-grid">
            <div class="stat-card compliance-score">
                <div class="stat-value">{{printf "%.1f" .Report.Summary.Compliance}}%</div>
                <div class="stat-label">Compliance Score</div>
                <div class="progress-bar">
                    <div class="progress-fill" style="width: {{.Report.Summary.Compliance}}%"></div>
                </div>
            </div>

            <div class="stat-card">
                <div class="stat-value" style="color: var(--success-color)">{{.Report.Summary.Passed}}</div>
                <div class="stat-label">Tests Passed</div>
            </div>

            <div class="stat-card">
                <div class="stat-value" style="color: var(--error-color)">{{.Report.Summary.Failed}}</div>
                <div class="stat-label">Tests Failed</div>
            </div>

            <div class="stat-card">
                <div class="stat-value" style="color: var(--text-secondary)">{{.Report.Summary.TotalTests}}</div>
                <div class="stat-label">Total Tests</div>
            </div>
        </div>

        <div class="card">
            <div class="tabs">
                <button class="tab active" onclick="showTab('overview')">Overview</button>
                <button class="tab" onclick="showTab('passed')">Passed ({{len .PassedTests}})</button>
                <button class="tab" onclick="showTab('failed')">Failed ({{len .FailedTests}})</button>
                <button class="tab" onclick="showTab('skipped')">Skipped ({{len .SkippedTests}})</button>
                <button class="tab" onclick="showTab('stats')">Statistics</button>
            </div>

            <div class="tab-content">
                <div id="overview" class="tab-panel active">
                    <h2>📊 Test Results Overview</h2>
                    
                    {{if .FailedTests}}
                    <h3 style="color: var(--error-color); margin-top: 2rem;">❌ Critical Failures</h3>
                    {{range .FailedTests}}
                    {{if eq .Severity "ERROR"}}
                    <div class="test-result fail">
                        <div class="test-header">
                            <div>
                                <div class="test-id">{{.TestID}}</div>
                                <div class="test-message">{{.Message}}</div>
                            </div>
                            <div style="display: flex; gap: 0.5rem; align-items: center;">
                                <span class="severity-badge severity-{{.Severity}}">{{.Severity}}</span>
                                <span class="test-status status-{{.Status | lower}}">{{.Status}}</span>
                            </div>
                        </div>
                    </div>
                    {{end}}
                    {{end}}
                    {{end}}

                    {{if .PassedTests}}
                    <h3 style="color: var(--success-color); margin-top: 2rem;">✅ Recent Passes</h3>
                    {{range slice .PassedTests 0 5}}
                    <div class="test-result pass">
                        <div class="test-header">
                            <div>
                                <div class="test-id">{{.TestID}}</div>
                                <div class="test-message">{{.Message}}</div>
                            </div>
                            <div style="display: flex; gap: 0.5rem; align-items: center;">
                                <span class="severity-badge severity-{{.Severity}}">{{.Severity}}</span>
                                <span class="test-status status-{{.Status | lower}}">{{.Status}}</span>
                            </div>
                        </div>
                    </div>
                    {{end}}
                    {{end}}
                </div>

                <div id="passed" class="tab-panel">
                    <input type="text" class="search-box" placeholder="Search passed tests..." onkeyup="filterTests('passed', this.value)">
                    <div id="passed-results">
                        {{range .PassedTests}}
                        <div class="test-result pass" data-search="{{.TestID | lower}} {{.Message | lower}}">
                            <div class="test-header">
                                <div>
                                    <div class="test-id">{{.TestID}}</div>
                                    <div class="test-message">{{.Message}}</div>
                                </div>
                                <div style="display: flex; gap: 0.5rem; align-items: center;">
                                    <span class="severity-badge severity-{{.Severity}}">{{.Severity}}</span>
                                    <span class="test-status status-{{.Status | lower}}">{{.Status}}</span>
                                </div>
                            </div>
                            {{if .Details}}
                            <div class="test-details">
                                {{range $key, $value := .Details}}
                                <div class="detail-item"><span class="detail-key">{{$key}}:</span> {{$value}}</div>
                                {{end}}
                            </div>
                            {{end}}
                        </div>
                        {{end}}
                    </div>
                </div>

                <div id="failed" class="tab-panel">
                    <input type="text" class="search-box" placeholder="Search failed tests..." onkeyup="filterTests('failed', this.value)">
                    <div id="failed-results">
                        {{range .FailedTests}}
                        <div class="test-result fail" data-search="{{.TestID | lower}} {{.Message | lower}}">
                            <div class="test-header">
                                <div>
                                    <div class="test-id">{{.TestID}}</div>
                                    <div class="test-message">{{.Message}}</div>
                                </div>
                                <div style="display: flex; gap: 0.5rem; align-items: center;">
                                    <span class="severity-badge severity-{{.Severity}}">{{.Severity}}</span>
                                    <span class="test-status status-{{.Status | lower}}">{{.Status}}</span>
                                </div>
                            </div>
                            {{if .Details}}
                            <div class="test-details">
                                {{range $key, $value := .Details}}
                                <div class="detail-item"><span class="detail-key">{{$key}}:</span> {{$value}}</div>
                                {{end}}
                            </div>
                            {{end}}
                        </div>
                        {{end}}
                    </div>
                </div>

                <div id="skipped" class="tab-panel">
                    <input type="text" class="search-box" placeholder="Search skipped tests..." onkeyup="filterTests('skipped', this.value)">
                    <div id="skipped-results">
                        {{range .SkippedTests}}
                        <div class="test-result skip" data-search="{{.TestID | lower}} {{.Message | lower}}">
                            <div class="test-header">
                                <div>
                                    <div class="test-id">{{.TestID}}</div>
                                    <div class="test-message">{{.Message}}</div>
                                </div>
                                <div style="display: flex; gap: 0.5rem; align-items: center;">
                                    <span class="severity-badge severity-{{.Severity}}">{{.Severity}}</span>
                                    <span class="test-status status-{{.Status | lower}}">{{.Status}}</span>
                                </div>
                            </div>
                        </div>
                        {{end}}
                    </div>
                </div>

                <div id="stats" class="tab-panel">
                    <div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(300px, 1fr)); gap: 2rem;">
                        <div>
                            <h3>📊 By Severity</h3>
                            <div class="stats-grid">
                                {{range .SeverityStats}}
                                <div class="stat-item">
                                    <span>{{.Name}}</span>
                                    <strong>{{.Count}}</strong>
                                </div>
                                {{end}}
                            </div>
                        </div>

                        <div>
                            <h3>📋 By Requirement</h3>
                            <div class="stats-grid">
                                {{range .RequirementStats}}
                                <div class="stat-item">
                                    <span>{{.Name}}</span>
                                    <strong>{{.Count}}</strong>
                                </div>
                                {{end}}
                            </div>
                        </div>

                        <div>
                            <h3>📄 By RFC</h3>
                            <div class="stats-grid">
                                {{range .RFCStats}}
                                <div class="stat-item">
                                    <span>RFC {{.Name}}</span>
                                    <strong>{{.Count}}</strong>
                                </div>
                                {{end}}
                            </div>
                        </div>
                    </div>
                </div>
            </div>
        </div>
    </div>

    <script>
        function showTab(tabName) {
            // Hide all tab panels
            const panels = document.querySelectorAll('.tab-panel');
            panels.forEach(panel => panel.classList.remove('active'));

            // Remove active class from all tabs
            const tabs = document.querySelectorAll('.tab');
            tabs.forEach(tab => tab.classList.remove('active'));

            // Show selected tab panel
            document.getElementById(tabName).classList.add('active');

            // Add active class to clicked tab
            event.target.classList.add('active');
        }

        function filterTests(category, searchTerm) {
            const resultsContainer = document.getElementById(category + '-results');
            const testResults = resultsContainer.querySelectorAll('.test-result');
            const searchLower = searchTerm.toLowerCase();

            let visibleCount = 0;
            testResults.forEach(test => {
                const searchData = test.getAttribute('data-search');
                if (searchData.includes(searchLower)) {
                    test.style.display = 'block';
                    visibleCount++;
                } else {
                    test.style.display = 'none';
                }
            });

            // Show/hide no results message
            let noResultsMsg = resultsContainer.querySelector('.no-results');
            if (visibleCount === 0 && searchTerm.length > 0) {
                if (!noResultsMsg) {
                    noResultsMsg = document.createElement('div');
                    noResultsMsg.className = 'no-results';
                    noResultsMsg.textContent = 'No tests found matching your search.';
                    resultsContainer.appendChild(noResultsMsg);
                }
                noResultsMsg.style.display = 'block';
            } else if (noResultsMsg) {
                noResultsMsg.style.display = 'none';
            }
        }

        // Add smooth scrolling for better UX
        document.addEventListener('DOMContentLoaded', function() {
            // Animate progress bar
            const progressFill = document.querySelector('.progress-fill');
            if (progressFill) {
                progressFill.style.width = '0%';
                setTimeout(() => {
                    progressFill.style.width = progressFill.getAttribute('style').match(/width:\s*([^;]+)/)[1];
                }, 500);
            }

            // Add tooltips to severity badges
            const badges = document.querySelectorAll('.severity-badge');
            badges.forEach(badge => {
                const severity = badge.textContent;
                let tooltip = '';
                switch(severity) {
                    case 'ERROR':
                        tooltip = 'Critical compliance failure - MUST be fixed';
                        break;
                    case 'WARNING':
                        tooltip = 'Recommended practice - SHOULD be addressed';
                        break;
                    case 'INFO':
                        tooltip = 'Optional feature - MAY be implemented';
                        break;
                }
                badge.title = tooltip;
            });
        });
    </script>
</body>
</html>`

func main() {
	flag.Parse()

	// Read JSON report
	report, err := loadReport(*inputFile)
	if err != nil {
		log.Fatalf("Failed to load report: %v", err)
	}

	// Prepare template data
	data := prepareTemplateData(report, *title)

	// Generate HTML
	if err := generateHTML(data, *outputFile); err != nil {
		log.Fatalf("Failed to generate HTML: %v", err)
	}

	fmt.Printf("HTML report generated: %s\n", *outputFile)
}

func loadReport(filePath string) (ComplianceReport, error) {
	var report ComplianceReport

	data, err := os.ReadFile(filePath)
	if err != nil {
		return report, err
	}

	err = json.Unmarshal(data, &report)
	return report, err
}

func prepareTemplateData(report ComplianceReport, title string) TemplateData {
	data := TemplateData{
		Report:      report,
		Title:       title,
		GeneratedAt: time.Now().Format("January 2, 2006 at 3:04 PM"),
	}

	// Categorize test results
	for _, result := range report.TestResults {
		switch result.Status {
		case "PASS":
			data.PassedTests = append(data.PassedTests, result)
		case "FAIL":
			data.FailedTests = append(data.FailedTests, result)
		case "SKIP":
			data.SkippedTests = append(data.SkippedTests, result)
		case "ERROR":
			data.ErrorTests = append(data.ErrorTests, result)
		}
	}

	// Convert maps to sorted slices for template
	data.SeverityStats = mapToStatItems(report.Summary.BySeverity)
	data.RequirementStats = mapToStatItems(report.Summary.ByRequirement)
	data.RFCStats = mapToStatItems(report.Summary.ByRFC)

	return data
}

func mapToStatItems(m map[string]int) []StatItem {
	var items []StatItem
	for k, v := range m {
		items = append(items, StatItem{Name: k, Count: v})
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].Count > items[j].Count
	})
	return items
}

func generateHTML(data TemplateData, outputPath string) error {
	// Create output directory if needed
	dir := filepath.Dir(outputPath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	// Create template with custom functions
	tmpl := template.New("report")
	tmpl.Funcs(template.FuncMap{
		"lower": strings.ToLower,
		"slice": func(items []TestResult, start, end int) []TestResult {
			if start >= len(items) {
				return []TestResult{}
			}
			if end > len(items) {
				end = len(items)
			}
			return items[start:end]
		},
	})

	tmpl, err := tmpl.Parse(htmlTemplate)
	if err != nil {
		return err
	}

	// Create output file
	file, err := os.Create(outputPath)
	if err != nil {
		return err
	}
	defer file.Close()

	// Execute template
	return tmpl.Execute(file, data)
}
