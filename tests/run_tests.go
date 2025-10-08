package tests

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

// TestConfig holds test configuration
type TestConfig struct {
	Verbose     bool
	Coverage    bool
	Race        bool
	Timeout     time.Duration
	Package     string
	TestPattern string
}

// TestResult holds test execution results
type TestResult struct {
	Package  string
	Duration time.Duration
	Passed   bool
	Output   string
	Coverage string
}

func main() {
	config := parseFlags()

	fmt.Println("🚀 Q-MAW Comprehensive Test Suite")
	fmt.Println("==================================")
	fmt.Printf("Package: %s\n", config.Package)
	fmt.Printf("Pattern: %s\n", config.TestPattern)
	fmt.Printf("Verbose: %v\n", config.Verbose)
	fmt.Printf("Coverage: %v\n", config.Coverage)
	fmt.Printf("Race Detection: %v\n", config.Race)
	fmt.Printf("Timeout: %v\n", config.Timeout)
	fmt.Println()

	// Run tests
	results := runTests(config)

	// Print results
	printResults(results)

	// Exit with appropriate code
	if allTestsPassed(results) {
		fmt.Println("🎉 All tests passed!")
		os.Exit(0)
	} else {
		fmt.Println("❌ Some tests failed!")
		os.Exit(1)
	}
}

func parseFlags() *TestConfig {
	config := &TestConfig{}

	flag.BoolVar(&config.Verbose, "v", false, "Verbose output")
	flag.BoolVar(&config.Coverage, "cover", false, "Generate coverage report")
	flag.BoolVar(&config.Race, "race", false, "Enable race detection")
	flag.DurationVar(&config.Timeout, "timeout", 30*time.Minute, "Test timeout")
	flag.StringVar(&config.Package, "pkg", "./tests/...", "Package to test")
	flag.StringVar(&config.TestPattern, "run", "", "Test pattern to run")

	flag.Parse()

	return config
}

func runTests(config *TestConfig) []TestResult {
	var results []TestResult

	// Define test packages
	testPackages := []string{
		"./tests/comprehensive_test.go",
		"./tests/embedding_compilation_test.go",
		"./tests/sse_events_test.go",
		"./tests/simple_embedding_test.go",
		"./tests/test_helpers.go",
	}

	// If specific package is specified, use it
	if config.Package != "./tests/..." {
		testPackages = []string{config.Package}
	}

	for _, pkg := range testPackages {
		fmt.Printf("🧪 Running tests in %s...\n", pkg)

		result := runTestPackage(pkg, config)
		results = append(results, result)

		if result.Passed {
			fmt.Printf("✅ %s - PASSED (%v)\n", pkg, result.Duration)
		} else {
			fmt.Printf("❌ %s - FAILED (%v)\n", pkg, result.Duration)
		}
		fmt.Println()
	}

	return results
}

func runTestPackage(pkg string, config *TestConfig) TestResult {
	start := time.Now()

	// Build test command
	args := []string{"test"}

	if config.Verbose {
		args = append(args, "-v")
	}

	if config.Race {
		args = append(args, "-race")
	}

	if config.Coverage {
		args = append(args, "-cover", "-coverprofile=coverage.out")
	}

	if config.TestPattern != "" {
		args = append(args, "-run", config.TestPattern)
	}

	args = append(args, pkg)

	// Execute test command
	cmd := exec.Command("go", args...)
	output, err := cmd.CombinedOutput()

	duration := time.Since(start)

	result := TestResult{
		Package:  pkg,
		Duration: duration,
		Passed:   err == nil,
		Output:   string(output),
	}

	// Generate coverage report if requested
	if config.Coverage && err == nil {
		coverageOutput, coverageErr := exec.Command("go", "tool", "cover", "-html=coverage.out", "-o", "coverage.html").CombinedOutput()
		if coverageErr == nil {
			result.Coverage = "coverage.html"
		} else {
			result.Coverage = fmt.Sprintf("Coverage generation failed: %s", string(coverageOutput))
		}
	}

	return result
}

func printResults(results []TestResult) {
	fmt.Println("📊 Test Results Summary")
	fmt.Println("======================")

	passed := 0
	failed := 0
	totalDuration := time.Duration(0)

	for _, result := range results {
		totalDuration += result.Duration

		if result.Passed {
			passed++
		} else {
			failed++
		}
	}

	fmt.Printf("Total Tests: %d\n", len(results))
	fmt.Printf("Passed: %d\n", passed)
	fmt.Printf("Failed: %d\n", failed)
	fmt.Printf("Total Duration: %v\n", totalDuration)
	fmt.Println()

	// Print detailed results
	for _, result := range results {
		fmt.Printf("📦 %s\n", result.Package)
		fmt.Printf("   Duration: %v\n", result.Duration)
		fmt.Printf("   Status: %s\n", getStatus(result.Passed))

		if result.Coverage != "" {
			fmt.Printf("   Coverage: %s\n", result.Coverage)
		}

		if !result.Passed && result.Output != "" {
			fmt.Printf("   Output:\n%s\n", indentOutput(result.Output))
		}
		fmt.Println()
	}

	// Print coverage summary if available
	if hasCoverage(results) {
		printCoverageSummary()
	}
}

func getStatus(passed bool) string {
	if passed {
		return "✅ PASSED"
	}
	return "❌ FAILED"
}

func indentOutput(output string) string {
	lines := strings.Split(output, "\n")
	indented := make([]string, len(lines))

	for i, line := range lines {
		indented[i] = "      " + line
	}

	return strings.Join(indented, "\n")
}

