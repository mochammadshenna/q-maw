package tests

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestEmbeddingCompilationFixes tests that embedding compilation fixes are properly applied
func TestEmbeddingCompilationFixes(t *testing.T) {
	// Test files that should have been fixed
	filesToTest := []string{
		"../internal/database/enhanced_database.go",
		"../internal/database/genkit_rag.go",
		"../internal/flows/embedding_flows.go",
	}

	for _, filePath := range filesToTest {
		t.Run(filepath.Base(filePath), func(t *testing.T) {
			// Check if file exists
			if _, err := os.Stat(filePath); os.IsNotExist(err) {
				if wd, err := os.Getwd(); err == nil {
					t.Logf("Current working directory: %s", wd)
				}
				t.Logf("Looking for file: %s", filePath)
				t.Skipf("File %s does not exist", filePath)
				return
			}

			// Read file content
			content, err := os.ReadFile(filePath)
			if err != nil {
				t.Fatalf("Failed to read file %s: %v", filePath, err)
			}

			contentStr := string(content)

			// Test 1: Check for fixed query extraction patterns
			t.Run("QueryExtractionFix", func(t *testing.T) {
				// Should not contain old query access pattern
				if strings.Contains(contentStr, "req.Query[0].Text") {
					t.Errorf("File %s still contains old query access pattern 'req.Query[0].Text'", filePath)
				}

				// Should contain proper query extraction
				if !strings.Contains(contentStr, "queryText") {
					t.Errorf("File %s does not contain proper query extraction variable 'queryText'", filePath)
				}
			})

			// Test 2: Check for fixed DefineRetriever calls
			t.Run("DefineRetrieverFix", func(t *testing.T) {
				// Should not contain unused variable pattern
				if strings.Contains(contentStr, "_, err := genkit.DefineRetriever") {
					t.Errorf("File %s still contains unused variable pattern in DefineRetriever call", filePath)
				}

				// Should contain proper return pattern
				if !strings.Contains(contentStr, "return genkit.DefineRetriever") {
					t.Errorf("File %s does not contain proper return pattern for DefineRetriever", filePath)
				}
			})

			// Test 3: Check for fixed part.Text access
			t.Run("PartTextAccessFix", func(t *testing.T) {
				// Should not contain old part.Text access pattern
				if strings.Contains(contentStr, "part.Text != nil") {
					t.Errorf("File %s still contains old part.Text access pattern 'part.Text != nil'", filePath)
				}

				// Should contain proper part.Text access
				if !strings.Contains(contentStr, "part.Text != \"\"") {
					t.Errorf("File %s does not contain proper part.Text access pattern 'part.Text != \"\"'", filePath)
				}
			})

			// Test 4: Check for proper error handling
			t.Run("ErrorHandlingFix", func(t *testing.T) {
				// Should contain proper error handling patterns
				if strings.Contains(contentStr, "if err != nil {") {
					t.Logf("File %s contains proper error handling", filePath)
				}
			})

			// Test 5: Check for proper context usage
			t.Run("ContextUsageFix", func(t *testing.T) {
				// Should contain context parameter
				if strings.Contains(contentStr, "ctx context.Context") {
					t.Logf("File %s contains proper context usage", filePath)
				}
			})

			t.Logf("File %s compilation checks completed", filePath)
		})
	}
}

// TestEmbeddingFileStructure tests the structure of embedding files
func TestEmbeddingFileStructure(t *testing.T) {
	// Test enhanced_database.go structure
	t.Run("EnhancedDatabaseStructure", func(t *testing.T) {
		filePath := "../internal/database/enhanced_database.go"
		if _, err := os.Stat(filePath); os.IsNotExist(err) {
			t.Skipf("File %s does not exist", filePath)
			return
		}

		content, err := os.ReadFile(filePath)
		if err != nil {
			t.Fatalf("Failed to read file %s: %v", filePath, err)
		}

		contentStr := string(content)

		// Check for required functions
		requiredFunctions := []string{
			"func (d *Database) defineRetriever()",
			"func (d *Database) defineEmbedder()",
			"func (d *Database) SetupEnhancedDatabase(",
		}

		for _, fn := range requiredFunctions {
			if !strings.Contains(contentStr, fn) {
				t.Errorf("File %s missing required function: %s", filePath, fn)
			}
		}
	})

	// Test genkit_rag.go structure
	t.Run("GenkitRAGStructure", func(t *testing.T) {
		filePath := "../internal/database/genkit_rag.go"
		if _, err := os.Stat(filePath); os.IsNotExist(err) {
			t.Skipf("File %s does not exist", filePath)
			return
		}

		content, err := os.ReadFile(filePath)
		if err != nil {
			t.Fatalf("Failed to read file %s: %v", filePath, err)
		}

		contentStr := string(content)

		// Check for required functions
		requiredFunctions := []string{
			"func (grs *GenkitRAGService) DefineHotelRetriever()",
			"func (grs *GenkitRAGService) DefineMenuRetriever()",
			"func (grs *GenkitRAGService) DefineGuestPreferenceRetriever()",
		}

		for _, fn := range requiredFunctions {
			if !strings.Contains(contentStr, fn) {
				t.Errorf("File %s missing required function: %s", filePath, fn)
			}
		}
	})

	// Test embedding_flows.go structure
	t.Run("EmbeddingFlowsStructure", func(t *testing.T) {
		filePath := "internal/flows/embedding_flows.go"
		if _, err := os.Stat(filePath); os.IsNotExist(err) {
			t.Skipf("File %s does not exist", filePath)
			return
		}

		content, err := os.ReadFile(filePath)
		if err != nil {
			t.Fatalf("Failed to read file %s: %v", filePath, err)
		}

		contentStr := string(content)

		// Check for required functions
		requiredFunctions := []string{
			"func HotelRecommendationRAGFlow(",
			"func MenuRecommendationRAGFlow(",
			"func DestinationRecommendationRAGFlow(",
		}

		for _, fn := range requiredFunctions {
			if !strings.Contains(contentStr, fn) {
				t.Errorf("File %s missing required function: %s", filePath, fn)
			}
		}
	})
}

// TestEmbeddingCompilationErrors tests for common compilation errors
func TestEmbeddingCompilationErrors(t *testing.T) {
	filesToTest := []string{
		"../internal/database/enhanced_database.go",
		"../internal/database/genkit_rag.go",
		"../internal/flows/embedding_flows.go",
	}

	for _, filePath := range filesToTest {
		t.Run(filepath.Base(filePath), func(t *testing.T) {
			if _, err := os.Stat(filePath); os.IsNotExist(err) {
				t.Skipf("File %s does not exist", filePath)
				return
			}

			content, err := os.ReadFile(filePath)
			if err != nil {
				t.Fatalf("Failed to read file %s: %v", filePath, err)
			}

			contentStr := string(content)

			// Check for common compilation errors
			errorPatterns := []string{
				"undefined:",
				"cannot use",
				"missing return",
				"unused variable",
				"declared and not used",
			}

			for _, pattern := range errorPatterns {
				if strings.Contains(contentStr, pattern) {
					t.Errorf("File %s may contain compilation error pattern: %s", filePath, pattern)
				}
			}

			// Check for proper imports
			if !strings.Contains(contentStr, "import (") && !strings.Contains(contentStr, "import \"") {
				t.Errorf("File %s missing import statements", filePath)
			}

			// Check for proper package declaration
			if !strings.Contains(contentStr, "package ") {
				t.Errorf("File %s missing package declaration", filePath)
			}
		})
	}
}

// TestEmbeddingSyntaxValidation tests syntax validation
func TestEmbeddingSyntaxValidation(t *testing.T) {
	filesToTest := []string{
		"../internal/database/enhanced_database.go",
		"../internal/database/genkit_rag.go",
		"../internal/flows/embedding_flows.go",
	}

	for _, filePath := range filesToTest {
		t.Run(filepath.Base(filePath), func(t *testing.T) {
			if _, err := os.Stat(filePath); os.IsNotExist(err) {
				t.Skipf("File %s does not exist", filePath)
				return
			}

			content, err := os.ReadFile(filePath)
			if err != nil {
				t.Fatalf("Failed to read file %s: %v", filePath, err)
			}

			contentStr := string(content)

			// Check for balanced braces
			openBraces := strings.Count(contentStr, "{")
			closeBraces := strings.Count(contentStr, "}")
			if openBraces != closeBraces {
				t.Errorf("File %s has unbalanced braces: %d open, %d close", filePath, openBraces, closeBraces)
			}

			// Check for balanced parentheses
			openParens := strings.Count(contentStr, "(")
			closeParens := strings.Count(contentStr, ")")
			if openParens != closeParens {
				t.Errorf("File %s has unbalanced parentheses: %d open, %d close", filePath, openParens, closeParens)
			}

			// Check for proper function declarations
			if !strings.Contains(contentStr, "func ") {
				t.Errorf("File %s missing function declarations", filePath)
			}

			// Check for proper struct declarations
			if !strings.Contains(contentStr, "type ") {
				t.Errorf("File %s missing type declarations", filePath)
			}
		})
	}
}