func allTestsPassed(results []TestResult) bool {
	for _, result := range results {
		if !result.Passed {
			return false
		}
	}
	return true
}

func hasCoverage(results []TestResult) bool {
	for _, result := range results {
		if result.Coverage != "" {
			return true
		}
	}
	return false
}

func printCoverageSummary() {
	fmt.Println("📈 Coverage Summary")
	fmt.Println("==================")

	// Check if coverage file exists
	if _, err := os.Stat("coverage.out"); err == nil {
		cmd := exec.Command("go", "tool", "cover", "-func=coverage.out")
		output, err := cmd.Output()
		if err == nil {
			fmt.Println(string(output))
		}
	}

	fmt.Println()
}

// TestRunner provides programmatic test execution
type TestRunner struct {
	config *TestConfig
}

// NewTestRunner creates a new test runner
func NewTestRunner(config *TestConfig) *TestRunner {
	return &TestRunner{config: config}
}

// RunAllTests runs all tests and returns results
func (tr *TestRunner) RunAllTests() []TestResult {
	return runTests(tr.config)
}

// RunSpecificTest runs a specific test pattern
func (tr *TestRunner) RunSpecificTest(pattern string) TestResult {
	originalPattern := tr.config.TestPattern
	tr.config.TestPattern = pattern

	result := runTestPackage("./tests/...", tr.config)

	tr.config.TestPattern = originalPattern
	return result
}

// RunPackageTests runs tests for a specific package
func (tr *TestRunner) RunPackageTests(packagePath string) TestResult {
	return runTestPackage(packagePath, tr.config)
}

// BenchmarkRunner provides benchmark execution
type BenchmarkRunner struct {
	config *TestConfig
}

// NewBenchmarkRunner creates a new benchmark runner
func NewBenchmarkRunner(config *TestConfig) *BenchmarkRunner {
	return &BenchmarkRunner{config: config}
}

// RunBenchmarks runs all benchmarks
func (br *BenchmarkRunner) RunBenchmarks() []TestResult {
	var results []TestResult

	benchmarkPackages := []string{
		"./tests/comprehensive_test.go",
	}

	for _, pkg := range benchmarkPackages {
		fmt.Printf("🏃 Running benchmarks in %s...\n", pkg)

		result := br.runBenchmarkPackage(pkg)
		results = append(results, result)

		fmt.Printf("📊 %s - %s (%v)\n", pkg, getStatus(result.Passed), result.Duration)
	}

	return results
}

func (br *BenchmarkRunner) runBenchmarkPackage(pkg string) TestResult {
	start := time.Now()

	args := []string{"test", "-bench=.", "-benchmem", "-run=^$"}
	args = append(args, pkg)

	cmd := exec.Command("go", args...)
	output, err := cmd.CombinedOutput()

	duration := time.Since(start)

	return TestResult{
		Package:  pkg,
		Duration: duration,
		Passed:   err == nil,
		Output:   string(output),
	}
}

// TestSuite provides comprehensive test management
type TestSuite struct {
	config *TestConfig
}

// NewTestSuite creates a new test suite
func NewTestSuite(config *TestConfig) *TestSuite {
	return &TestSuite{config: config}
}

// RunFullSuite runs the complete test suite
func (ts *TestSuite) RunFullSuite() {
	fmt.Println("🚀 Running Full Test Suite")
	fmt.Println("==========================")

	// Run unit tests
	fmt.Println("\n📋 Running Unit Tests...")
	unitResults := ts.runUnitTests()

	// Run integration tests
	fmt.Println("\n🔗 Running Integration Tests...")
	integrationResults := ts.runIntegrationTests()

	// Run performance tests
	fmt.Println("\n⚡ Running Performance Tests...")
	performanceResults := ts.runPerformanceTests()

	// Print summary
	ts.printSuiteSummary(unitResults, integrationResults, performanceResults)
}

func (ts *TestSuite) runUnitTests() []TestResult {
	unitPackages := []string{
		"./tests/embedding_compilation_test.go",
		"./tests/sse_events_test.go",
		"./tests/simple_embedding_test.go",
	}

	var results []TestResult
	for _, pkg := range unitPackages {
		results = append(results, runTestPackage(pkg, ts.config))
	}
	return results
}

func (ts *TestSuite) runIntegrationTests() []TestResult {
	integrationPackages := []string{
		"./tests/comprehensive_test.go",
	}

	var results []TestResult
	for _, pkg := range integrationPackages {
		results = append(results, runTestPackage(pkg, ts.config))
	}
	return results
}

func (ts *TestSuite) runPerformanceTests() []TestResult {
	benchmarkRunner := NewBenchmarkRunner(ts.config)
	return benchmarkRunner.RunBenchmarks()
}

func (ts *TestSuite) printSuiteSummary(unit, integration, performance []TestResult) {
	fmt.Println("\n📊 Test Suite Summary")
	fmt.Println("====================")

	allResults := append(append(unit, integration...), performance...)

	passed := 0
	failed := 0
	totalDuration := time.Duration(0)

	for _, result := range allResults {
		if result.Passed {
			passed++
		} else {
			failed++
		}
		totalDuration += result.Duration
	}

	fmt.Printf("Total Tests: %d\n", len(allResults))
	fmt.Printf("Passed: %d\n", passed)
	fmt.Printf("Failed: %d\n", failed)
	fmt.Printf("Total Duration: %v\n", totalDuration)

	if failed == 0 {
		fmt.Println("\n🎉 All tests passed! Ready for production.")
	} else {
		fmt.Printf("\n⚠️  %d tests failed. Please review and fix.\n", failed)
	}
}