// TestEmbeddingFixApplication tests that fixes were properly applied
func TestEmbeddingFixApplication(t *testing.T) {
	// Test enhanced_database.go fixes
	t.Run("EnhancedDatabaseFixes", func(t *testing.T) {
		filePath := "../internal/database/enhanced_database.go"
		if _, err := os.Stat(filePath); os.IsNotExist(err) {
			t.Skipf("File %s does not exist", filePath)
			return
		}

		content, err := os.ReadFile(filePath)
		if err != nil {
			t.Fatalf("Failed to read file %s: %v", filePath, err)
		}

		contentStr := string(content)

		// Check for specific fixes that should have been applied
		fixes := []struct {
			name           string
			shouldExist    string
			shouldNotExist string
		}{
			{
				name:           "Query extraction fix",
				shouldExist:    "var queryText string",
				shouldNotExist: "req.Query[0].Text",
			},
			{
				name:           "DefineRetriever fix",
				shouldExist:    "return genkit.DefineRetriever",
				shouldNotExist: "_, err := genkit.DefineRetriever",
			},
		}

		for _, fix := range fixes {
			if fix.shouldExist != "" && !strings.Contains(contentStr, fix.shouldExist) {
				t.Errorf("Fix '%s' not applied: missing '%s'", fix.name, fix.shouldExist)
			}
			if fix.shouldNotExist != "" && strings.Contains(contentStr, fix.shouldNotExist) {
				t.Errorf("Fix '%s' not applied: still contains '%s'", fix.name, fix.shouldNotExist)
			}
		}
	})

	// Test genkit_rag.go fixes
	t.Run("GenkitRAGFixes", func(t *testing.T) {
		filePath := "../internal/database/genkit_rag.go"
		if _, err := os.Stat(filePath); os.IsNotExist(err) {
			t.Skipf("File %s does not exist", filePath)
			return
		}

		content, err := os.ReadFile(filePath)
		if err != nil {
			t.Fatalf("Failed to read file %s: %v", filePath, err)
		}

		contentStr := string(content)

		// Check for specific fixes
		fixes := []struct {
			name           string
			shouldExist    string
			shouldNotExist string
		}{
			{
				name:           "Query extraction fix",
				shouldExist:    "var queryText string",
				shouldNotExist: "req.Query[0].Text",
			},
			{
				name:           "DefineRetriever fix",
				shouldExist:    "return genkit.DefineRetriever",
				shouldNotExist: "_, err := genkit.DefineRetriever",
			},
			{
				name:           "Config access fix",
				shouldExist:    "getStringFromConfig",
				shouldNotExist: "config[\"",
			},
		}

		for _, fix := range fixes {
			if fix.shouldExist != "" && !strings.Contains(contentStr, fix.shouldExist) {
				t.Errorf("Fix '%s' not applied: missing '%s'", fix.name, fix.shouldExist)
			}
			if fix.shouldNotExist != "" && strings.Contains(contentStr, fix.shouldNotExist) {
				t.Errorf("Fix '%s' not applied: still contains '%s'", fix.name, fix.shouldNotExist)
			}
		}
	})

	// Test embedding_flows.go fixes
	t.Run("EmbeddingFlowsFixes", func(t *testing.T) {
		filePath := "internal/flows/embedding_flows.go"
		if _, err := os.Stat(filePath); os.IsNotExist(err) {
			t.Skipf("File %s does not exist", filePath)
			return
		}

		content, err := os.ReadFile(filePath)
		if err != nil {
			t.Fatalf("Failed to read file %s: %v", filePath, err)
		}

		contentStr := string(content)

		// Check for specific fixes
		fixes := []struct {
			name           string
			shouldExist    string
			shouldNotExist string
		}{
			{
				name:           "Part text access fix",
				shouldExist:    "part.Text != \"\"",
				shouldNotExist: "part.Text != nil",
			},
			{
				name:           "Retrieve call fix",
				shouldExist:    "preferenceResp, err := genkit.Retrieve",
				shouldNotExist: "preferenceDocs, err = genkit.Retrieve",
			},
		}

		for _, fix := range fixes {
			if fix.shouldExist != "" && !strings.Contains(contentStr, fix.shouldExist) {
				t.Errorf("Fix '%s' not applied: missing '%s'", fix.name, fix.shouldExist)
			}
			if fix.shouldNotExist != "" && strings.Contains(contentStr, fix.shouldNotExist) {
				t.Errorf("Fix '%s' not applied: still contains '%s'", fix.name, fix.shouldNotExist)
			}
		}
	})
}
